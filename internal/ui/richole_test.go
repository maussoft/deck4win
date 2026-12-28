//go:build windows

package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"github.com/maussoft/deck4win/internal/deck"
	"github.com/maussoft/deck4win/internal/doc"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
)

// The text box gives back the pictures in the text, in their place in the
// line, and one of them can be changed.
func TestRichBoxPictures(t *testing.T) {
	runtime.LockOSThread()
	win.CoInitializeEx(co.COINIT_APARTMENTTHREADED)
	h, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(utf16Ptr("STATIC"))), 0, 0x10CF0000, 0, 0, 600, 400, 0, 0, 0, 0)
	b := newRichBox(win.HWND(h), 5)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a b.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300"><rect width="400" height="300" fill="#08c"/></svg>`), 0o644)
	os.WriteFile(filepath.Join(dir, "c.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300"><rect width="400" height="300" fill="#c80"/></svg>`), 0o644)
	p := &doc.Part{Dir: dir}
	is := func(what, want string) {
		t.Helper()
		if got, err := p.Markdown(b.RTF()); err != nil || got != want {
			t.Errorf("%s: %v, got\n%s\nwant\n%s", what, err, got, want)
		}
	}
	const rest = "\n\n- two\n- ![C](c.svg \"3 lines, middle\")\n\n![C](c.svg) ![C](c.svg \"1 line\")"
	b.SetRTF(p.RTF("one ![A](a%20b.svg) x" + rest))
	is("loaded", "one ![A](a%20b.svg) x"+rest)

	pics := b.pictures()
	if len(pics) != 4 || pics[0].at != 4 || p.Small(pics[0].w, pics[0].h) == nil {
		t.Fatalf("pictures %+v", pics)
	}
	if at := b.pictureAt(pics[0].rc.Left+2, pics[0].rc.Top+2); at != 4 {
		t.Errorf("picture at %d", at)
	}
	if at := b.pictureAt(pics[0].rc.Left-20, pics[0].rc.Top+2); at != -1 {
		t.Errorf("a picture in the text, at %d", at)
	}
	b.setSelection(charRange{4, 5})
	pic := p.Picture(b.pictureRTF())
	if pic == nil || pic.Alt != "A" {
		t.Fatalf("selected %+v", pic)
	}
	pic.Lines, pic.Align = 5, "top"
	b.ReplaceSelection(p.PictureRTF(*pic))
	is("changed", "one ![A](a%20b.svg \"5 lines, top\") x"+rest)
	b.setSelection(charRange{pics[1].at, pics[1].at + 1})
	pic = p.Picture(b.pictureRTF())
	if pic == nil || pic.Lines != 3 {
		t.Fatalf("selected in the list %+v", pic)
	}
	pic.Lines = 2
	b.ReplaceSelection(p.PictureRTF(*pic))
	is("changed in the list", "one ![A](a%20b.svg \"5 lines, top\") x\n\n- two\n- ![C](c.svg \"middle\")\n\n![C](c.svg) ![C](c.svg \"1 line\")")

	// The text next to a picture is raised, and only that.
	up := func(at int32) int32 {
		b.setSelection(charRange{at, at + 1})
		cf := b.charFormat()
		return cf.Offset
	}
	raised := func(md string) (int32, int32, int32) {
		b.SetRTF(p.RTF(md + "\n\nnext"))
		b.setSelection(charRange{2, 2})
		b.alignText(p.Align, false)
		if cr := b.selection(); cr != (charRange{2, 2}) {
			t.Errorf("%s: selection %v", md, cr)
		}
		is("raised", md+"\n\nnext")
		return up(0), up(6), up(10)
	}
	if a, b, c := raised("one ![C](c.svg \"5 lines, top\") two"); a+b+c != 0 {
		t.Errorf("in a narrow box, text on other lines than the picture is raised: %d %d %d", a, b, c)
	}
	b.hwnd.SetWindowPos(0, win.POINT{}, win.SIZE{Cx: 500, Cy: 300}, co.SWP_NOZORDER)
	top, after, next := raised("one ![C](c.svg \"5 lines, top\") two")
	middle, _, _ := raised("one ![C](c.svg \"5 lines, middle\") two")
	bottom, _, _ := raised("one ![C](c.svg \"5 lines\") two")
	small, _, _ := raised("one ![C](c.svg \"5 lines\")![C](c.svg \"top\") two")
	if top < 900 || after != top || next != 0 || middle < top/3 || middle > top*2/3 || bottom != 0 || small != 0 {
		t.Errorf("raised %d %d %d, middle %d, bottom %d, next to a small one %d", top, after, next, middle, bottom, small)
	}

	b.SetRTF(p.RTF("one two"))
	b.setSelection(charRange{3, 3})
	c := p.PictureRTF(doc.Picture{Image: *deck.NewImage("c.svg", "C", "")})
	b.InsertPictures([][]byte{c, c})
	is("inserted", "one ![C](c.svg) ![C](c.svg) two")
	b.SetRTF(p.RTF("one two"))
	b.setSelection(charRange{2, 2})
	b.InsertPictures([][]byte{c})
	is("in a word", "on ![C](c.svg) e two")
	if files, _ := os.ReadDir(dir); len(files) != 2 {
		t.Errorf("pictures were saved again: %v", files)
	}
}
