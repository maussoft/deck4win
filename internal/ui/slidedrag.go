//go:build windows

package ui

// Selecting and dragging slides in the drawer, in the way of PowerPoint. A
// click selects a slide, Ctrl+click adds or removes one and Shift+click
// selects a range. Dragging moves the selected slides to the line that is
// shown between the slides, or copies them when Ctrl is down as they are
// dropped. The cursor shows the slide with the number of slides that are
// dragged. The drawer scrolls when the mouse is near its top or bottom;
// Escape stops.

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"unsafe"

	"github.com/maussoft/deck4win/internal/deck"
	"github.com/maussoft/deck4win/internal/raster"
	"github.com/maussoft/deck4win/internal/render"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
	"golang.org/x/sys/windows"
)

const (
	timerDragScroll = 6
	idcNo           = 32648
)

var (
	procCreateIconIndirect = user32.NewProc("CreateIconIndirect")
	procDestroyCursor      = user32.NewProc("DestroyCursor")
	procCreateBitmap       = gdi32.NewProc("CreateBitmap")
)

// slideSelection is the selected slides. It holds for the slide and the
// number of slides it was made with: when the app goes to another slide in
// another way, that slide is the selection.
type slideSelection struct {
	slides       []int // sorted
	anchor       int   // where a range starts
	slide, count int
}

// selected returns the selected slides, sorted; the current one is always
// one of them.
func (d *drawer) selected() []int {
	n, cur := d.count(), d.sm.a.slide
	if n == 0 {
		return nil
	}
	if s := &d.sel; len(s.slides) == 0 || s.slide != cur || s.count != n {
		*s = slideSelection{slides: []int{cur}, anchor: cur, slide: cur, count: n}
	}
	return d.sel.slides
}

func (d *drawer) isSelected(i int) bool { return slices.Contains(d.selected(), i) }

// selectSlides selects slides and shows slide cur, which is one of them.
func (d *drawer) selectSlides(sel []int, cur, anchor int) {
	d.sm.commit()
	if cur != d.sm.a.slide {
		d.sm.goTo(cur)
	}
	sel = slices.Clone(sel)
	slices.Sort(sel)
	d.sel = slideSelection{slides: sel, anchor: anchor, slide: d.sm.a.slide, count: d.count()}
	invalidate(d.Hwnd())
}

// selectOnly selects one slide.
func (d *drawer) selectOnly(i int) {
	if n := d.count(); n > 0 {
		i = max(0, min(i, n-1))
		d.selectSlides([]int{i}, i, i)
	}
}

// selectTo selects the slides from the anchor to slide i.
func (d *drawer) selectTo(i int) {
	n := d.count()
	if n == 0 {
		return
	}
	d.selected()
	i = max(0, min(i, n-1))
	anchor := d.sel.anchor
	var sel []int
	for k := min(i, anchor); k <= max(i, anchor); k++ {
		sel = append(sel, k)
	}
	d.selectSlides(sel, i, anchor)
}

// selectAll selects all slides.
func (d *drawer) selectAll() {
	var sel []int
	for i := range d.count() {
		sel = append(sel, i)
	}
	if len(sel) > 0 {
		d.selectSlides(sel, d.sm.a.slide, 0)
	}
}

// toggle adds slide i to the selection or takes it out; the last one stays.
func (d *drawer) toggle(i int) {
	sel := slices.Clone(d.selected())
	k := slices.Index(sel, i)
	if k < 0 {
		d.selectSlides(append(sel, i), i, i)
		return
	}
	if len(sel) == 1 {
		return
	}
	sel = slices.Delete(sel, k, k+1)
	cur := d.sm.a.slide
	if cur == i {
		cur = sel[min(k, len(sel)-1)]
	}
	d.selectSlides(sel, cur, cur)
}

// ---- dragging ----

// slideDrag is a press of the mouse button on a slide, which becomes a
// drag when the mouse moves.
type slideDrag struct {
	down   bool
	slide  int       // the slide the button went down on
	at     win.POINT // where that was
	click  func()    // what the button does when it goes up without a drag
	moving bool
	pos    win.POINT // where the mouse is
	gap    int       // where the slides go: before slide gap, -1 for nowhere
	text   string    // the deck when the drag started

	move, copy uintptr // the cursors
}

// press is the mouse button going down.
func (d *drawer) press(at win.POINT) {
	d.endDrag()
	i := d.hit(at.Y)
	if i < 0 {
		return
	}
	var click func()
	switch {
	case keyDown(co.VK_SHIFT):
		d.selectTo(i)
	case keyDown(co.VK_CONTROL):
		if d.isSelected(i) {
			click = func() { d.toggle(i) } // a drag with Ctrl copies it
		} else {
			d.toggle(i)
		}
	case d.isSelected(i) && len(d.selected()) > 1:
		click = func() { d.selectOnly(i) } // a drag takes all of them
	default:
		d.selectOnly(i)
	}
	d.drag = slideDrag{down: true, slide: i, at: at, click: click, gap: -1}
	procSetCapture.Call(uintptr(d.Hwnd()))
}

// dragTo is the mouse moving with the button down, or the slides or the
// Ctrl key changing under it.
func (d *drawer) dragTo(pos win.POINT) {
	g := &d.drag
	if !g.down {
		return
	}
	g.pos = pos
	if !g.moving {
		dx, _, _ := procGetSystemMetrics.Call(68) // SM_CXDRAG
		dy, _, _ := procGetSystemMetrics.Call(69) // SM_CYDRAG
		if abs32(pos.X-g.at.X) < max(int32(dx), px(4)) && abs32(pos.Y-g.at.Y) < max(int32(dy), px(4)) {
			return
		}
		if !d.isSelected(g.slide) {
			d.endDrag()
			return
		}
		g.moving = true
		g.text = d.sm.a.text
		n := len(d.selected())
		g.move, g.copy = d.dragCursor(strconv.Itoa(n)), d.dragCursor("+"+strconv.Itoa(n))
		d.Hwnd().SetTimer(timerDragScroll, 30)
	}
	rc, _ := d.Hwnd().GetClientRect()
	gap := -1
	if pos.X >= 0 && pos.X < rc.Right {
		_, _, h := d.geometry()
		gap = 0
		if y := pos.Y + d.scroll - px(8) - h/2; y >= 0 {
			gap = min(int(y/d.itemH())+1, d.count())
		}
	}
	if gap != g.gap {
		g.gap = gap
		invalidate(d.Hwnd())
	}
	cursor := g.move
	switch {
	case gap < 0:
		cursor = loadCursor(idcNo)
	case keyDown(co.VK_CONTROL):
		cursor = g.copy
	}
	if cursor == 0 {
		cursor = loadCursor(idcArrow)
	}
	procSetCursor.Call(cursor)
}

// dragScroll scrolls the drawer while the mouse is near its top or bottom,
// faster when it is further.
func (d *drawer) dragScroll() {
	g := &d.drag
	if !g.moving {
		return
	}
	rc, _ := d.Hwnd().GetClientRect()
	zone := px(24)
	by := int32(0)
	if g.pos.Y < zone {
		by = g.pos.Y - zone
	} else if g.pos.Y > rc.Bottom-zone {
		by = g.pos.Y - (rc.Bottom - zone)
	}
	if by == 0 || g.gap < 0 {
		return
	}
	old := d.scroll
	d.scrollBy(max(-px(24), min(by/2, px(24))))
	if d.scroll != old {
		d.dragTo(g.pos)
	}
}

// release is the mouse button going up.
func (d *drawer) release(at win.POINT) {
	if !d.drag.down {
		return
	}
	d.dragTo(at)
	g := d.drag
	d.endDrag()
	if !g.moving {
		if g.click != nil {
			g.click()
		}
		return
	}
	a := d.sm.a
	if g.gap < 0 || a.ed.Text() != g.text {
		return
	}
	copying := keyDown(co.VK_CONTROL)
	a.slideOp(func(doc *deck.Document, sel []int) []int {
		if copying {
			return doc.CopySlides(sel, g.gap)
		}
		return doc.MoveSlides(sel, g.gap)
	})
}

// endDrag stops a drag without doing anything.
func (d *drawer) endDrag() {
	g := d.drag
	d.drag = slideDrag{gap: -1}
	if !g.down {
		return
	}
	procReleaseCapture.Call()
	if g.moving {
		d.Hwnd().KillTimer(timerDragScroll)
		procSetCursor.Call(loadCursor(idcArrow))
		for _, c := range []uintptr{g.move, g.copy} {
			if c != 0 {
				procDestroyCursor.Call(c)
			}
		}
		invalidate(d.Hwnd())
	}
}

// paintGap draws the line where the dragged slides go.
func (d *drawer) paintGap(hdc uintptr) {
	if !d.drag.moving || d.drag.gap < 0 {
		return
	}
	x, w, _ := d.geometry()
	y := px(8) + int32(d.drag.gap)*d.itemH() - d.scroll - px(6)
	bar := win.RECT{Left: x - px(6), Top: y - px(1), Right: x + w + px(6), Bottom: y + px(1)}
	fillRect(hdc, &bar, colors.accent)
}

// arrowPicture is the arrow of the drag cursor.
var arrowPicture = &render.Image{Ref: "arrow.svg", Format: "svg", W: 24, H: 24, Data: []byte(
	`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24">` +
		`<path d="M1 1 L1 17.5 L5 13.8 L7.6 19.8 L10.4 18.6 L7.8 12.7 L13 12.7 Z" fill="#ffffff" stroke="#000000" stroke-width="1"/></svg>`)}

// dragCursor makes a cursor of the arrow, the slide that is dragged, with
// others behind it when there are more, and a label with their number. It
// returns 0 when that fails.
func (d *drawer) dragCursor(label string) uintptr {
	a := d.sm.a
	slide := a.r.Slide(a.doc.Deck, a.doc.Theme, d.drag.slide, a.doc.Dir)
	if slide.W <= 0 || slide.H <= 0 {
		return 0
	}
	s := float64(px(100)) / 100
	const left, top, wide = 12, 14, 80
	high := math.Min(wide*slide.H/slide.W, 2*wide)
	white := color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}
	grey := color.NRGBA{0x80, 0x80, 0x80, 0xFF}
	accent := color.NRGBA{uint8(colors.accent), uint8(colors.accent >> 8), uint8(colors.accent >> 16), 0xFF}
	sheets := min(len(d.selected()), 3)

	under := &render.Page{W: left + wide + 24, H: top + high + 24}
	for k := sheets - 1; k >= 0; k-- {
		o := float64(4 * k)
		under.Items = append(under.Items,
			&render.Rect{X: left + o, Y: top + o, W: wide, H: high, Fill: grey},
			&render.Rect{X: left + o + 1, Y: top + o + 1, W: wide - 2, H: high - 2, Fill: white})
	}
	over := &render.Page{W: under.W, H: under.H}
	over.Items = append(over.Items, &render.Picture{W: 24, H: 24, Image: arrowPicture})
	face := a.r.Fonts.Find([]string{"Segoe UI", "Arial", "sans-serif"}, true, false)
	if face.Font != nil {
		const size = 13
		tw := 0.0
		for _, r := range label {
			tw += face.Font.Advance(r) * size
		}
		w := math.Max(20, tw+12)
		x, y := left+wide-w+8, top+high-12
		over.Items = append(over.Items,
			&render.Rect{X: x - 1, Y: y - 1, W: w + 2, H: 22, Radius: 11, Fill: white},
			&render.Rect{X: x, Y: y, W: w, H: 20, Radius: 10, Fill: accent},
			&render.Text{X: x + (w-tw)/2, Y: y + 14.7, Face: face, Size: size, Color: white, Text: label})
	}

	img := image.NewRGBA(image.Rect(0, 0, int(under.W*s), int(under.H*s)))
	raster.DrawOn(img, under, s, 0, 0)
	raster.DrawOn(img, slide, (wide-2)*s/slide.W, int(math.Round((left+1)*s)), int(math.Round((top+1)*s)))
	raster.DrawOn(img, over, s, 0, 0)
	return newCursor(img, int(s), int(s))
}

// newCursor makes a cursor of a picture; x, y is the point that points.
func newCursor(img *image.RGBA, x, y int) uintptr {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	bmp, pix := newDIB(w, h)
	if bmp == 0 {
		return 0
	}
	defer procDeleteObject.Call(bmp)
	// RGBA to BGRA. The colours of a cursor are premultiplied as well.
	for i := 0; i < w*h*4; i += 4 {
		pix[i], pix[i+1], pix[i+2], pix[i+3] = img.Pix[i+2], img.Pix[i+1], img.Pix[i], img.Pix[i+3]
	}
	empty := make([]byte, (w+15)/16*2*h)
	mask, _, _ := procCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, uintptr(unsafe.Pointer(&empty[0])))
	if mask == 0 {
		return 0
	}
	defer procDeleteObject.Call(mask)
	info := struct {
		icon, x, y  uint32
		mask, color windows.Handle
	}{x: uint32(x), y: uint32(y), mask: windows.Handle(mask), color: windows.Handle(bmp)}
	c, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&info)))
	return c
}

func abs32(v int32) int32 { return max(v, -v) }
