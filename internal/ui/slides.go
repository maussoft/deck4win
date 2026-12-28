//go:build windows

package ui

// The slide editor, the way the app edits a deck, in the way of
// PowerPoint: a drawer on the left shows the slides small, with a menu to
// add, duplicate, move and delete them; the current slide is shown large,
// and below it each part of it has a box of its own: the title, a rich
// text box or a picture per column, and a plain one for the speaker notes. On the right
// the slide's meta fields are a property grid, empty for the default.
//
// The Markdown stays the document: the (hidden) editor holds it, and every
// change in a box rewrites the slide in it, as package deck writes a
// deck.SlideDoc. So saving, undo of the whole deck and the other mode all
// keep working.

import (
	"fmt"
	"slices"
	"strings"
	"syscall"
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
	maxBoxes = 7    // next to each other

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

// imageProps are the rows for the picture that is selected in the text.
func (sm *slideMode) imageProps() []prop {
	return []prop{
		{name: "Image"},
		{key: "image.height", name: "Height", help: "The height of the picture in lines of the text it is in, such as 5 lines or 2.5. The width follows."},
		{key: "image.align", name: "Align", help: "Where the picture is in its line: at the top, in the middle or at the bottom of the text.",
			choices: func() []string { return []string{"top", "middle"} }},
	}
}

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
		{key: "style", name: "Style", help: "A variant of the layout, such as the width of the picture. The theme has them for some layouts.",
			choices: sm.styleChoices},
		{key: "columns", name: "Columns", help: "The number of columns, of text and pictures. The layout decides it.", fixed: true},
		{key: "transition", name: "Transition", help: "How the slide comes in when presenting. Default: the deck's.",
			choices: list(deck.Transitions...)},
		{key: "build", name: "Build", help: "How the points of the lists come in when presenting: no (all at once), appear, fade or slide, one by one. Default: the deck's.",
			choices: list(deck.Builds...)},
		{key: "numbering", name: "Numbering", help: "show: a slide number; hide: no number, but counted; skip: not counted either. Default: the deck's.",
			choices: list("show", "hide", "skip")},
		{key: "header", name: "Header", help: "The text of the theme's header on this slide. Default: the deck's."},
		{key: "footer", name: "Footer", help: "The text of the theme's footer on this slide. Default: the deck's."},
		{key: "background", name: "Background", help: "A picture covering the slide, behind the content. Default: the deck's.",
			pick: func(at win.POINT) { sm.pickBackground("background", at) }},
		{name: "Deck"},
		{key: "deck.transition", name: "Transition", help: "How every slide comes in when presenting, unless the slide has its own. Default: the theme's.",
			choices: list(deck.Transitions...)},
		{key: "deck.build", name: "Build", help: "How the points of the lists come in on every slide, unless the slide has its own: no (all at once), appear, fade or slide, one by one.",
			choices: list(deck.Builds...)},
		{key: "deck.numbering", name: "Numbering", help: "Whether the slides have a number: show, or hide.",
			choices: list("show", "hide")},
		{key: "deck.header", name: "Header", help: "The text of the theme's header on every slide."},
		{key: "deck.footer", name: "Footer", help: "The text of the theme's footer on every slide."},
		{key: "deck.background", name: "Background", help: "A picture covering every slide, behind the content.",
			pick: func(at win.POINT) { sm.pickBackground("deck.background", at) }},
	}
}

type slideMode struct {
	a  *App
	on bool

	drawer     *drawer
	props      *propGrid
	title      win.HWND
	notes      win.HWND
	parts      []*richBox     // the boxes next to each other, as text
	pictures   []*pictureBox  // and as pictures: one of the two shows
	boxes      []deck.Box     // what is in them, as loaded or written
	touched    [maxBoxes]bool // changed since then
	typed      [maxBoxes]bool // changed since the box was filled
	raised     [maxBoxes]bool // the text may be raised next to a picture
	hadPicture [maxBoxes]bool // there were pictures in the text since then
	partDir    string         // the folder the pictures in part are of
	room       deck.Slots     // what the layout has room for
	fixed      bool           // the slide names its layout
	lastFocus  win.HWND
	selected   *selectedPicture // in the text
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
	for i := range maxBoxes {
		sm.pictures = append(sm.pictures, newPictureBox(a.wnd, sm, i))
	}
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
	slidesApp = sm
	for i := range maxBoxes {
		b := newRichBox(parent, idPart0+i)
		procSetWindowSubclass.Call(uintptr(b.hwnd), partSubclass, uintptr(i), 0)
		procDragAcceptFiles.Call(uintptr(b.hwnd), 1)
		sm.parts = append(sm.parts, b)
		procDragAcceptFiles.Call(uintptr(sm.pictures[i].Hwnd()), 1)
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
	for i := range maxBoxes {
		on.WmCommand(uint16(idPart0+i), co.CMD(enChange), func() {
			if !sm.filling {
				sm.touched[i], sm.typed[i] = true, true
				sm.notePictures(i)
			}
			changed()
		})
		on.WmCommand(uint16(idPart0+i), co.CMD(0x0100), func() { sm.focusIn(sm.parts[i].hwnd) }) // EN_SETFOCUS
		on.WmNotify(uint16(idPart0+i), co.NM(enSelChange), func(_ unsafe.Pointer) uintptr {
			sm.selectionChanged()
			return 0
		})
	}
	on.WmCommand(idTitle, co.CMD(0x0100), func() { sm.focusIn(sm.title) })
	on.WmCommand(idNotes, co.CMD(0x0100), func() { sm.focusIn(sm.notes) })
	on.WmTimer(timerSlideEdit, func() { sm.commit() })
}

// focusIn is called when a box gets the keyboard.
func (sm *slideMode) focusIn(h win.HWND) {
	sm.lastFocus = h
	sm.selectionChanged()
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
	for _, b := range sm.pictures {
		out = append(out, b.Hwnd())
	}
	return out
}

// box is the window of box i that shows: its text or its picture.
func (sm *slideMode) box(i int) win.HWND {
	if sm.boxes[i].Picture {
		return sm.pictures[i].Hwnd()
	}
	return sm.parts[i].hwnd
}

// focused is the box with the keyboard, or that had it last: -1 for none.
func (sm *slideMode) focused() int {
	for i := range sm.boxes {
		if sm.box(i) == sm.lastFocus {
			return i
		}
	}
	return -1
}

// partProc gives the text boxes pictures that are pasted or dropped.
var (
	slidesApp    *slideMode
	partSubclass = syscall.NewCallback(partProc)
)

func partProc(hwnd, msg, wParam, lParam, id, ref uintptr) uintptr {
	sm := slidesApp
	paste := false
	switch co.WM(msg) {
	case co.WM_PASTE:
		paste = true
	case co.WM_KEYDOWN:
		paste = wParam == 'V' && keyDown(co.VK_CONTROL) || co.VK(wParam) == co.VK_INSERT && keyDown(co.VK_SHIFT)
	case co.WM_CHAR:
		if wParam == 0x16 && clipboardHasPicture() {
			return 0 // Ctrl+V, which was handled when the key went down
		}
	case co.WM_DROPFILES:
		files, _ := win.HDROP(wParam).DragQueryFile()
		if pics := pictureFiles(files); len(pics) > 0 {
			win.HDROP(wParam).DragFinish()
			sm.dropPictures(int(id), pics)
			return 0
		}
		sendMsg(sm.a.wnd.Hwnd(), uint32(msg), wParam, lParam) // a deck
		return 0
	}
	if co.WM(msg) == co.WM_KEYDOWN && wParam == 'Z' && keyDown(co.VK_CONTROL) && sm.undoesDeck(int(id)) {
		sm.a.command(cmdUndo) // see edit
		return 0
	}
	if paste && clipboardHasPicture() {
		sm.pastePicture(int(id))
		return 0
	}
	switch co.WM(msg) {
	case co.WM_LBUTTONDOWN, co.WM_LBUTTONDBLCLK:
		// A click only selects a picture: it cannot be dragged or resized,
		// its size is a number of lines.
		at := sm.parts[id].pictureAt(int32(int16(lParam)), int32(int16(lParam>>16)))
		if at >= 0 && !keyDown(co.VK_SHIFT) {
			win.HWND(hwnd).SetFocus()
			sm.parts[id].setSelection(charRange{at, at + 1})
			sm.selectionChanged()
			return 0
		}
	case co.WM_SETCURSOR:
		if pt, err := win.GetCursorPos(); err == nil && uint16(lParam) == 1 { // HTCLIENT
			win.HWND(hwnd).ScreenToClientPt(&pt)
			if sm.parts[id].pictureAt(pt.X, pt.Y) >= 0 {
				procSetCursor.Call(loadCursor(idcArrow))
				return 1
			}
		}
	}
	r, _, _ := procDefSubclassProc.Call(hwnd, msg, wParam, lParam)
	if co.WM(msg) == co.WM_PAINT && inWine && sm.part != nil {
		sm.parts[id].drawPictures(sm.part.Small)
	}
	if inWine && sm.raised[id] && !sm.filling && uintptr(hwnd) == must(procGetFocus.Call()) {
		sm.parts[id].raiseCaret()
	}
	return r
}

func (sm *slideMode) notePictures(i int) {
	if inWine && !sm.hadPicture[i] {
		sm.hadPicture[i] = len(sm.parts[i].pictures()) > 0
	}
}

// undoesDeck tells whether undo in text box i is of the deck, and not of the
// typing in the box: when nothing was typed. In Wine also when there were
// pictures, as its text box crashes when it puts back one that was deleted.
func (sm *slideMode) undoesDeck(i int) bool {
	return !sm.typed[i] || inWine && sm.hadPicture[i]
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
	if i := sm.focused(); i >= 0 && !sm.boxes[i].Picture {
		return sm.parts[i]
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
	n := int32(max(1, len(sm.boxes)))
	cw := (w - (n-1)*m) / n
	for i := range maxBoxes {
		text, picture := sm.parts[i].hwnd, sm.pictures[i].Hwnd()
		if i < len(sm.boxes) {
			place(sm.box(i), x0+int32(i)*(cw+m), y, cw, partsH)
		}
		show(text, i < len(sm.boxes) && !sm.boxes[i].Picture)
		show(picture, i < len(sm.boxes) && sm.boxes[i].Picture)
	}
	y += partsH + m + labelH
	place(sm.notes, x0, y, w, notesH)
	sm.notesLabel = win.RECT{Left: x0, Top: y - labelH, Right: x0 + w, Bottom: y}
	sm.alignText() // the lines are others in another width
}

// alignText shows the place in the line of the pictures in the text.
func (sm *slideMode) alignText() {
	if sm.part == nil {
		return
	}
	was := sm.filling
	sm.filling = true
	defer func() { sm.filling = was }()
	for i, b := range sm.boxes {
		if !b.Picture {
			sm.parts[i].alignText(sm.part.Align, sm.raised[i])
			sm.raised[i] = false
			for _, p := range sm.parts[i].pictures() {
				sm.raised[i] = sm.raised[i] || sm.part.Align(p.w, p.h) != ""
			}
		}
	}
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
	sm.selected = nil
	sm.loaded, sm.sd, sm.source, sm.dirty = i, docs.Slides[i], sm.slideText(i), false
	if sm.part == nil || sm.partDir != a.dir() {
		// It is kept, to know a picture that is copied to another slide.
		sm.part, sm.partDir = &doc.Part{}, a.dir()
	}
	sm.part.Dir, sm.part.Embed = a.dir(), a.path == ""
	sd := sm.sd
	sm.meta = sd.Meta
	// The title box is plain text: it shows the title as it reads.
	setWindowText(sm.title, deck.InlineText(sd.Title))
	setWindowText(sm.notes, strings.ReplaceAll(sd.Meta.Notes, "\n", "\r\n"))
	sm.room, sm.fixed = sm.roomOf(i)
	boxes := deck.Boxes(sd.Parts, sm.room, sm.fixed)
	if len(boxes) > maxBoxes {
		// More than fits: the last box has the rest, as text.
		last := deck.Box{Text: strings.Join(deck.JoinBoxes(boxes[maxBoxes-1:]), "\n\n"), Break: boxes[maxBoxes-1].Break}
		boxes = append(boxes[:maxBoxes-1], last)
	}
	sm.boxes, sm.touched, sm.typed = boxes, [maxBoxes]bool{}, [maxBoxes]bool{}
	for k, b := range boxes {
		if b.Picture {
			sm.pictures[k].set(b)
		} else {
			sm.parts[k].SetRTF(sm.part.RTF(b.Text))
			sm.hadPicture[k], sm.raised[k] = false, false
			sm.notePictures(k)
		}
	}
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

// roomOf tells what the layout of slide i has room for, and whether the
// slide names it.
func (sm *slideMode) roomOf(i int) (deck.Slots, bool) {
	d := sm.a.doc
	name, _ := render.ChooseLayout(d.Deck, d.Theme, i)
	return render.LayoutSlots(d.Theme, name, d.Deck.Slides[i].Styles...), d.Deck.Slides[i].Layout == name
}

// current is what is in the boxes now.
func (sm *slideMode) current() []deck.Box {
	sm.part.Dir, sm.part.Embed = sm.a.dir(), sm.a.path == "" // it may be saved by now
	out := append([]deck.Box(nil), sm.boxes...)
	for i := range out {
		if sm.touched[i] && !out[i].Picture {
			// With an error a picture is left out, the text is all there.
			out[i].Text, _ = sm.part.Markdown(sm.parts[i].RTF())
			sm.raised[i] = sm.raised[i] || sm.part.Raised
		}
	}
	return out
}

// setBoxes changes the boxes of the slide, and puts the keyboard in one.
func (sm *slideMode) setBoxes(boxes []deck.Box, focus int) {
	i := sm.loaded
	if i < 0 || sm.a.doc == nil || i >= len(sm.a.doc.Deck.Slides) || sm.slideText(i) != sm.source {
		return
	}
	sm.write(sm.read(boxes))
	sm.load(i)
	if n := len(sm.boxes); n > 0 && focus >= 0 {
		sm.lastFocus = sm.box(min(focus, n-1))
	}
	sm.focus()
}

// redrawPictures reads the pictures in the boxes again.
func (sm *slideMode) redrawPictures() {
	for _, b := range sm.pictures[:len(sm.boxes)] {
		b.redraw()
	}
}

// styleChoices are the styles that the theme has for the layout of the slide,
// and what the slide has.
func (sm *slideMode) styleChoices() []string {
	d, i := sm.a.doc, sm.loaded
	if d == nil || i < 0 || i >= len(d.Deck.Slides) {
		return nil
	}
	name, _ := render.ChooseLayout(d.Deck, d.Theme, i)
	out := d.Theme.Styles(name)
	if v := sm.meta.Style; v != "" && !slices.Contains(out, v) {
		out = append(out, v)
	}
	return out
}

// showProps fills the property grid with the slide, and the defaults
// with what the deck and the theme make of the empty fields.
func (sm *slideMode) showProps() {
	m := sm.meta
	values := map[string]string{
		"layout": m.Layout, "style": m.Style, "transition": m.Transition,
		"build": m.Build, "numbering": m.Numbering, "header": m.Header, "footer": m.Footer, "background": m.Background,
	}
	rows := sm.slideProps()
	if p := sm.selected; p != nil {
		rows = append(sm.imageProps(), rows...)
		if !p.DefaultHeight() {
			values["image.height"] = p.Height()
		}
		values["image.align"] = p.Align
	}
	defaults := map[string]string{"image.height": new(deck.Image).Height(), "image.align": "bottom", "columns": fmt.Sprint(len(sm.boxes)), "style": "none", "transition": "none", "build": "no", "numbering": "show",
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
	sm.props.SetRows(rows)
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
	case "image.height", "image.align":
		sm.imageChanged(key, value)
		return
	case "style":
		sm.meta.Style = value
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

// read makes the slide from the title, the notes and boxes.
func (sm *slideMode) read(boxes []deck.Box) *deck.SlideDoc {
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
	sd.Parts = deck.JoinBoxes(boxes)
	m := sm.meta
	m.Layout = old.Meta.Layout
	m.Notes = strings.TrimSpace(strings.ReplaceAll(windowText(sm.notes), "\r\n", "\n"))
	if m.Build == "" && buildingLists(sd.Parts) < buildingLists(old.Parts) {
		// Lists written with * built; the boxes write - bullets, so the
		// slide builds instead.
		m.Build = "yes"
	}
	sd.Meta = m
	if m.Layout == "" && deck.TextHasPictures(boxes) {
		sd.Meta.Layout = sm.layoutToKeep(sd)
	}
	return sd
}

// layoutToKeep is the layout to name on a slide with pictures in its text,
// when the automatic one would move them to a place of their own. It is ""
// when there is no need.
func (sm *slideMode) layoutToKeep(sd *deck.SlideDoc) string {
	d, i := sm.a.doc, sm.loaded
	if render.LayoutSlots(d.Theme, sm.autoLayout(sd), deck.StyleNames(sd.Meta.Style)...) == sm.room {
		return ""
	}
	if len(sm.sd.Parts) == 0 || len(deck.Columns(sm.boxes)) == 0 {
		return d.Theme.LayoutFor() // it was a slide without content
	}
	name, _ := render.ChooseLayout(d.Deck, d.Theme, i)
	return name
}

// autoLayout is the layout the slide would get by its content.
func (sm *slideMode) autoLayout(sd *deck.SlideDoc) string {
	d, i := sm.a.doc, sm.loaded
	slides := slices.Clone(d.Deck.Slides)
	slides[i] = deck.Parse("---\n---\n" + sd.Markdown()).Slides[0]
	name, _ := render.ChooseLayout(&deck.Deck{Meta: d.Deck.Meta, Slides: slides}, d.Theme, i)
	return name
}

// buildingLists counts the lists in parts that build (written with * or
// 1)).
func buildingLists(parts []string) int {
	n := 0
	for _, p := range parts {
		for _, s := range deck.Parse(p).Slides {
			for _, b := range s.Blocks {
				if l, ok := b.(*deck.List); ok && l.Build {
					n++
				}
			}
		}
	}
	return n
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
	boxes := sm.current()
	sm.alignText()
	if !sm.write(sm.read(boxes)) {
		return
	}
	sm.boxes, sm.touched = boxes, [maxBoxes]bool{}
	room, fixed := sm.roomOf(i)
	if room != sm.room || fixed != sm.fixed || pictureOf(deck.Boxes(sm.sd.Parts, room, fixed)) != pictureOf(boxes) {
		sm.reload() // the first picture in the text can be the one of the layout now
	}
}

// pictureOf is what is in the picture box.
func pictureOf(boxes []deck.Box) string {
	for _, b := range boxes {
		if b.Picture {
			return b.Text
		}
	}
	return ""
}

// reload fills the boxes again, for another layout, and keeps the caret.
func (sm *slideMode) reload() {
	at := sm.focused()
	var caret charRange
	if at >= 0 {
		caret = sm.parts[at].selection()
	}
	had, _, _ := procGetFocus.Call()
	inBox := at >= 0 && sm.box(at) == win.HWND(had)
	sm.load(sm.loaded)
	if at < 0 || at >= len(sm.boxes) {
		return
	}
	sm.lastFocus = sm.box(at)
	sm.parts[at].setSelection(caret)
	if inBox {
		sm.focus()
	}
	sm.selectionChanged()
}

// write puts the slide in the deck; it reports false when that changes
// nothing.
func (sm *slideMode) write(sd *deck.SlideDoc) bool {
	a, i := sm.a, sm.loaded
	from, to, open := sm.slideRange(i)
	text := sd.Source(open)
	if i == len(a.doc.Deck.Slides)-1 {
		text = strings.TrimSuffix(text, "\n")
	}
	if strings.TrimSuffix(text, "\n") == strings.TrimSuffix(sm.source, "\n") {
		return false
	}
	sm.writing = true
	lines := strings.Split(a.text, "\n")
	if to >= len(lines) {
		a.replaceLines(from, len(lines), text)
	} else {
		a.replaceLines(from, to, text+"\n")
	}
	a.reparse()
	a.goToSlide(i)
	sm.writing = false
	sm.sd, sm.source, sm.meta = sd, sm.slideText(i), sd.Meta
	a.updateTitle()
	invalidate(sm.drawer.Hwnd())
	return true
}

// slideShown is called when the app shows another slide (or the same
// one, changed).
func (sm *slideMode) slideShown(i int) {
	if !sm.on || sm.writing {
		return
	}
	if i != sm.loaded || sm.slideText(i) != sm.source && !sm.dirty {
		sm.load(i)
	} else if room, fixed := sm.roomOf(i); !sm.dirty && (room != sm.room || fixed != sm.fixed) {
		sm.reload() // the theme has another layout for it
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
	sm.touched[sm.focused()] = true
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
	for i := range sm.boxes {
		mine = mine || h == sm.box(i)
	}
	if !mine {
		h = sm.lastFocus
		if h == 0 {
			return false
		}
	}
	for i, b := range sm.boxes {
		if b.Picture && h == sm.box(i) {
			switch id {
			case cmdUndo, cmdRedo:
				sm.commit()
				return false // of the deck: a picture has no typing
			case cmdPaste:
				if clipboardHasPicture() {
					sm.pastePicture(i)
				}
			}
			return true
		}
		if !b.Picture && h == sm.box(i) && id == cmdUndo && sm.undoesDeck(i) {
			// Nothing was typed: undo takes back what filled the box, such
			// as adding a picture.
			sm.commit()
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
