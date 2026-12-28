//go:build windows

package ui

// The property grid: the slide's meta fields as a table of names and
// values, in the way of the Properties window of Visual Basic. An empty
// value means the default, which is shown dimmed. A click on a value (or
// Enter, or F2) edits it in place: a list for fields with choices, a text
// box for the others. Delete empties a value.

import (
	"slices"
	"syscall"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

const (
	idPropEdit  = 3001
	idPropCombo = 3002

	cbResetContent = 0x014B
	cbShowDropDown = 0x014F
	cbnKillFocus   = 4
	enKillFocus    = 0x0200
	emSetSel       = 0x00B1
	wmPropDestroy  = co.WM(wmUser + 150) // destroys the editor in wParam, later
)

// prop is a row of the grid; a row without a key is the heading of a
// section.
type prop struct {
	key, name, help string
	choices         func() []string       // nil for text; without any it cannot be changed
	required        bool                  // no empty value: no default
	fixed           bool                  // only shown, not to change
	show            func(v string) string // how a value is shown, nil for as it is
	pick            func(at win.POINT)    // shows a menu to choose from, instead of a list
}

type propGrid struct {
	ctl   *ui.Control
	props []prop
	// values are the values of the rows, "" for the default; defaults
	// are what the default is, to show dimmed.
	values, defaults []string
	sel              int
	want             string // the key of the row the user selected, also when it is not there now
	// editor is the box that edits row editing in place, 0 for none.
	editor  win.HWND
	editing int
	choices []string
	// OnChange is called when the user changes a value.
	OnChange func(key, value string)
}

var (
	gridSubclass = syscall.NewCallback(gridEditorProc)
	// editingGrid is the grid whose text box has the subclass.
	editingGrid *propGrid
)

func newPropGrid(parent ui.Parent, props []prop) *propGrid {
	g := &propGrid{props: props, values: make([]string, len(props)), defaults: make([]string, len(props)), editing: -1}
	g.sel = g.next(-1, 1)
	g.ctl = ui.NewControl(parent, ui.OptsControl().
		ClassName("Deck4WinProperties").
		ClassCursor(win.HCURSOR(loadCursor(idcArrow))).
		Style(co.WS_CHILD|co.WS_TABSTOP|co.WS_CLIPCHILDREN).
		Size(240, 300))
	on := g.ctl.On()
	on.WmSize(func(_ ui.WmSize) {
		g.endEdit(true)
		invalidate(g.Hwnd())
	})
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 })
	on.WmPaint(g.paint)
	on.WmLButtonDown(func(m ui.WmMouse) {
		g.Hwnd().SetFocus()
		if r := g.hit(m.Pos().Y); r >= 0 && g.props[r].key != "" {
			g.selectRow(r)
			if m.Pos().X >= g.split() {
				g.beginEdit(r)
			}
		}
	})
	on.WmKeyDown(func(k ui.WmKey) {
		switch k.VirtualKeyCode() {
		case co.VK_UP:
			g.selectRow(g.next(g.sel, -1))
		case co.VK_DOWN:
			g.selectRow(g.next(g.sel, 1))
		case co.VK_HOME:
			g.selectRow(g.next(-1, 1))
		case co.VK_END:
			g.selectRow(g.next(len(g.props), -1))
		case co.VK_RETURN, co.VK_F2:
			g.beginEdit(g.sel)
		case co.VK_DELETE, co.VK_BACK:
			if p := g.props[g.sel]; !p.required && !p.fixed {
				g.set(g.sel, "")
			}
		}
	})
	on.Wm(co.WM_GETDLGCODE, func(_ ui.Wm) uintptr { return 0x0001 }) // DLGC_WANTARROWS
	on.WmSetFocus(func(_ ui.WmSetFocus) { invalidate(g.Hwnd()) })
	on.WmKillFocus(func(_ ui.WmKillFocus) { invalidate(g.Hwnd()) })
	on.WmCommand(idPropCombo, co.CMD(cbnSelChange), func() {
		if g.editing >= 0 {
			if k := int(sendMsg(g.editor, cbGetCurSel, 0, 0)); k >= 0 && k < len(g.choices) {
				g.set(g.editing, g.choices[k])
			}
		}
	})
	on.WmCommand(idPropCombo, co.CMD(cbnKillFocus), func() { g.endEdit(false) })
	on.WmCommand(idPropEdit, co.CMD(enKillFocus), func() { g.endEdit(true) })
	on.Wm(wmPropDestroy, func(m ui.Wm) uintptr {
		procDestroyWindow.Call(uintptr(m.WParam))
		return 0
	})
	return g
}

func (g *propGrid) Hwnd() win.HWND { return g.ctl.Hwnd() }

// SetRows changes the rows, when they are others. The row that was selected
// stays so when it is still there.
func (g *propGrid) SetRows(props []prop) {
	if slices.EqualFunc(g.props, props, func(a, b prop) bool { return a.key == b.key && a.name == b.name }) {
		return
	}
	g.endEdit(false)
	g.props, g.values, g.defaults = props, make([]string, len(props)), make([]string, len(props))
	g.sel = slices.IndexFunc(props, func(p prop) bool { return p.key == g.want })
	if g.sel < 0 {
		g.sel = g.next(-1, 1)
	}
}

// SetValues shows the values of a slide, by key; defaults are shown
// dimmed for the empty ones.
func (g *propGrid) SetValues(values, defaults map[string]string) {
	g.endEdit(false)
	for i, p := range g.props {
		g.values[i], g.defaults[i] = values[p.key], defaults[p.key]
	}
	invalidate(g.Hwnd())
}

func (g *propGrid) rowH() int32  { return px(22) }
func (g *propGrid) headH() int32 { return px(26) }
func (g *propGrid) helpH() int32 { return px(72) }
func (g *propGrid) split() int32 {
	rc, _ := g.Hwnd().GetClientRect()
	return max(px(70), rc.Right*42/100)
}

func (g *propGrid) rowRect(r int) win.RECT {
	rc, _ := g.Hwnd().GetClientRect()
	top := g.headH() + int32(r)*g.rowH()
	return win.RECT{Left: 0, Top: top, Right: rc.Right, Bottom: top + g.rowH()}
}

func (g *propGrid) hit(y int32) int {
	if y < g.headH() {
		return -1
	}
	if r := int((y - g.headH()) / g.rowH()); r < len(g.props) {
		return r
	}
	return -1
}

// next is the first row with a key after r in direction dir, or r when
// there is none.
func (g *propGrid) next(r, dir int) int {
	for i := r + dir; i >= 0 && i < len(g.props); i += dir {
		if g.props[i].key != "" {
			return i
		}
	}
	return r
}

func (g *propGrid) selectRow(r int) {
	if r < 0 || r >= len(g.props) || g.props[r].key == "" {
		return
	}
	if r != g.sel {
		g.endEdit(true)
		g.sel = r
	}
	g.want = g.props[r].key
	invalidate(g.Hwnd())
}

// set changes a value, as the user did.
func (g *propGrid) set(r int, v string) {
	if g.values[r] == v {
		return
	}
	g.values[r] = v
	invalidate(g.Hwnd())
	if g.OnChange != nil {
		g.OnChange(g.props[r].key, v)
	}
}

// beginEdit puts a box over the value of row r.
func (g *propGrid) beginEdit(r int) {
	if r < 0 || r >= len(g.props) || g.props[r].key == "" {
		return
	}
	if p := g.props[r]; p.fixed || p.choices != nil && len(p.choices()) == 0 {
		g.selectRow(r)
		return
	}
	if g.editing == r && g.editor != 0 {
		g.editor.SetFocus()
		return
	}
	key := g.props[r].key
	g.endEdit(true)
	if r >= len(g.props) || g.props[r].key != key {
		return // the rows are others after that change
	}
	g.sel, g.editing, g.want = r, r, key
	p := g.props[r]
	rc := g.rowRect(r)
	if p.pick != nil {
		g.editing = -1
		invalidate(g.Hwnd())
		at := win.POINT{X: g.split() + 1, Y: rc.Bottom}
		g.Hwnd().ClientToScreenPt(&at)
		p.pick(at)
		return
	}
	x, w := g.split()+1, rc.Right-g.split()-1
	parent := g.Hwnd()
	if p.choices != nil {
		g.choices = p.choices()
		if !p.required {
			g.choices = append([]string{""}, g.choices...)
		}
		h := childWindow(parent, "COMBOBOX", wsVScroll|0x0003, 0, idPropCombo) // CBS_DROPDOWNLIST
		sendMsg(h, wmSetFont, uiFont(0, 0), 1)
		cur := 0
		for i, c := range g.choices {
			label := c
			if c == "" {
				label = "(default: " + g.defaults[r] + ")"
				if g.defaults[r] == "" {
					label = "(default)"
				}
			}
			sendMsg(h, cbAddString, 0, uintptr(unsafe.Pointer(utf16Ptr(label))))
			if c == g.values[r] {
				cur = i
			}
		}
		sendMsg(h, cbSetCurSel, uintptr(cur), 0)
		h.SetWindowPos(0, win.POINT{X: x, Y: rc.Top}, win.SIZE{Cx: w, Cy: px(260)}, co.SWP_NOZORDER|co.SWP_SHOWWINDOW)
		g.editor = h
		h.SetFocus()
		sendMsg(h, cbShowDropDown, 1, 0)
	} else {
		h := childWindow(parent, "EDIT", esAutoHScroll, 0, idPropEdit)
		sendMsg(h, wmSetFont, uiFont(0, 0), 1)
		setWindowText(h, g.values[r])
		h.SetWindowPos(0, win.POINT{X: x + px(3), Y: rc.Top + px(3)}, win.SIZE{Cx: w - px(4), Cy: rc.Bottom - rc.Top - px(4)}, co.SWP_NOZORDER|co.SWP_SHOWWINDOW)
		editingGrid = g
		procSetWindowSubclass.Call(uintptr(h), gridSubclass, 0x5052, 0)
		g.editor = h
		h.SetFocus()
		sendMsg(h, emSetSel, 0, ^uintptr(0))
	}
	invalidate(g.Hwnd())
}

// endEdit takes the box away; keep writes a text box's value.
func (g *propGrid) endEdit(keep bool) {
	h, r := g.editor, g.editing
	if h == 0 {
		return
	}
	g.editor, g.editing = 0, -1
	if keep && g.props[r].choices == nil {
		g.set(r, trimLine(windowText(h)))
	}
	h.ShowWindow(co.SW_HIDE)
	// Not now: this may run in a notification of the box itself.
	g.Hwnd().PostMessage(wmPropDestroy, win.WPARAM(h), 0)
	invalidate(g.Hwnd())
}

func trimLine(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}

// gridEditorProc gives Enter and Escape to the text box of the grid.
func gridEditorProc(hwnd, msg, wParam, lParam, id, ref uintptr) uintptr {
	g := editingGrid
	switch co.WM(msg) {
	case co.WM_GETDLGCODE:
		return 0x0004 | 0x0080 // DLGC_WANTALLKEYS | DLGC_WANTCHARS
	case co.WM_KEYDOWN:
		switch co.VK(wParam) {
		case co.VK_RETURN, co.VK_TAB:
			g.endEdit(true)
			g.Hwnd().SetFocus()
			return 0
		case co.VK_ESCAPE:
			g.endEdit(false)
			g.Hwnd().SetFocus()
			return 0
		}
	case co.WM_CHAR:
		if wParam == '\r' || wParam == '\t' || wParam == 0x1b {
			return 0 // no beep
		}
	}
	r, _, _ := procDefSubclassProc.Call(hwnd, msg, wParam, lParam)
	return r
}

func (g *propGrid) paint() {
	hw := g.Hwnd()
	var ps win.PAINTSTRUCT
	hdcW, err := hw.BeginPaint(&ps)
	if err != nil {
		return
	}
	defer hw.EndPaint(&ps)
	rc, _ := hw.GetClientRect()
	buf := newBuffer(uintptr(hdcW), rc.Right, rc.Bottom)
	hdc := buf.hdc
	fillRect(hdc, &rc, colors.bar)
	left := win.RECT{Right: 1, Bottom: rc.Bottom}
	fillRect(hdc, &left, colors.barLine)

	const single = 0x0020 | 0x0004 | 0x8000 // DT_SINGLELINE | DT_VCENTER | DT_END_ELLIPSIS
	bold, _, _ := procSelectObject.Call(hdc, uiFont(0, 600))
	head := win.RECT{Left: px(8), Right: rc.Right, Bottom: g.headH()}
	drawText(hdc, "Properties", head, single, colors.text)
	procSelectObject.Call(hdc, uiFont(0, 0))

	split := g.split()
	focused := hw == win.HWND(must(procGetFocus.Call()))
	for r, p := range g.props {
		row := g.rowRect(r)
		if p.key == "" {
			// The heading of a section, across the grid.
			fillRect(hdc, &row, colors.checked)
			line(hdc, 1, row.Bottom-1, rc.Right, row.Bottom-1, colors.barLine)
			t := win.RECT{Left: px(8), Top: row.Top, Right: rc.Right, Bottom: row.Bottom}
			procSelectObject.Call(hdc, uiFont(0, 600))
			drawText(hdc, p.name, t, single, colors.text)
			procSelectObject.Call(hdc, uiFont(0, 0))
			continue
		}
		name := win.RECT{Left: 1, Top: row.Top, Right: split, Bottom: row.Bottom}
		value := win.RECT{Left: split + 1, Top: row.Top, Right: rc.Right, Bottom: row.Bottom}
		nameText := colors.text
		if r == g.sel {
			if focused || g.editor != 0 {
				fillRect(hdc, &name, colors.accent)
				nameText = colors.accentText
			} else {
				fillRect(hdc, &name, colors.checked)
			}
		}
		fillRect(hdc, &value, colors.field)
		line(hdc, 1, row.Bottom-1, rc.Right, row.Bottom-1, colors.barLine)
		line(hdc, split, row.Top, split, row.Bottom, colors.barLine)
		name.Left += px(8)
		drawText(hdc, p.name, name, single, nameText)
		if r == g.editing {
			continue
		}
		value.Left += px(5)
		v, c := g.values[r], colors.text
		if v == "" {
			v, c = g.defaults[r], colors.textDim
			if v == "" {
				v = "(default)"
			}
		}
		if p.show != nil {
			v = p.show(v)
		}
		drawText(hdc, v, value, single, c)
		if p.choices != nil && len(p.choices()) > 0 || p.pick != nil {
			arrow := win.RECT{Left: rc.Right - px(18), Top: row.Top, Right: rc.Right - px(4), Bottom: row.Bottom}
			drawText(hdc, "▾", arrow, single|0x0001, colors.textDim) // DT_CENTER
		}
	}

	// The help of the selected row, at the bottom.
	help := win.RECT{Left: 1, Top: rc.Bottom - g.helpH(), Right: rc.Right, Bottom: rc.Bottom}
	line(hdc, 1, help.Top, rc.Right, help.Top, colors.barLine)
	if g.sel >= 0 && g.sel < len(g.props) {
		p := g.props[g.sel]
		t := win.RECT{Left: px(8), Top: help.Top + px(6), Right: rc.Right - px(8), Bottom: help.Top + px(24)}
		procSelectObject.Call(hdc, uiFont(0, 600))
		drawText(hdc, p.name, t, single, colors.text)
		procSelectObject.Call(hdc, uiFont(0, 0))
		t.Top, t.Bottom = t.Bottom, help.Bottom-px(4)
		drawText(hdc, p.help, t, 0x0010|0x2000, colors.textDim) // DT_WORDBREAK | DT_EDITCONTROL
	}
	procSelectObject.Call(hdc, bold)
	buf.blit(uintptr(hdcW), 0, 0)
}

func must(r, _ uintptr, _ error) uintptr { return r }
