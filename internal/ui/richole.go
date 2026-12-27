//go:build windows

package ui

// A RichEdit control keeps the pictures in its text as OLE objects, and asks
// the program for storage for them with IRichEditOleCallback. Without it
// pictures are left out.

import (
	"image"
	"syscall"
	"unsafe"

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

// drawPictures draws the pictures in the text; small gives the one of a size
// in pixels.
func (b *richBox) drawPictures(small func(w, h int) *image.RGBA) {
	var ole *struct{ vtbl *[8]uintptr }
	b.send(emGetOleInterface, 0, uintptr(unsafe.Pointer(&ole)))
	if ole == nil {
		return
	}
	this := uintptr(unsafe.Pointer(ole))
	defer syscall.SyscallN(ole.vtbl[2], this)      // Release
	n, _, _ := syscall.SyscallN(ole.vtbl[4], this) // GetObjectCount
	if int32(n) <= 0 {
		return
	}
	hdc, _, _ := procGetDC.Call(uintptr(b.hwnd))
	defer procReleaseDC.Call(uintptr(b.hwnd), hdc)
	for i := range uintptr(n) {
		var o reObject
		o.size = uint32(unsafe.Sizeof(o))
		if r, _, _ := syscall.SyscallN(ole.vtbl[6], this, i, uintptr(unsafe.Pointer(&o)), 0); int32(r) < 0 { // GetObject
			continue
		}
		pixels := func(v int32) int { return (int(v)*96 + 1270) / 2540 }
		img := small(pixels(o.cx), pixels(o.cy))
		if img == nil {
			continue
		}
		var at win.POINT
		b.send(emPosFromChar, uintptr(unsafe.Pointer(&at)), uintptr(o.pos))
		d := toDIB(img)
		d.alphaBlit(hdc, at.X, at.Y, px(d.w), px(d.h), 1)
	}
}
