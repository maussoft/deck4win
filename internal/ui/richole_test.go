//go:build windows

package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"github.com/maussoft/deck4win/internal/doc"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
)

// The text box gives back the pictures in the text, and in the same place.
func TestRichBoxPictures(t *testing.T) {
	runtime.LockOSThread()
	win.CoInitializeEx(co.COINIT_APARTMENTTHREADED)
	h, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(utf16Ptr("STATIC"))), 0, 0x10CF0000, 0, 0, 600, 400, 0, 0, 0, 0)
	b := newRichBox(win.HWND(h), 5)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a b.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300"><rect width="400" height="300" fill="#08c"/></svg>`), 0o644)
	os.WriteFile(filepath.Join(dir, "c.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300"><rect width="400" height="300" fill="#c80"/></svg>`), 0o644)
	p := &doc.Part{Dir: dir}
	const src = "one\n\n![A](a%20b.svg)\n\ntwo\n\n![C](c.svg)"
	b.SetRTF(p.RTF(src))
	if got, err := p.Markdown(b.RTF()); err != nil || got != src {
		t.Errorf("%v, got\n%s", err, got)
	}
	b.setSelection(charRange{0, 0})
	b.InsertRTF(p.RTF("![C](c.svg)"))
	if got, err := p.Markdown(b.RTF()); err != nil || got != "![C](c.svg)\n\n"+src {
		t.Errorf("inserted: %v, got\n%s", err, got)
	}
	if files, _ := os.ReadDir(dir); len(files) != 2 {
		t.Errorf("pictures were saved again: %v", files)
	}
}
