//go:build windows

package ui

// A box of the slide editor with a picture instead of text. Empty, it asks
// for one.

import (
	"github.com/maussoft/deck4win/internal/deck"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

type pictureBox struct {
	ctl     *ui.Control
	sm      *slideMode
	index   int // of the box in the slide
	pics    []*deck.Image
	bits    *dib
	warning string
}

func newPictureBox(parent ui.Parent, sm *slideMode, index int) *pictureBox {
	b := &pictureBox{sm: sm, index: index}
	b.ctl = ui.NewControl(parent, ui.OptsControl().
		ClassName("Deck4WinPicture").
		ClassStyle(co.CS_DBLCLKS).
		ClassCursor(win.HCURSOR(loadCursor(idcArrow))).
		Style(co.WS_CHILD|co.WS_TABSTOP).
		Size(100, 100))
	on := b.ctl.On()
	on.WmSize(func(_ ui.WmSize) { b.redraw() })
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 })
	on.WmPaint(b.paint)
	on.WmSetFocus(func(_ ui.WmSetFocus) {
		sm.lastFocus = b.Hwnd()
		invalidate(b.Hwnd())
	})
	on.WmKillFocus(func(_ ui.WmKillFocus) { invalidate(b.Hwnd()) })
	on.WmLButtonDown(func(_ ui.WmMouse) { b.Hwnd().SetFocus() })
	on.WmLButtonUp(func(_ ui.WmMouse) {
		if focus, _, _ := procGetFocus.Call(); len(b.pics) == 0 && win.HWND(focus) == b.Hwnd() {
			sm.a.command(cmdInsertPicture)
		}
	})
	on.WmLButtonDblClk(func(_ ui.WmMouse) {
		if len(b.pics) > 0 {
			sm.a.command(cmdInsertPicture)
		}
	})
	on.WmRButtonDown(func(_ ui.WmMouse) { b.Hwnd().SetFocus() })
	on.Wm(co.WM_CONTEXTMENU, func(m ui.Wm) uintptr {
		pt := win.POINT{X: int32(int16(m.LParam)), Y: int32(int16(m.LParam >> 16))}
		if pt.X == -1 && pt.Y == -1 { // from the keyboard
			pt = win.POINT{X: px(20), Y: px(20)}
			b.Hwnd().ClientToScreenPt(&pt)
		}
		b.menu(pt)
		return 0
	})
	on.WmDropFiles(func(p ui.WmDropFiles) {
		files, _ := p.HDrop().DragQueryFile()
		if pics := pictureFiles(files); len(pics) > 0 {
			p.HDrop().DragFinish()
			sm.dropPictures(b.index, pics)
			return
		}
		sendMsg(sm.a.wnd.Hwnd(), uint32(p.Raw.Msg), uintptr(p.Raw.WParam), uintptr(p.Raw.LParam)) // a deck
	})
	on.WmKeyDown(func(k ui.WmKey) {
		ctrl := keyDown(co.VK_CONTROL)
		switch key := k.VirtualKeyCode(); {
		case key == co.VK_DELETE || key == co.VK_BACK:
			sm.a.command(cmdRemovePicture)
		case key == co.VK_SPACE:
			sm.a.command(cmdInsertPicture)
		case key == 'V' && ctrl:
			sm.a.command(cmdPaste)
		case key == 'Z' && ctrl:
			sm.a.command(cmdUndo)
		case key == 'Y' && ctrl:
			sm.a.command(cmdRedo)
		}
	})
	on.Wm(co.WM_GETDLGCODE, func(_ ui.Wm) uintptr { return 0x0001 }) // DLGC_WANTARROWS
	return b
}

func (b *pictureBox) Hwnd() win.HWND { return b.ctl.Hwnd() }

// set shows the pictures of a box.
func (b *pictureBox) set(box deck.Box) {
	b.pics = box.Pictures()
	b.redraw()
}

// redraw reads the pictures again, which may have changed.
func (b *pictureBox) redraw() {
	b.bits = nil
	invalidate(b.Hwnd())
}

func (b *pictureBox) menu(at win.POINT) {
	m, _ := win.CreatePopupMenu()
	defer m.DestroyMenu()
	label := "&Choose picture..."
	if len(b.pics) > 0 {
		label = "&Replace picture..."
	}
	items(m, cmdInsertPicture, label, cmdPaste, "&Paste", nil,
		cmdPictureToBackground, "Use as &background", cmdRemovePicture, "Re&move picture")
	enableItems(m, clipboardHasPicture(), cmdPaste)
	enableItems(m, len(b.pics) == 1, cmdPictureToBackground)
	enableItems(m, len(b.pics) > 0, cmdRemovePicture)
	b.sm.a.choose(b.sm.a.popup(m, at))
}

func (b *pictureBox) paint() {
	h := b.Hwnd()
	var ps win.PAINTSTRUCT
	hdcW, err := h.BeginPaint(&ps)
	if err != nil {
		return
	}
	defer h.EndPaint(&ps)
	rc, _ := h.GetClientRect()
	buf := newBuffer(uintptr(hdcW), rc.Right, rc.Bottom)
	hdc := buf.hdc
	border := colors.barLine
	if focus, _, _ := procGetFocus.Call(); win.HWND(focus) == h {
		border = colors.accent
	}
	fillRect(hdc, &rc, border)
	inner := win.RECT{Left: 1, Top: 1, Right: rc.Right - 1, Bottom: rc.Bottom - 1}
	fillRect(hdc, &inner, colors.field)
	old, _, _ := procSelectObject.Call(hdc, uiFont(0, 0))
	m := px(8)
	area := win.RECT{Left: m, Top: m, Right: rc.Right - m, Bottom: rc.Bottom - m}
	if len(b.pics) == 0 {
		size := int(px(32))
		mid := (rc.Top + rc.Bottom) / 2
		drawIcon(hdc, "image_add", (rc.Right-int32(size))/2, mid-int32(size), size, colors.textDim)
		area.Top = mid + px(4)
		drawText(hdc, "Click to add a picture", area, dtCenter|dtWordBreak, colors.textDim)
	} else if w, hh := int(area.Right-area.Left), int(area.Bottom-area.Top); w > 0 && hh > 0 {
		if b.bits == nil {
			page, warning := b.sm.a.r.PictureRow(b.pics, b.sm.a.dir(), float64(w), float64(hh))
			b.bits, b.warning = renderOn(page, w, hh, colors.field), warning
		}
		b.bits.blit(hdc, area.Left, area.Top)
		if b.warning != "" {
			drawText(hdc, b.warning, area, dtCenter|dtWordBreak, colors.text)
		}
	}
	procSelectObject.Call(hdc, old)
	buf.blit(uintptr(hdcW), 0, 0)
}
