//go:build windows

package ui

// The menu row and the toolbar, as in the other 4win apps: painted here,
// flat, with the Fluent icons, in the light or dark colours. The theme and
// layout buttons show their current value and open a menu.

import (
	"syscall"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

type rbKind int

const (
	rbSmall     rbKind = iota // icon only, with a tooltip
	rbSmallText               // icon with the label to its right
	rbCombo                   // a place for a combo box
	rbSep                     // a separator
)

type rbItem struct {
	id       uint16
	icon     string
	label    string
	tip      string
	kind     rbKind
	dropdown bool    // the whole button opens a menu
	split    bool    // the arrow part opens a menu
	swatch   *uint32 // a colour bar under the icon
	width    int     // combo width at 96 dpi
	combo    win.HWND

	rc, arrow win.RECT
	checked   bool
	disabled  bool
}

// Toolbar is the window with the menu row and the toolbars.
type Toolbar struct {
	ctl   *ui.Control
	menus []string
	rows  [][]*rbItem
	items map[uint16]*rbItem

	menuRects []win.RECT
	hot       *rbItem
	hotMenu   int
	openMenu  int
	pressed   *rbItem
	tooltip   win.HWND
	tipTexts  [][]uint16

	OnCommand func(id uint16)
	OnDrop    func(id uint16, at win.POINT) // a menu button; at is the screen point below it
	OnMenu    func(index int, at win.POINT)
	OnCombo   func(id uint16, notify uint16)
}

// Menu row indexes.
var menuNames = []string{"&File", "&Edit", "&Slide", "&Theme", "&View", "&Help"}

func newToolbar(parent ui.Parent) *Toolbar {
	tb := &Toolbar{menus: menuNames, hotMenu: -1, openMenu: -1, items: map[uint16]*rbItem{}}
	tb.ctl = ui.NewControl(parent, ui.OptsControl().
		ClassName("Deck4WinToolbar").
		ClassCursor(win.HCURSOR(loadCursor(idcArrow))).
		Style(co.WS_CHILD|co.WS_VISIBLE|co.WS_CLIPCHILDREN).
		Size(400, 90))
	tb.build()
	tb.events()
	return tb
}

func (tb *Toolbar) Hwnd() win.HWND { return tb.ctl.Hwnd() }

const (
	menuRowH = 24
	barRowH  = 34
)

// Height is the height of the menu row and the toolbar.
func (tb *Toolbar) Height() int32 { return px(menuRowH) + px(barRowH) + 1 }

func small(id uint16, icon, tip string) *rbItem {
	return &rbItem{id: id, icon: icon, tip: tip, kind: rbSmall}
}

func sep() *rbItem { return &rbItem{kind: rbSep} }

func (tb *Toolbar) build() {
	themeBtn := smallText(cmdThemeMenu, "color", "Theme", "The theme of the deck")
	themeBtn.dropdown = true
	layoutBtn := smallText(cmdLayoutMenu, "slide_layout", "Layout", "The layout of this slide")
	layoutBtn.dropdown = true
	tb.rows = [][]*rbItem{
		{
			small(cmdNew, "document", "New (Ctrl+N)"), small(cmdOpen, "folder_open", "Open (Ctrl+O)"), small(cmdSave, "save", "Save (Ctrl+S)"), sep(),
			small(cmdExportPDF, "document_pdf", "Export to PDF"), sep(),
			small(cmdUndo, "arrow_undo", "Undo (Ctrl+Z)"), small(cmdRedo, "arrow_redo", "Redo (Ctrl+Y)"), sep(),
			small(cmdFind, "search", "Find (Ctrl+F)"), sep(),
			small(cmdNewSlide, "add", "New slide (Ctrl+Enter)"),
			small(cmdPrevSlide, "chevron_left", "Previous slide (Ctrl+PgUp)"), small(cmdNextSlide, "chevron_right", "Next slide (Ctrl+PgDn)"), sep(),
			themeBtn, layoutBtn, sep(),
			smallText(cmdSlideMode, "panel_left", "Slides", "Edit a slide at a time, in boxes, instead of as Markdown (Ctrl+Shift+E)"),
			small(cmdBold, "text_bold", "Bold"), small(cmdItalic, "text_italic", "Italic"),
			small(cmdStrike, "text_strikethrough", "Strikethrough"), small(cmdCode, "code", "Code"),
			small(cmdHeading, "text_header_1", "Heading"), small(cmdBullets, "text_bullet_list_ltr", "Bullets"),
			small(cmdNumbers, "text_number_list_ltr", "Numbering"), small(cmdOutdent, "text_indent_decrease", "Decrease indent"),
			small(cmdIndent, "text_indent_increase", "Increase indent"), sep(),
			smallText(cmdPresent, "play", "Present", "Present from the first slide (F5), Shift+F5 from this slide"),
		},
	}
	for _, row := range tb.rows {
		for _, it := range row {
			if it.kind != rbSep {
				tb.items[it.id] = it
			}
		}
	}
}

// SetLabel changes the text of a button with a label.
func (tb *Toolbar) SetLabel(id uint16, label string) {
	if it := tb.items[id]; it != nil && it.label != label {
		it.label = label
		tb.layout()
		invalidate(tb.Hwnd())
	}
}

// SetSwatch sets the colour bar of the text and highlight colour buttons.
func (tb *Toolbar) SetSwatch(id uint16, c uint32) {
	if it := tb.items[id]; it != nil && it.swatch != nil && *it.swatch != c {
		*it.swatch = c
		invalidate(tb.Hwnd())
	}
}

// SetChecked and SetEnabled change buttons; they repaint when needed.
func (tb *Toolbar) SetChecked(id uint16, on bool) {
	if it := tb.items[id]; it != nil && it.checked != on {
		it.checked = on
		procInvalidateRect.Call(uintptr(tb.Hwnd()), uintptr(unsafe.Pointer(&it.rc)), 0)
	}
}

func (tb *Toolbar) SetEnabled(id uint16, on bool) {
	if it := tb.items[id]; it != nil && it.disabled == on {
		it.disabled = !on
		procInvalidateRect.Call(uintptr(tb.Hwnd()), uintptr(unsafe.Pointer(&it.rc)), 0)
	}
}

// ShowDrop opens the menu of a dropdown button, from the keyboard.
func (tb *Toolbar) ShowDrop(id uint16) {
	it := tb.items[id]
	if it == nil || tb.OnDrop == nil {
		return
	}
	tb.pressed = it
	invalidate(tb.Hwnd())
	at := win.POINT{X: it.rc.Left, Y: it.rc.Bottom}
	tb.Hwnd().ClientToScreenPt(&at)
	tb.OnDrop(id, at)
	tb.pressed = nil
	invalidate(tb.Hwnd())
}

// MenuPoint is the screen point below a button of the menu row.
func (tb *Toolbar) MenuPoint(index int) win.POINT {
	if index < 0 || index >= len(tb.menuRects) {
		return win.POINT{}
	}
	r := tb.menuRects[index]
	at := win.POINT{X: r.Left, Y: r.Bottom}
	tb.Hwnd().ClientToScreenPt(&at)
	return at
}

// ShowMenu opens a menu of the menu row, with its button shown pressed.
func (tb *Toolbar) ShowMenu(index int) {
	if tb.OnMenu == nil || index < 0 || index >= len(tb.menus) {
		return
	}
	tb.openMenu = index
	invalidate(tb.Hwnd())
	tb.Hwnd().UpdateWindow()
	tb.OnMenu(index, tb.MenuPoint(index))
	tb.openMenu = -1
	invalidate(tb.Hwnd())
}

func (tb *Toolbar) events() {
	on := tb.ctl.On()
	on.WmCreate(func(_ ui.WmCreate) int {
		tb.createTooltip()
		return 0
	})
	on.WmSize(func(_ ui.WmSize) { tb.layout() })
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 })
	on.WmPaint(tb.paint)
	on.WmMouseMove(func(p ui.WmMouse) {
		it, menu := tb.hit(p.Pos())
		if it != tb.hot || menu != tb.hotMenu {
			tb.hot, tb.hotMenu = it, menu
			invalidate(tb.Hwnd())
		}
		trackLeave(tb.Hwnd())
	})
	on.Wm(co.WM_MOUSELEAVE, func(_ ui.Wm) uintptr {
		if tb.hot != nil || tb.hotMenu >= 0 {
			tb.hot, tb.hotMenu = nil, -1
			invalidate(tb.Hwnd())
		}
		return 0
	})
	on.WmLButtonDown(func(p ui.WmMouse) {
		pt := p.Pos()
		it, menu := tb.hit(pt)
		if menu >= 0 {
			tb.hotMenu = -1
			tb.ShowMenu(menu)
			return
		}
		if it == nil || it.disabled {
			return
		}
		if it.dropdown || it.split && inRect(it.arrow, pt) {
			tb.pressed = it
			invalidate(tb.Hwnd())
			at := win.POINT{X: it.rc.Left, Y: it.rc.Bottom}
			tb.Hwnd().ClientToScreenPt(&at)
			if tb.OnDrop != nil {
				tb.OnDrop(it.id, at)
			}
			tb.pressed = nil
			invalidate(tb.Hwnd())
			return
		}
		tb.pressed = it
		procSetCapture.Call(uintptr(tb.Hwnd()))
		invalidate(tb.Hwnd())
	})
	on.WmLButtonUp(func(p ui.WmMouse) {
		procReleaseCapture.Call()
		it := tb.pressed
		tb.pressed = nil
		invalidate(tb.Hwnd())
		if it == nil {
			return
		}
		if hit, _ := tb.hit(p.Pos()); hit == it && tb.OnCommand != nil {
			tb.OnCommand(it.id)
		}
	})
	on.WmLButtonDblClk(func(p ui.WmMouse) {
		if it, _ := tb.hit(p.Pos()); it != nil && !it.dropdown && !it.disabled && tb.OnCommand != nil {
			tb.OnCommand(it.id)
		}
	})
}

func (tb *Toolbar) createTooltip() {
	hInst, _ := tb.Hwnd().HInstance()
	h, _, _ := procCreateWindowExW.Call(0x00000008, uintptr(unsafe.Pointer(utf16Ptr("tooltips_class32"))), 0,
		uintptr(co.WS_POPUP)|0x01|0x02, // TTS_ALWAYSTIP | TTS_NOPREFIX
		0x80000000, 0x80000000, 0x80000000, 0x80000000, uintptr(tb.Hwnd()), 0, uintptr(hInst), 0)
	tb.tooltip = win.HWND(h)
	tb.tooltip.SendMessage(co.WM_SETFONT, win.WPARAM(uiFont(0, 0)), 0)
}

// toolInfo is TOOLINFOW.
type toolInfo struct {
	size     uint32
	flags    uint32
	hwnd     uintptr
	id       uintptr
	rect     win.RECT
	hinst    uintptr
	text     *uint16
	lparam   uintptr
	reserved uintptr
}

const (
	ttmAddTool  = wmUser + 50
	ttmDelTool  = wmUser + 51
	ttfSubclass = 0x0010
)

// updateTooltips puts a tool on every button.
func (tb *Toolbar) updateTooltips() {
	if tb.tooltip == 0 {
		return
	}
	for i := range tb.tipTexts {
		ti := toolInfo{hwnd: uintptr(tb.Hwnd()), id: uintptr(i + 1)}
		ti.size = uint32(unsafe.Sizeof(ti))
		tb.tooltip.SendMessage(co.WM(ttmDelTool), 0, win.LPARAM(unsafe.Pointer(&ti)))
	}
	tb.tipTexts = tb.tipTexts[:0]
	for _, row := range tb.rows {
		for _, it := range row {
			if it.tip == "" || it.kind == rbCombo || it.kind == rbSep {
				continue
			}
			text, _ := syscall.UTF16FromString(it.tip)
			tb.tipTexts = append(tb.tipTexts, text)
			ti := toolInfo{flags: ttfSubclass, hwnd: uintptr(tb.Hwnd()), id: uintptr(len(tb.tipTexts)), rect: it.rc, text: &text[0]}
			ti.size = uint32(unsafe.Sizeof(ti))
			tb.tooltip.SendMessage(co.WM(ttmAddTool), 0, win.LPARAM(unsafe.Pointer(&ti)))
		}
	}
}

func (tb *Toolbar) hit(pt win.POINT) (*rbItem, int) {
	for i, r := range tb.menuRects {
		if inRect(r, pt) {
			return nil, i
		}
	}
	for _, row := range tb.rows {
		for _, it := range row {
			if (it.kind == rbSmall || it.kind == rbSmallText) && inRect(it.rc, pt) {
				return it, -1
			}
		}
	}
	return nil, -1
}

// layout places the menu buttons and the toolbar buttons.
func (tb *Toolbar) layout() {
	h := tb.Hwnd()
	hdc, _, _ := procGetDC.Call(uintptr(h))
	defer procReleaseDC.Call(uintptr(h), hdc)
	font := uiFont(0, 0)
	tb.menuRects = tb.menuRects[:0]
	x := px(4)
	for _, m := range tb.menus {
		w, _ := textSize(hdc, font, stripAmp(m))
		w += px(16)
		tb.menuRects = append(tb.menuRects, win.RECT{Left: x, Top: px(1), Right: x + w, Bottom: px(menuRowH) - 1})
		x += w
	}
	for r, row := range tb.rows {
		top := px(menuRowH) + int32(r)*px(barRowH)
		x := px(6)
		for _, it := range row {
			var w int32
			switch it.kind {
			case rbSep:
				w = px(9)
				it.rc = win.RECT{Left: x, Top: top + px(6), Right: x + w, Bottom: top + px(barRowH) - px(6)}
			case rbCombo:
				w = px(it.width)
				it.rc = win.RECT{Left: x, Top: top, Right: x + w, Bottom: top + px(barRowH)}
				if it.combo != 0 {
					it.combo.SetWindowPos(0, win.POINT{X: x, Y: top + (px(barRowH)-px(23))/2}, win.SIZE{Cx: w, Cy: px(300)}, co.SWP_NOZORDER|co.SWP_NOACTIVATE)
				}
				w += px(4)
			default:
				w = px(30)
				if it.kind == rbSmallText {
					tw, _ := textSize(hdc, font, it.label)
					w = px(38) + tw
				}
				if it.split || it.dropdown {
					w += px(12)
				}
				it.rc = win.RECT{Left: x, Top: top + px(3), Right: x + w, Bottom: top + px(barRowH) - px(3)}
				if it.split {
					it.arrow = win.RECT{Left: it.rc.Right - px(13), Top: it.rc.Top, Right: it.rc.Right, Bottom: it.rc.Bottom}
				}
				w += px(1)
			}
			x += w
		}
	}
	tb.updateTooltips()
}

func stripAmp(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r != '&' {
			out = append(out, r)
		}
	}
	return string(out)
}

func (tb *Toolbar) paint() {
	h := tb.Hwnd()
	var ps win.PAINTSTRUCT
	hdcW, err := h.BeginPaint(&ps)
	if err != nil {
		return
	}
	defer h.EndPaint(&ps)
	rc, _ := h.GetClientRect()
	buf := newBuffer(uintptr(hdcW), rc.Right, rc.Bottom)
	hdc := buf.hdc
	fillRect(hdc, &rc, colors.bar)
	old, _, _ := procSelectObject.Call(hdc, uiFont(0, 0))

	// The menu row; the underline of the access key shows with Alt, as in
	// Windows menus.
	for i, r := range tb.menuRects {
		if i == tb.openMenu {
			roundRect(hdc, r, px(4), colors.pressed, 0xFFFFFFFF)
		} else if i == tb.hotMenu {
			roundRect(hdc, r, px(4), colors.hot, 0xFFFFFFFF)
		}
		u, _ := syscall.UTF16FromString(tb.menus[i])
		procSetBkMode.Call(hdc, 1)
		procSetTextColor.Call(hdc, uintptr(colors.text))
		flags := uintptr(dtCenter | dtVCenter | dtSingleLine)
		if !keyDown(co.VK_MENU) {
			flags |= 0x00100000 // DT_HIDEPREFIX
		}
		rr := r
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&u[0])), ^uintptr(0), uintptr(unsafe.Pointer(&rr)), flags)
	}
	for r := range tb.rows {
		y := px(menuRowH) + int32(r)*px(barRowH)
		line(hdc, 0, y, rc.Right, y, colors.barLine)
	}
	for _, row := range tb.rows {
		for _, it := range row {
			switch it.kind {
			case rbSep:
				cx := (it.rc.Left + it.rc.Right) / 2
				line(hdc, cx, it.rc.Top, cx, it.rc.Bottom, colors.barLine)
			case rbCombo:
			default:
				paintButton(hdc, it, tb.hot == it, tb.pressed == it)
			}
		}
	}
	line(hdc, 0, rc.Bottom-1, rc.Right, rc.Bottom-1, colors.barLine)
	procSelectObject.Call(hdc, old)
	buf.blit(uintptr(hdcW), 0, 0)
}

// paintButton draws a button of a toolbar.
func paintButton(hdc uintptr, it *rbItem, hot, pressed bool) {
	r := it.rc
	fg := colors.text
	if it.disabled {
		fg = colors.textDim
	}
	bg := uint32(0xFFFFFFFF)
	switch {
	case it.disabled:
	case pressed:
		bg = colors.pressed
	case it.checked:
		bg = colors.checked
	case hot:
		bg = colors.hot
	}
	if bg != 0xFFFFFFFF {
		border := uint32(0xFFFFFFFF)
		if it.checked {
			border = colors.checkedLine
		}
		roundRect(hdc, r, px(6), bg, border)
		if it.split && hot && !it.checked {
			line(hdc, it.arrow.Left, r.Top+px(4), it.arrow.Left, r.Bottom-px(4), colors.barLine)
		}
	}
	size := int(px(20))
	switch it.kind {
	case rbSmall:
		right := r.Right
		if it.split || it.dropdown {
			right -= px(12)
			drawIcon(hdc, "chevron_down", right, (r.Top+r.Bottom-px(10))/2, int(px(10)), fg)
		}
		ix := (r.Left + right - int32(size)) / 2
		iy := (r.Top + r.Bottom - int32(size)) / 2
		if it.swatch != nil {
			iy -= px(2)
		}
		drawIcon(hdc, it.icon, ix, iy, size, fg)
		if it.swatch != nil {
			bar := win.RECT{Left: ix + px(2), Top: iy + int32(size) - px(1), Right: ix + int32(size) - px(2), Bottom: iy + int32(size) + px(3)}
			fillRect(hdc, &bar, *it.swatch)
		}
	case rbSmallText:
		drawIcon(hdc, it.icon, r.Left+px(6), (r.Top+r.Bottom-int32(size))/2, size, fg)
		right := r.Right
		if it.split || it.dropdown {
			right -= px(12)
			drawIcon(hdc, "chevron_down", right, (r.Top+r.Bottom-px(10))/2, int(px(10)), fg)
		}
		tr := win.RECT{Left: r.Left + px(32), Top: r.Top, Right: right, Bottom: r.Bottom}
		drawText(hdc, it.label, tr, dtVCenter|dtSingleLine|dtEndEllipsis, fg)
	}
}

func smallText(id uint16, icon, label, tip string) *rbItem {
	return &rbItem{id: id, icon: icon, label: label, tip: tip, kind: rbSmallText}
}

func inRect(rc win.RECT, pt win.POINT) bool {
	return pt.X >= rc.Left && pt.X < rc.Right && pt.Y >= rc.Top && pt.Y < rc.Bottom
}
