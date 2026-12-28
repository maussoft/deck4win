//go:build windows

package ui

// A text box puts every picture on the line that the text stands on. For a
// picture at the top or in the middle of its line the text next to it is
// raised instead, which looks the same. This is only for show: package doc
// leaves it out, and undo does not see it.

import (
	"syscall"
	"unsafe"

	"github.com/maussoft/deck4win/internal/doc"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
	"golang.org/x/sys/windows"
)

const (
	emGetScrollPos = wmUser + 221
	emSetScrollPos = wmUser + 222

	cfmOffset = 0x10000000

	tomSuspend = -9999995
	tomResume  = -9999994
)

var iidTextDocument = windows.GUID{Data1: 0x8CC497C0, Data2: 0xA1DF, Data3: 0x11CE, Data4: [8]byte{0x80, 0x98, 0x00, 0xAA, 0x00, 0x47, 0xBE, 0x5D}}

// suspendUndo keeps changes out of the undo steps, until the function that it
// returns is called.
func (b *richBox) suspendUndo() func() {
	var ole, text *struct{ vtbl *[26]uintptr }
	b.send(emGetOleInterface, 0, uintptr(unsafe.Pointer(&ole)))
	if ole == nil {
		return func() {}
	}
	defer syscall.SyscallN(ole.vtbl[2], uintptr(unsafe.Pointer(ole))) // Release
	r, _, _ := syscall.SyscallN(ole.vtbl[0], uintptr(unsafe.Pointer(ole)), uintptr(unsafe.Pointer(&iidTextDocument)), uintptr(unsafe.Pointer(&text)))
	if int32(r) < 0 || text == nil {
		return func() {}
	}
	this := uintptr(unsafe.Pointer(text))
	undo := func(n int32) { syscall.SyscallN(text.vtbl[22], this, uintptr(uint32(n)), 0) }
	undo(tomSuspend)
	return func() {
		undo(tomResume)
		syscall.SyscallN(text.vtbl[2], this) // Release
	}
}

// alignText raises the text in every line as the highest picture in it asks
// for; align tells the place of a picture of a size. raised tells that there
// may be raised text already.
func (b *richBox) alignText(align func(w, h int) string, raised bool) {
	pics := b.pictures()
	highest := map[int]textPicture{} // by line
	inText := map[int32]bool{}
	some := raised
	for _, p := range pics {
		inText[p.at] = true
		n := int(b.send(emExLineFromChar, 0, uintptr(p.at)))
		if q, ok := highest[n]; !ok || p.h > q.h {
			highest[n] = p
		}
		some = some || align(p.w, p.h) != ""
	}
	if !some {
		return
	}
	defer b.suspendUndo()()
	was, typing := b.selection(), b.charFormat()
	var scroll win.POINT
	b.send(emGetScrollPos, 0, uintptr(unsafe.Pointer(&scroll)))
	b.send(uint32(co.WM_SETREDRAW), 0, 0)

	end := int32((&Editor{hwnd: b.hwnd}).TextLength())
	lines := int(b.send(emExLineFromChar, 0, uintptr(end))) + 1
	for n := range lines {
		from, to := int32(b.send(emLineIndex, uintptr(n), 0)), end
		if n+1 < lines {
			to = int32(b.send(emLineIndex, uintptr(n+1), 0))
		}
		p, has := highest[n]
		for from < to {
			if inText[from] {
				from++
				continue
			}
			upTo := from
			for upTo < to && !inText[upTo] {
				upTo++
			}
			b.setSelection(charRange{from, upTo})
			cf := b.charFormat()
			up := int32(0)
			if has {
				up = raise(align(p.w, p.h), int32(p.h*1440/(96*doc.SmallScale)), cf.Height)
			}
			if cf.Mask&cfmOffset == 0 || cf.Offset != up {
				set := newCharFormat()
				set.Mask, set.Effects, set.Offset = cfmOffset, cfmOffset, up // Wine wants it in both
				b.setCharFormat(&set)
			}
			from = upTo
		}
	}

	b.setSelection(was)
	if now := b.charFormat(); was.Min == was.Max && (now.Effects != typing.Effects || now.Height != typing.Height || now.FaceName != typing.FaceName) {
		typing.Mask &^= cfmOffset // bold and the like for what is typed next
		typing.Effects &^= cfmOffset
		b.setCharFormat(&typing)
	}
	b.send(emSetScrollPos, 0, uintptr(unsafe.Pointer(&scroll)))
	b.send(uint32(co.WM_SETREDRAW), 1, 0)
	invalidate(b.hwnd)
}

// raise is how much higher than the bottom of a picture the text is, in
// twips. It never makes the line higher than the picture.
func raise(align string, picture, text int32) int32 {
	top := max(0, picture-text)
	switch align {
	case "top":
		return top
	case "middle":
		return max(0, min(top, picture/2-text*35/100))
	}
	return 0
}

// raiseCaret puts the caret next to raised text: Wine's text box has it on
// the bottom of the line.
func (b *richBox) raiseCaret() {
	var at win.POINT
	if r, _, _ := procGetCaretPos.Call(uintptr(unsafe.Pointer(&at))); r == 0 || at == b.caret {
		return
	}
	b.caret = at
	if cr := b.selection(); cr.Min != cr.Max {
		return
	}
	if cf := b.charFormat(); cf.Offset > 0 {
		b.caret.Y -= cf.Offset * int32(screenDpi()) / 1440
		procSetCaretPos.Call(uintptr(b.caret.X), uintptr(b.caret.Y))
	}
}
