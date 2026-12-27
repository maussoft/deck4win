//go:build windows

package ui

// The preview: the slide the caret is on, as the presentation shows it,
// with its speaker notes below.

import (
	"image"
	"strings"
	"unsafe"

	"github.com/maussoft/deck4win/internal/raster"
	"github.com/maussoft/deck4win/internal/render"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// Preview is the control that shows a slide.
type Preview struct {
	ctl       *ui.Control
	page      *render.Page
	showNotes bool
	message   string // shown when there is no page

	bits     *dib // the rendered slide, at the size it was drawn
	bitsPage *render.Page

	OnWheel    func(delta int) // a notch is 120, up is positive
	OnDblClick func()
}

// dib is a picture in the pixel order of Windows (BGRA, top-down).
type dib struct {
	w, h int
	pix  []byte
}

func toDIB(img *image.RGBA) *dib {
	b := img.Bounds()
	d := &dib{w: b.Dx(), h: b.Dy(), pix: make([]byte, b.Dx()*b.Dy()*4)}
	for y := 0; y < d.h; y++ {
		row := img.Pix[y*img.Stride : y*img.Stride+d.w*4]
		out := d.pix[y*d.w*4 : (y+1)*d.w*4]
		for x := 0; x < d.w; x++ {
			out[x*4], out[x*4+1], out[x*4+2], out[x*4+3] = row[x*4+2], row[x*4+1], row[x*4], 0xFF
		}
	}
	return d
}

// blit draws a DIB at its own size.
func (d *dib) blit(hdc uintptr, x, y int32) {
	if d == nil || d.w == 0 || d.h == 0 {
		return
	}
	bih := bitmapInfoHeader{width: int32(d.w), height: -int32(d.h), planes: 1, bitCount: 32}
	bih.size = uint32(unsafe.Sizeof(bih))
	procStretchDIBits.Call(hdc, uintptr(x), uintptr(y), uintptr(d.w), uintptr(d.h), 0, 0, uintptr(d.w), uintptr(d.h),
		uintptr(unsafe.Pointer(&d.pix[0])), uintptr(unsafe.Pointer(&bih)), 0, srcCopy)
}

// blitPart draws the left w by h pixels of a DIB at x, y.
func (d *dib) blitPart(hdc uintptr, x, y, w, h int32) {
	if d == nil || d.w == 0 || d.h == 0 {
		return
	}
	bih := bitmapInfoHeader{width: int32(d.w), height: -int32(d.h), planes: 1, bitCount: 32}
	bih.size = uint32(unsafe.Sizeof(bih))
	procStretchDIBits.Call(hdc, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, uintptr(w), uintptr(h),
		uintptr(unsafe.Pointer(&d.pix[0])), uintptr(unsafe.Pointer(&bih)), 0, srcCopy)
}

// alphaBlit draws a DIB stretched to w by h at x, y, with an opacity from
// 0 to 1.
func (d *dib) alphaBlit(hdc uintptr, x, y, w, h int32, opacity float64) {
	if d == nil || d.w == 0 || d.h == 0 {
		return
	}
	bmp, pix := newDIB(d.w, d.h)
	if bmp == 0 {
		return
	}
	defer procDeleteObject.Call(bmp)
	copy(pix, d.pix)
	mem, _, _ := procCreateCompatibleDC.Call(hdc)
	old, _, _ := procSelectObject.Call(mem, bmp)
	alpha := uintptr(max(0, min(255, int(opacity*255+0.5))))
	procGdiAlphaBlend.Call(hdc, uintptr(x), uintptr(y), uintptr(w), uintptr(h), mem, 0, 0, uintptr(d.w), uintptr(d.h), alpha<<16)
	procSelectObject.Call(mem, old)
	procDeleteDC.Call(mem)
}

// alphaBlitPart draws the w by h pixels at sx, sy of a DIB at x, y, with
// an opacity from 0 to 1.
func (d *dib) alphaBlitPart(hdc uintptr, x, y, sx, sy, w, h int32, opacity float64) {
	if d == nil || d.w == 0 || d.h == 0 || w <= 0 || h <= 0 {
		return
	}
	bmp, pix := newDIB(d.w, d.h)
	if bmp == 0 {
		return
	}
	defer procDeleteObject.Call(bmp)
	copy(pix, d.pix)
	mem, _, _ := procCreateCompatibleDC.Call(hdc)
	old, _, _ := procSelectObject.Call(mem, bmp)
	alpha := uintptr(max(0, min(255, int(opacity*255+0.5))))
	procGdiAlphaBlend.Call(hdc, uintptr(x), uintptr(y), uintptr(w), uintptr(h), mem, uintptr(sx), uintptr(sy), uintptr(w), uintptr(h), alpha<<16)
	procSelectObject.Call(mem, old)
	procDeleteDC.Call(mem)
}

// renderDIB draws a page at w by h pixels.
func renderDIB(p *render.Page, w, h int) *dib {
	if p == nil || w <= 0 || h <= 0 {
		return nil
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 0xFF
	}
	return drawDIB(img, p)
}

// drawDIB draws a page over the whole of an image.
func drawDIB(img *image.RGBA, p *render.Page) *dib {
	raster.DrawOn(img, p, float64(img.Bounds().Dx())/p.W, 0, 0)
	return toDIB(img)
}

func newPreview(parent ui.Parent) *Preview {
	p := &Preview{showNotes: true}
	p.ctl = ui.NewControl(parent, ui.OptsControl().
		ClassName("Deck4WinPreview").
		ClassStyle(co.CS_DBLCLKS).
		ClassCursor(win.HCURSOR(loadCursor(idcArrow))).
		Style(co.WS_CHILD|co.WS_VISIBLE).
		Size(400, 300))
	on := p.ctl.On()
	on.WmSize(func(_ ui.WmSize) { invalidate(p.Hwnd()) })
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 })
	on.WmPaint(p.paint)
	on.Wm(wmMouseWheel, func(m ui.Wm) uintptr {
		if p.OnWheel != nil {
			p.OnWheel(int(int16(m.WParam >> 16)))
		}
		return 0
	})
	on.WmLButtonDblClk(func(_ ui.WmMouse) {
		if p.OnDblClick != nil {
			p.OnDblClick()
		}
	})
	return p
}

func (p *Preview) Hwnd() win.HWND { return p.ctl.Hwnd() }

// SetPage shows a page.
func (p *Preview) SetPage(pg *render.Page) {
	p.page = pg
	invalidate(p.Hwnd())
}

// slideRect is where the slide goes, and the notes area below it.
func (p *Preview) slideRect(rc win.RECT) (win.RECT, win.RECT) {
	m := px(16)
	area := win.RECT{Left: m, Top: m, Right: rc.Right - m, Bottom: rc.Bottom - m}
	var notes win.RECT
	if p.showNotes && p.page != nil && len(p.page.Notes) > 0 {
		nh := max(px(60), (area.Bottom-area.Top)*28/100)
		notes = win.RECT{Left: area.Left, Top: area.Bottom - nh, Right: area.Right, Bottom: area.Bottom}
		area.Bottom = notes.Top - px(12)
	}
	if p.page == nil || p.page.W <= 0 || p.page.H <= 0 {
		return area, notes
	}
	aw, ah := float64(area.Right-area.Left), float64(area.Bottom-area.Top)
	s := min(aw/p.page.W, ah/p.page.H)
	w, h := int32(p.page.W*s), int32(p.page.H*s)
	x := area.Left + (int32(aw)-w)/2
	y := area.Top
	if notes.Bottom == 0 {
		y += (int32(ah) - h) / 2
	}
	if notes.Bottom != 0 {
		notes.Top = y + h + px(12)
		notes.Left, notes.Right = x, x+w
	}
	return win.RECT{Left: x, Top: y, Right: x + w, Bottom: y + h}, notes
}

func (p *Preview) paint() {
	h := p.Hwnd()
	var ps win.PAINTSTRUCT
	hdcW, err := h.BeginPaint(&ps)
	if err != nil {
		return
	}
	defer h.EndPaint(&ps)
	rc, _ := h.GetClientRect()
	buf := newBuffer(uintptr(hdcW), rc.Right, rc.Bottom)
	hdc := buf.hdc
	fillRect(hdc, &rc, colors.workspace)
	old, _, _ := procSelectObject.Call(hdc, uiFont(0, 0))
	if p.page == nil {
		drawText(hdc, p.message, rc, dtCenter|dtVCenter|dtSingleLine, colors.textDim)
	} else {
		sr, notes := p.slideRect(rc)
		w, hh := int(sr.Right-sr.Left), int(sr.Bottom-sr.Top)
		if p.bits == nil || p.bitsPage != p.page || p.bits.w != w || p.bits.h != hh {
			p.bits = renderDIB(p.page, w, hh)
			p.bitsPage = p.page
		}
		shadow := win.RECT{Left: sr.Left - 1, Top: sr.Top - 1, Right: sr.Right + 1, Bottom: sr.Bottom + 1}
		fillRect(hdc, &shadow, colors.barLine)
		p.bits.blit(hdc, sr.Left, sr.Top)
		if notes.Bottom > notes.Top {
			drawText(hdc, strings.Join(p.page.Notes, "\n\n"), notes, dtWordBreak|dtEndEllipsis, colors.textDim)
		}
	}
	procSelectObject.Call(hdc, old)
	buf.blit(uintptr(hdcW), 0, 0)
}
