//go:build windows

package ui

// A RichEdit control keeps the pictures in its text as OLE objects, and asks
// the program for storage for them with IRichEditOleCallback. Without it
// pictures are left out.

import (
	"image"
	"syscall"
	"unsafe"

	"github.com/maussoft/deck4win/internal/doc"
	"github.com/rodrigocfd/windigo/win"
	"golang.org/x/sys/windows"
)

const (
	emGetOleInterface = wmUser + 60
	emSetOleCallback  = wmUser + 70

	hrNotImpl     = 0x80004001
	hrNoInterface = 0x80004002
)

var procStgCreateDocfile = windows.NewLazySystemDLL("ole32.dll").NewProc("StgCreateDocfile")

// oleCallback is a COM object of which there is one, that is never freed.
type oleCallback struct{ vtbl *[13]uintptr }

var richOle = func() *oleCallback {
	ok := func(n int) uintptr { // a method with n arguments that agrees
		switch n {
		case 1:
			return syscall.NewCallback(func(_ uintptr) uintptr { return 0 })
		case 2:
			return syscall.NewCallback(func(_, _ uintptr) uintptr { return 0 })
		case 4:
			return syscall.NewCallback(func(_, _, _, _ uintptr) uintptr { return 0 })
		}
		return syscall.NewCallback(func(_, _, _, _, _, _ uintptr) uintptr { return 0 })
	}
	one := syscall.NewCallback(func(_ uintptr) uintptr { return 1 })
	no4 := syscall.NewCallback(func(_, _, _, _ uintptr) uintptr { return hrNotImpl })
	no5 := syscall.NewCallback(func(_, _, _, _, _ uintptr) uintptr { return hrNotImpl })
	return &oleCallback{vtbl: &[13]uintptr{
		syscall.NewCallback(func(this, iid, out uintptr) uintptr { // QueryInterface
			p := *(**uintptr)(unsafe.Pointer(&out))
			id := *(**windows.GUID)(unsafe.Pointer(&iid))
			if *id == (windows.GUID{Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}) ||
				*id == (windows.GUID{Data1: 0x00020D03, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}) {
				*p = this
				return 0
			}
			*p = 0
			return hrNoInterface
		}),
		one, one, // AddRef, Release
		syscall.NewCallback(func(_, out uintptr) uintptr { // GetNewStorage
			// A temporary file that goes when it is released:
			// STGM_CREATE | STGM_READWRITE | STGM_SHARE_EXCLUSIVE | STGM_DELETEONRELEASE.
			r, _, _ := procStgCreateDocfile.Call(0, 0x1000|0x2|0x10|0x04000000, 0, out)
			return r
		}),
		no4,   // GetInPlaceContext
		ok(2), // ShowContainerUI
		ok(4), // QueryInsertObject
		ok(2), // DeleteObject
		ok(6), // QueryAcceptData
		ok(2), // ContextSensitiveHelp
		no4,   // GetClipboardData
		no4,   // GetDragDropEffect
		no5,   // GetContextMenu
	}}
}()

// inWine tells whether this is Wine. Its text box keeps the pictures but does
// not draw them.
var inWine = windows.NewLazySystemDLL("ntdll.dll").NewProc("wine_get_version").Find() == nil

// reObject is REOBJECT.
type reObject struct {
	size             uint32
	pos              int32
	clsid            windows.GUID
	object, stg, sit uintptr
	cx, cy           int32 // in hundredths of a millimetre
	aspect           uint32
	flags            uint32
	user             uint32
}

// textPicture is a picture in the text: its place in the text, where it is in
// the box, and its size in pixels as doc.Part.Small has it.
type textPicture struct {
	at   int32
	rc   win.RECT
	w, h int
}

func (b *richBox) pictures() []textPicture {
	var ole *struct{ vtbl *[8]uintptr }
	b.send(emGetOleInterface, 0, uintptr(unsafe.Pointer(&ole)))
	if ole == nil {
		return nil
	}
	this := uintptr(unsafe.Pointer(ole))
	defer syscall.SyscallN(ole.vtbl[2], this)      // Release
	n, _, _ := syscall.SyscallN(ole.vtbl[4], this) // GetObjectCount
	var out []textPicture
	for i := range int(int32(n)) {
		var o reObject
		o.size = uint32(unsafe.Sizeof(o))
		if r, _, _ := syscall.SyscallN(ole.vtbl[6], this, uintptr(i), uintptr(unsafe.Pointer(&o)), 0); int32(r) < 0 { // GetObject
			continue
		}
		size := func(v int32, dpi int) int { return (int(v)*dpi + 1270) / 2540 }
		var at win.POINT
		b.send(emPosFromChar, uintptr(unsafe.Pointer(&at)), uintptr(o.pos))
		out = append(out, textPicture{o.pos,
			win.RECT{Left: at.X, Top: at.Y, Right: at.X + int32(size(o.cx, screenDpi())), Bottom: at.Y + int32(size(o.cy, screenDpi()))},
			size(o.cx, 96*doc.SmallScale), size(o.cy, 96*doc.SmallScale)})
	}
	// The top is that of the line, which can be higher than the picture.
	for i := range out {
		for _, p := range out {
			if p.rc.Top == out[i].rc.Top {
				out[i].rc.Bottom = max(out[i].rc.Bottom, p.rc.Bottom)
			}
		}
	}
	return out
}

// pictureAt is the place in the text of the picture at a point of the box, or
// -1. The points just around it count: a text box has the handles there with
// which a picture is resized.
func (b *richBox) pictureAt(x, y int32) int32 {
	m := px(4)
	for _, p := range b.pictures() {
		if x >= p.rc.Left-m && x < p.rc.Right+m && y >= p.rc.Top-m && y < p.rc.Bottom+m {
			return p.at
		}
	}
	return -1
}

// drawPictures draws the pictures in the text, with a frame around one that
// is selected; small gives the one of a size.
func (b *richBox) drawPictures(small func(w, h int) *image.RGBA) {
	pics := b.pictures()
	if len(pics) == 0 {
		return
	}
	sel := b.selection()
	hdc, _, _ := procGetDC.Call(uintptr(b.hwnd))
	defer procReleaseDC.Call(uintptr(b.hwnd), hdc)
	for _, p := range pics {
		img := small(p.w, p.h)
		if img == nil {
			continue
		}
		w, h := px(p.w)/doc.SmallScale, px(p.h)/doc.SmallScale
		top := p.rc.Bottom - h // on the bottom of the line
		toDIB(img).alphaBlit(hdc, p.rc.Left, top, w, h, 1)
		if sel.Min <= p.at && sel.Max > p.at {
			r, bot := p.rc.Left+w, p.rc.Bottom
			for i := range px(2) {
				line(hdc, p.rc.Left, top+i, r, top+i, colors.accent)
				line(hdc, p.rc.Left, bot-1-i, r, bot-1-i, colors.accent)
				line(hdc, p.rc.Left+i, top, p.rc.Left+i, bot, colors.accent)
				line(hdc, r-1-i, top, r-1-i, bot, colors.accent)
			}
		}
	}
}
