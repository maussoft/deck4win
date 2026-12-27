//go:build windows

package ui

// The slide editor, the way the app edits a deck, in the way of
// PowerPoint: a drawer on the left shows the slides small, with a menu to
// add, duplicate, move and delete them; the current slide is shown large,
// and below it each part of it has a box of its own: the title, a rich
// text box per column, and a plain one for the speaker notes. On the right
// the slide's meta fields are a property grid, empty for the default.
//
// The Markdown stays the document: the (hidden) editor holds it, and every
// change in a box rewrites the slide in it, as package deck writes a
// deck.SlideDoc. So saving, undo of the whole deck and the other mode all
// keep working.

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/maussoft/deck4win/internal/deck"
	"github.com/maussoft/deck4win/internal/doc"
	"github.com/maussoft/deck4win/internal/render"
	"github.com/maussoft/deck4win/internal/theme"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

const (
	idTitle  = 2001
	idNotes  = 2002
	idPart0  = 2100 // + the index of the column
	maxParts = 6

	timerSlideEdit = 5

	cbAddString   = 0x0143
	cbGetCurSel   = 0x0147
	cbSetCurSel   = 0x014E
	cbnSelChange  = 1
	emSetCueBnr   = 0x1501
	wmSetFont     = 0x0030
	wmUndoMsg     = 0x0304
	wsChild       = 0x40000000
	wsTabStop     = 0x00010000
	wsVScroll     = 0x00200000
	wsExEdge      = 0x00000200
	esAutoHScroll = 0x0080
	esMultiline   = 0x0004
	esAutoVScroll = 0x0040
	esWantReturn  = 0x1000
)

// slideProps are the rows of the property grid.
func (sm *slideMode) slideProps() []prop {
	list := func(l ...string) func() []string { return func() []string { return l } }
	return []prop{
		{name: "Slide"},
		{key: "layout", name: "Layout", help: "How the slide is laid out, from the layouts of the theme. Default: chosen from what is on the slide.",
			show: theme.LayoutTitle,
			pick: func(at win.POINT) {
				sm.commit()
				sm.a.pickLayout(at)
				sm.slideShown(sm.a.slide)
			}},
		{key: "columns", name: "Columns", help: "The number of columns of content. Fewer joins the text of the last column to the one before it.",
			choices: list("1", "2", "3", "4", "5", "6"), required: true},
		{key: "transition", name: "Transition", help: "How the slide comes in when presenting. Default: the deck's.",
			choices: list(deck.Transitions...)},
		{key: "build", name: "Build", help: "How the points of the lists come in when presenting: no (all at once), appear, fade or slide, one by one. Default: the deck's.",
			choices: list(deck.Builds...)},
		{key: "numbering", name: "Numbering", help: "show: a slide number; hide: no number, but counted; skip: not counted either. Default: the deck's.",
			choices: list("show", "hide", "skip")},
		{key: "header", name: "Header", help: "The text of the theme's header on this slide. Default: the deck's."},
		{key: "footer", name: "Footer", help: "The text of the theme's footer on this slide. Default: the deck's."},
		{key: "background", name: "Background", help: "A picture covering the slide, relative to the deck. Default: the deck's."},
		{name: "Deck"},
		{key: "deck.transition", name: "Transition", help: "How every slide comes in when presenting, unless the slide has its own. Default: the theme's.",
			choices: list(deck.Transitions...)},
		{key: "deck.build", name: "Build", help: "How the points of the lists come in on every slide, unless the slide has its own: no (all at once), appear, fade or slide, one by one.",
			choices: list(deck.Builds...)},
		{key: "deck.numbering", name: "Numbering", help: "Whether the slides have a number: show, or hide.",
			choices: list("show", "hide")},
		{key: "deck.header", name: "Header", help: "The text of the theme's header on every slide."},
		{key: "deck.footer", name: "Footer", help: "The text of the theme's footer on every slide."},
		{key: "deck.background", name: "Background", help: "A picture covering every slide, relative to the deck."},
	}
}

type slideMode struct {
	a  *App
	on bool

	drawer     *drawer
	props      *propGrid
	title      win.HWND
	notes      win.HWND
	parts      []*richBox
	shown      int // the number of column boxes in use
	lastFocus  win.HWND
	notesLabel win.RECT

	loaded  int    // the slide in the boxes, -1 for none
	source  string // its text in the file, as loaded or written
	sd      *deck.SlideDoc
	meta    deck.SlideMeta // the meta fields as the grid has them
	part    *doc.Part
	filling bool // the boxes are being filled: their changes are not edits
	writing bool // the slide is being written into the editor
	dirty   bool
}

func newSlideMode(a *App) *slideMode {
	sm := &slideMode{a: a, loaded: -1}
	sm.drawer = newDrawer(a.wnd, sm)
	sm.props = newPropGrid(a.wnd, sm.slideProps())
	sm.props.OnChange = sm.propChanged
	return sm
}

// create makes the boxes, hidden; the main window calls it when it is
// created.
func (sm *slideMode) create() {
	parent := sm.a.wnd.Hwnd()
	sm.title = childWindow(parent, "EDIT", wsTabStop|esAutoHScroll, wsExEdge, idTitle)
	sm.notes = childWindow(parent, "EDIT", wsTabStop|wsVScroll|esMultiline|esAutoVScroll|esWantReturn, wsExEdge, idNotes)
	sendMsg(sm.title, emSetCueBnr, 1, uintptr(unsafe.Pointer(utf16Ptr("Title"))))
	sendMsg(sm.notes, emSetCueBnr, 1, uintptr(unsafe.Pointer(utf16Ptr("What to say with this slide"))))
	sendMsg(sm.notes, wmSetFont, uiFont(0, 0), 1)
	sendMsg(sm.title, wmSetFont, uiFont(40, 600), 1)
	for i := range maxParts {
		sm.parts = append(sm.parts, newRichBox(parent, idPart0+i))
	}
}

// events wires the notifications of the boxes; the main window's events
// call it.
func (sm *slideMode) events(on *ui.WindowEvents) {
	changed := func() {
		if sm.filling {
			return
		}
		sm.dirty = true
		sm.a.wnd.Hwnd().SetTimer(timerSlideEdit, 300)
	}
	on.WmCommand(idTitle, co.CMD(enChange), changed)
	on.WmCommand(idNotes, co.CMD(enChange), changed)
	for i := range maxParts {
		on.WmCommand(uint16(idPart0+i), co.CMD(enChange), changed)
		on.WmCommand(uint16(idPart0+i), co.CMD(0x0100), func() { sm.lastFocus = sm.parts[i].hwnd }) // EN_SETFOCUS
	}
	on.WmCommand(idTitle, co.CMD(0x0100), func() { sm.lastFocus = sm.title })
	on.WmCommand(idNotes, co.CMD(0x0100), func() { sm.lastFocus = sm.notes })
	on.WmTimer(timerSlideEdit, func() { sm.commit() })
}

func childWindow(parent win.HWND, class string, style, exStyle uintptr, id int) win.HWND {
	hInst, _ := parent.HInstance()
	h, _, _ := procCreateWindowExW.Call(exStyle, uintptr(unsafe.Pointer(utf16Ptr(class))), 0, wsChild|style,
		0, 0, 100, 24, uintptr(parent), uintptr(id), uintptr(hInst), 0)
	return win.HWND(h)
}

func sendMsg(h win.HWND, msg uint32, w, l uintptr) uintptr {
	r, _, _ := procSendMessageW.Call(uintptr(h), uintptr(msg), w, l)
	return r
}

func show(h win.HWND, on bool) {
	if on {
		h.ShowWindow(co.SW_SHOWNA)
	} else {
		h.ShowWindow(co.SW_HIDE)
	}
}

// setOn switches the mode on or off.
func (sm *slideMode) setOn(on bool) {
	if on == sm.on {
		return
	}
	a := sm.a
	if !on {
		sm.commit()
	}
	sm.on = on
	sm.loaded = -1
	a.reparse()
	for _, h := range sm.controls() {
		show(h, false)
	}
	show(sm.drawer.Hwnd(), on)
	show(sm.props.Hwnd(), on)
	show(a.ed.Hwnd(), !on)
	if on {
		sm.load(a.slide)
	}
	a.layout()
	a.redraw()
	sm.focus()
}

func (sm *slideMode) controls() []win.HWND {
	out := []win.HWND{sm.title, sm.notes}
	for _, b := range sm.parts {
		out = append(out, b.hwnd)
	}
	return out
}

// focus puts the keyboard in the box that had it last.
func (sm *slideMode) focus() {
	if !sm.on {
		sm.a.ed.Hwnd().SetFocus()
		return
	}
	h := sm.lastFocus
	if h == 0 || !h.IsWindowVisible() {
		h = sm.title
	}
	h.SetFocus()
}

// focusedBox is the column box with the keyboard, or the last one that had
// it.
func (sm *slideMode) focusedBox() *richBox {
	for _, b := range sm.parts[:sm.shown] {
		if b.hwnd == sm.lastFocus {
			return b
		}
	}
	return nil
}

// layout places the drawer, the preview, the boxes and the property grid
// in rc.
func (sm *slideMode) layout(rc win.RECT) {
	flags := co.SWP_NOZORDER | co.SWP_NOACTIVATE
	place := func(h win.HWND, x, y, w, hh int32) {
		h.SetWindowPos(0, win.POINT{X: x, Y: y}, win.SIZE{Cx: max(0, w), Cy: max(0, hh)}, flags|co.SWP_SHOWWINDOW)
	}
	dw, gw := px(200), px(250)
	place(sm.drawer.Hwnd(), rc.Left, rc.Top, dw, rc.Bottom-rc.Top)
	place(sm.props.Hwnd(), rc.Right-gw, rc.Top, gw, rc.Bottom-rc.Top)
	right := rc.Right - gw
	m := px(8)
	x0, w := rc.Left+dw+m, right-rc.Left-dw-2*m
	h := rc.Bottom - rc.Top
	pvH := max(px(120), h*40/100)
	place(sm.a.pv.Hwnd(), rc.Left+dw, rc.Top, right-rc.Left-dw, pvH)
	y := rc.Top + pvH + m
	titleH := px(34)
	place(sm.title, x0, y, w, titleH)
	y += titleH + m
	notesH := max(px(56), h*13/100)
	labelH := px(18)
	partsH := rc.Bottom - y - notesH - labelH - 2*m
	n := int32(max(1, sm.shown))
	cw := (w - (n-1)*m) / n
	for i, b := range sm.parts {
		if i < sm.shown {
			place(b.hwnd, x0+int32(i)*(cw+m), y, cw, partsH)
		} else {
			show(b.hwnd, false)
		}
	}
	y += partsH + m + labelH
	place(sm.notes, x0, y, w, notesH)
	sm.notesLabel = win.RECT{Left: x0, Top: y - labelH, Right: x0 + w, Bottom: y}
}

// paintLabels draws the labels of the boxes on the window's background.
func (sm *slideMode) paintLabels(hdc uintptr) {
	if !sm.on {
		return
	}
	old, _, _ := procSelectObject.Call(hdc, uiFont(0, 0))
	drawText(hdc, "Speaker notes", sm.notesLabel, 0x0020|0x0004, colors.textDim) // DT_SINGLELINE | DT_VCENTER
	procSelectObject.Call(hdc, old)
}

// ---- loading and writing a slide ----

// slideRange is where slide i is in the lines of the file: from the line
// after its separator up to the next separator, and what goes before its
// meta fields when it has none yet.
func (sm *slideMode) slideRange(i int) (from, to int, open string) {
	d := sm.a.doc.Deck
	s := d.Slides[i]
	switch {
	case s.Sep >= 0:
		from = s.Sep + 1
	case i == 0:
		open = "---\n---\n"
	default:
		from, open = s.Line, "---\n" // a slide that starts at a heading
	}
	return from, s.EndLine + 1, open
}

func (sm *slideMode) slideText(i int) string {
	from, to, _ := sm.slideRange(i)
	lines := strings.Split(sm.a.text, "\n")
	return strings.Join(lines[min(from, len(lines)):min(to, len(lines))], "\n")
}

// load fills the boxes with slide i.
func (sm *slideMode) load(i int) {
	a := sm.a
	slides := a.doc.Deck.Slides
	if len(slides) == 0 {
		sm.loaded = -1
		return
	}
	i = max(0, min(i, len(slides)-1))
	docs := deck.ParseDocument(a.text)
	if i >= len(docs.Slides) {
		return
	}
	sm.filling = true
	defer func() { sm.filling = false }()
	sm.loaded, sm.sd, sm.source, sm.dirty = i, docs.Slides[i], sm.slideText(i), false
	sm.part = &doc.Part{Dir: a.dir()}
	sd := sm.sd
	sm.meta = sd.Meta
	// The title box is plain text: it shows the title as it reads.
	setWindowText(sm.title, deck.InlineText(sd.Title))
	setWindowText(sm.notes, strings.ReplaceAll(sd.Meta.Notes, "\n", "\r\n"))
	parts := sd.Parts
	if len(parts) == 0 {
		parts = []string{""}
	}
	if len(parts) > maxParts {
		parts = append(parts[:maxParts-1], strings.Join(parts[maxParts-1:], "\n\n"))
	}
	for k, p := range parts {
		sm.parts[k].SetRTF(sm.part.RTF(p))
	}
	sm.shown = len(parts)
	sm.showProps()
	if sm.on {
		a.layout()
	}
	sm.drawer.ensureVisible(i)
	invalidate(sm.drawer.Hwnd())
}

func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return ""
}

// setColumns changes the number of column boxes. Removing one joins its
// text to the column before.
func (sm *slideMode) setColumns(n int) {
	if n < 1 || n > maxParts || n == sm.shown || sm.loaded < 0 {
		return
	}
	if n < sm.shown {
		last, err := sm.part.Markdown(sm.parts[sm.shown-1].RTF())
		prev, err2 := sm.part.Markdown(sm.parts[n-1].RTF())
		if err == nil && err2 == nil && strings.TrimSpace(last) != "" {
			sm.filling = true
			sm.parts[n-1].SetRTF(sm.part.RTF(strings.TrimSpace(prev + "\n\n" + last)))
			sm.filling = false
		}
	} else {
		sm.filling = true
		sm.parts[n-1].SetRTF(sm.part.RTF(""))
		sm.filling = false
	}
	sm.shown = n
	sm.a.layout()
	sm.dirty = true
	sm.commit()
	sm.showProps()
}

// showProps fills the property grid with the slide, and the defaults
// with what the deck and the theme make of the empty fields.
func (sm *slideMode) showProps() {
	m := sm.meta
	values := map[string]string{
		"layout": m.Layout, "columns": fmt.Sprint(max(1, sm.shown)), "transition": m.Transition,
		"build": m.Build, "numbering": m.Numbering, "header": m.Header, "footer": m.Footer, "background": m.Background,
	}
	defaults := map[string]string{"transition": "none", "build": "no", "numbering": "show",
		"deck.transition": "the theme's", "deck.build": "no", "deck.numbering": "show"}
	if d := sm.a.doc; d != nil {
		for _, k := range []string{"transition", "build", "numbering", "header", "footer", "background"} {
			v := d.Deck.Meta[k]
			values["deck."+k] = v
			if v != "" {
				defaults[k] = v
			}
		}
		if d.Deck.Meta["transition"] == "" {
			defaults["transition"] = "the theme's"
		}
		if i := sm.loaded; i >= 0 && i < len(d.Deck.Slides) && d.Theme != nil {
			defaults["layout"], _ = render.ChooseLayout(&deck.Deck{Meta: d.Deck.Meta, Slides: withoutLayout(d.Deck.Slides, i)}, d.Theme, i)
		}
	}
	sm.props.SetValues(values, defaults)
}

// propChanged takes a change in the property grid.
func (sm *slideMode) propChanged(key, value string) {
	if k, ok := strings.CutPrefix(key, "deck."); ok {
		sm.commit()
		sm.a.setDeckMeta(k, value)
		return
	}
	switch key {
	case "columns":
		var n int
		fmt.Sscan(value, &n)
		sm.setColumns(n)
		return
	case "transition":
		if firstWord(sm.meta.Transition) != value {
			sm.meta.Transition = value // a duration it had stays when the name does
		}
	case "build":
		sm.meta.Build = value
	case "numbering":
		sm.meta.Numbering = value
	case "header":
		sm.meta.Header = value
	case "footer":
		sm.meta.Footer = value
	case "background":
		sm.meta.Background = value
	}
	sm.dirty = true
	sm.commit()
}

// read makes the slide from the boxes.
func (sm *slideMode) read() *deck.SlideDoc {
	old := sm.sd
	sd := &deck.SlideDoc{Meta: old.Meta}
	sd.Title = strings.TrimSpace(windowText(sm.title))
	if sd.Title == deck.InlineText(old.Title) {
		sd.Title = old.Title // unchanged: it keeps the markup it had
	} else {
		sd.Title = deck.EscapeText(sd.Title)
	}
	if sd.Title != "" {
		sd.TitleLevel = old.TitleLevel
		if sd.TitleLevel == 0 {
			sd.TitleLevel = 2
			if sm.loaded == 0 {
				sd.TitleLevel = 1
			}
		}
	}
	for _, b := range sm.parts[:sm.shown] {
		md, err := sm.part.Markdown(b.RTF())
		if err != nil {
			md = ""
		}
		sd.Parts = append(sd.Parts, md)
	}
	m := sm.meta
	m.Layout = old.Meta.Layout
	m.Notes = strings.TrimSpace(strings.ReplaceAll(windowText(sm.notes), "\r\n", "\n"))
	if m.Build == "" && buildsLists(old.Parts) {
		// Lists written with * built; the boxes write - bullets, so the
		// slide builds instead.
		m.Build = "yes"
	}
	sd.Meta = m
	return sd
}

// buildsLists tells whether parts have a list that builds (written with *
// or 1)).
func buildsLists(parts []string) bool {
	for _, p := range parts {
		for _, s := range deck.Parse(p).Slides {
			for _, b := range s.Blocks {
				if l, ok := b.(*deck.List); ok && l.Build {
					return true
				}
			}
		}
	}
	return false
}

// commit writes the slide in the boxes into the deck, when it changed.
func (sm *slideMode) commit() {
	a := sm.a
	a.wnd.Hwnd().KillTimer(timerSlideEdit)
	if !sm.dirty || sm.loaded < 0 || a.doc == nil || sm.loaded >= len(a.doc.Deck.Slides) {
		sm.dirty = false
		return
	}
	sm.dirty = false
	i := sm.loaded
	if sm.slideText(i) != sm.source {
		// The deck changed underneath (undo, a layout): it wins.
		sm.load(i)
		return
	}
	from, to, open := sm.slideRange(i)
	sd := sm.read()
	text := sd.Source(open)
	if i == len(a.doc.Deck.Slides)-1 {
		text = strings.TrimSuffix(text, "\n")
	}
	if strings.TrimSuffix(text, "\n") == strings.TrimSuffix(sm.source, "\n") {
		return
	}
	sm.writing = true
	lines := strings.Split(a.text, "\n")
	if to >= len(lines) {
		a.replaceLines(from, len(lines), text)
	} else {
		a.replaceLines(from, to, text+"\n")
	}
	a.reparse()
	sm.writing = false
	a.goToSlide(i)
	sm.sd, sm.source, sm.meta = sd, sm.slideText(i), sd.Meta
	a.updateTitle()
	invalidate(sm.drawer.Hwnd())
}

// slideShown is called when the app shows another slide (or the same
// one, changed).
func (sm *slideMode) slideShown(i int) {
	if !sm.on || sm.writing {
		return
	}
	if i != sm.loaded || sm.slideText(i) != sm.source && !sm.dirty {
		sm.load(i)
	}
	invalidate(sm.drawer.Hwnd())
}

// goTo shows slide i, after writing the one in the boxes.
func (sm *slideMode) goTo(i int) {
	sm.commit()
	sm.a.goToSlide(i)
}

// ---- formatting, from the toolbar ----

func (sm *slideMode) format(id uint16) {
	b := sm.focusedBox()
	if b == nil {
		return
	}
	switch id {
	case cmdBold:
		b.toggleEffect(cfmBold, cfeBold)
	case cmdItalic:
		b.toggleEffect(cfmItalic, cfeItalic)
	case cmdStrike:
		b.toggleEffect(cfmStrikeout, cfeStrikeout)
	case cmdCode:
		b.toggleCode()
	case cmdHeading:
		b.toggleHeading(3)
	case cmdBullets:
		b.toggleList(pfnBullet)
	case cmdNumbers:
		b.toggleList(pfnArabic)
	case cmdIndent:
		b.indent(360)
	case cmdOutdent:
		b.indent(-360)
	}
	b.hwnd.SetFocus()
	sm.dirty = true
	sm.a.wnd.Hwnd().SetTimer(timerSlideEdit, 300)
}

// edit runs an Edit command on the box with the keyboard; it reports
// false when no box has it.
func (sm *slideMode) edit(id uint16) bool {
	focus, _, _ := procGetFocus.Call()
	h := win.HWND(focus)
	if h == sm.drawer.Hwnd() {
		// The slides themselves: undo takes back a move, not typing.
		switch id {
		case cmdUndo, cmdRedo:
			sm.commit()
			return false
		case cmdSelectAll:
			sm.drawer.selectAll()
			return true
		}
	}
	mine := false
	for _, c := range []win.HWND{sm.title, sm.notes} {
		mine = mine || h == c
	}
	for _, b := range sm.parts[:sm.shown] {
		mine = mine || h == b.hwnd
	}
	if !mine {
		h = sm.lastFocus
		if h == 0 {
			return false
		}
	}
	switch id {
	case cmdUndo:
		sendMsg(h, wmUndoMsg, 0, 0)
	case cmdRedo:
		sendMsg(h, emRedo, 0, 0)
	case cmdCut:
		sendMsg(h, uint32(co.WM_CUT), 0, 0)
	case cmdCopy:
		sendMsg(h, uint32(co.WM_COPY), 0, 0)
	case cmdPaste:
		sendMsg(h, uint32(co.WM_PASTE), 0, 0)
	case cmdSelectAll:
		sendMsg(h, 0x00B1, 0, ^uintptr(0)) // EM_SETSEL 0, -1
	default:
		return false
	}
	return true
}

// ---- the drawer ----

// drawer is the column of small slides on the left.
type drawer struct {
	ctl    *ui.Control
	sm     *slideMode
	scroll int32
	thumbs map[int]thumb
	sel    slideSelection
	drag   slideDrag
}

type thumb struct {
	key string
	d   *dib
}

func newDrawer(parent ui.Parent, sm *slideMode) *drawer {
	d := &drawer{sm: sm, thumbs: map[int]thumb{}}
	d.ctl = ui.NewControl(parent, ui.OptsControl().
		ClassName("Deck4WinDrawer").
		ClassCursor(win.HCURSOR(loadCursor(idcArrow))).
		Style(co.WS_CHILD|co.WS_TABSTOP).
		Size(200, 300))
	on := d.ctl.On()
	on.WmSize(func(_ ui.WmSize) { invalidate(d.Hwnd()) })
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 })
	on.WmPaint(d.paint)
	on.WmLButtonDown(func(m ui.WmMouse) {
		d.Hwnd().SetFocus()
		d.press(m.Pos())
	})
	on.WmMouseMove(func(m ui.WmMouse) { d.dragTo(m.Pos()) })
	on.WmLButtonUp(func(m ui.WmMouse) { d.release(m.Pos()) })
	on.Wm(co.WM_CAPTURECHANGED, func(_ ui.Wm) uintptr {
		d.endDrag()
		return 0
	})
	on.WmTimer(timerDragScroll, d.dragScroll)
	on.WmKeyUp(func(k ui.WmKey) {
		if k.VirtualKeyCode() == co.VK_CONTROL && d.drag.moving {
			d.dragTo(d.drag.pos)
		}
	})
	on.Wm(wmMouseWheel, func(m ui.Wm) uintptr {
		d.scrollBy(-int32(int16(m.WParam>>16)) * d.itemH() / 120)
		if d.drag.moving {
			d.dragTo(d.drag.pos)
		}
		return 0
	})
	on.WmRButtonDown(func(m ui.WmMouse) {
		if d.drag.down {
			d.endDrag()
			return
		}
		d.Hwnd().SetFocus()
		if i := d.hit(m.Pos().Y); i >= 0 && !d.isSelected(i) {
			d.selectOnly(i)
		}
	})
	on.Wm(co.WM_CONTEXTMENU, func(m ui.Wm) uintptr {
		pt := win.POINT{X: int32(int16(m.LParam)), Y: int32(int16(m.LParam >> 16))}
		if pt.X == -1 && pt.Y == -1 { // from the keyboard: at the current slide
			x, _, _ := d.geometry()
			pt = win.POINT{X: x, Y: px(8) + int32(sm.a.slide)*d.itemH() - d.scroll + px(20)}
			d.Hwnd().ClientToScreenPt(&pt)
		}
		d.menu(pt)
		return 0
	})
	on.WmKeyDown(func(k ui.WmKey) {
		if d.drag.down {
			switch k.VirtualKeyCode() {
			case co.VK_ESCAPE:
				d.endDrag()
			case co.VK_CONTROL:
				if d.drag.moving {
					d.dragTo(d.drag.pos)
				}
			}
			return
		}
		ctrl := keyDown(co.VK_CONTROL)
		goTo := d.selectOnly
		if keyDown(co.VK_SHIFT) {
			goTo = d.selectTo
		}
		switch k.VirtualKeyCode() {
		case 'A':
			if ctrl {
				d.selectAll()
			}
		case 'Z':
			if ctrl {
				sm.a.command(cmdUndo)
			}
		case 'Y':
			if ctrl {
				sm.a.command(cmdRedo)
			}
		case co.VK_UP:
			if ctrl {
				sm.a.command(cmdMoveSlideUp)
			} else {
				goTo(sm.a.slide - 1)
			}
		case co.VK_DOWN:
			if ctrl {
				sm.a.command(cmdMoveSlideDown)
			} else {
				goTo(sm.a.slide + 1)
			}
		case co.VK_DELETE:
			sm.a.command(cmdDeleteSlide)
		case co.VK_PRIOR:
			goTo(sm.a.slide - 1)
		case co.VK_NEXT:
			goTo(sm.a.slide + 1)
		case co.VK_HOME:
			goTo(0)
		case co.VK_END:
			goTo(len(sm.a.doc.Deck.Slides) - 1)
		case co.VK_RETURN:
			sm.focus()
		}
	})
	on.Wm(co.WM_GETDLGCODE, func(_ ui.Wm) uintptr {
		if d.drag.down {
			return 0x0004 // DLGC_WANTALLKEYS: Escape stops the drag
		}
		return 0x0001 // DLGC_WANTARROWS
	})
	return d
}

func (d *drawer) Hwnd() win.HWND { return d.ctl.Hwnd() }

// menu is the context menu of the drawer, on the current slide.
func (d *drawer) menu(at win.POINT) {
	a := d.sm.a
	d.sm.commit()
	a.reparse()
	m, _ := win.CreatePopupMenu()
	defer m.DestroyMenu() // destroys the submenu too
	a.slideItems(m)
	items(m, nil, a.layoutMenu(), "L&ayout", nil, cmdPresentHere, "&Present from this slide\tShift+F5")
	a.choose(a.popup(m, at))
	d.Hwnd().SetFocus()
}

// geometry: the left of the thumbnails, their size, and the height of an
// item.
func (d *drawer) geometry() (x, w, h int32) {
	rc, _ := d.Hwnd().GetClientRect()
	x = px(30)
	w = max(px(40), rc.Right-x-px(12))
	ratio := 9.0 / 16
	if a := d.sm.a; a.pv.page != nil && a.pv.page.W > 0 {
		ratio = a.pv.page.H / a.pv.page.W
	}
	return x, w, int32(float64(w) * ratio)
}

func (d *drawer) itemH() int32 {
	_, _, h := d.geometry()
	return h + px(12)
}

func (d *drawer) count() int {
	if d.sm.a.doc == nil {
		return 0
	}
	return len(d.sm.a.doc.Deck.Slides)
}

func (d *drawer) hit(y int32) int {
	i := int((y + d.scroll - px(8)) / d.itemH())
	if y+d.scroll < px(8) || i >= d.count() {
		return -1
	}
	return i
}

func (d *drawer) scrollBy(dy int32) {
	rc, _ := d.Hwnd().GetClientRect()
	total := px(16) + int32(d.count())*d.itemH()
	d.scroll = max(0, min(d.scroll+dy, total-rc.Bottom))
	invalidate(d.Hwnd())
}

func (d *drawer) ensureVisible(i int) {
	rc, _ := d.Hwnd().GetClientRect()
	top := px(8) + int32(i)*d.itemH()
	switch {
	case top < d.scroll:
		d.scroll = top - px(8)
	case top+d.itemH() > d.scroll+rc.Bottom:
		d.scroll = top + d.itemH() - rc.Bottom + px(8)
	}
	d.scroll = max(0, d.scroll)
}

// thumbnail is slide i drawn small, kept while its text, the theme and the
// number of slides stay the same.
func (d *drawer) thumbnail(i int, w, h int32) *dib {
	a := d.sm.a
	key := fmt.Sprintf("%p|%d|%d|%d|%s", a.doc.Theme, len(a.doc.Deck.Slides), w, h, d.sm.slideText(i))
	if t, ok := d.thumbs[i]; ok && t.key == key {
		return t.d
	}
	var page *render.Page = a.r.Slide(a.doc.Deck, a.doc.Theme, i, a.doc.Dir)
	t := thumb{key: key, d: renderDIB(page, int(w), int(h))}
	d.thumbs[i] = t
	return t.d
}

func (d *drawer) paint() {
	hw := d.Hwnd()
	var ps win.PAINTSTRUCT
	hdcW, err := hw.BeginPaint(&ps)
	if err != nil {
		return
	}
	defer hw.EndPaint(&ps)
	rc, _ := hw.GetClientRect()
	buf := newBuffer(uintptr(hdcW), rc.Right, rc.Bottom)
	hdc := buf.hdc
	fillRect(hdc, &rc, colors.workspace)
	line := win.RECT{Left: rc.Right - 1, Right: rc.Right, Bottom: rc.Bottom}
	fillRect(hdc, &line, colors.barLine)
	x, w, h := d.geometry()
	ih := d.itemH()
	old, _, _ := procSelectObject.Call(hdc, uiFont(0, 0))
	for i := range d.count() {
		top := px(8) + int32(i)*ih - d.scroll
		if top+ih < 0 || top > rc.Bottom {
			continue
		}
		cur := d.isSelected(i)
		frame := win.RECT{Left: x - px(3), Top: top - px(3), Right: x + w + px(3), Bottom: top + h + px(3)}
		if cur {
			fillRect(hdc, &frame, colors.accent)
		} else {
			frame = win.RECT{Left: x - 1, Top: top - 1, Right: x + w + 1, Bottom: top + h + 1}
			fillRect(hdc, &frame, colors.barLine)
		}
		d.thumbnail(i, w, h).blit(hdc, x, top)
		num := win.RECT{Left: 0, Top: top, Right: x - px(6), Bottom: top + px(20)}
		c := colors.textDim
		if cur {
			c = colors.text
		}
		drawText(hdc, fmt.Sprint(i+1), num, 0x0002|0x0020, c) // DT_RIGHT | DT_SINGLELINE
	}
	d.paintGap(hdc)
	procSelectObject.Call(hdc, old)
	buf.blit(uintptr(hdcW), 0, 0)
}
