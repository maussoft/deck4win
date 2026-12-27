package doc

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddPicture(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "deck")
	os.MkdirAll(filepath.Join(dir, "media"), 0o755)
	write := func(path, text string) string {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	add := func(path string) string {
		rel, err := AddPicture(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		return rel
	}
	if got := add(write(filepath.Join(dir, "media", "a.png"), "a")); got != filepath.Join("media", "a.png") {
		t.Errorf("in the folder: %q", got)
	}
	out := write(filepath.Join(root, "b.png"), "one")
	if got := add(out); got != "b.png" {
		t.Errorf("copied: %q", got)
	}
	if got := add(out); got != "b.png" {
		t.Errorf("copied again: %q", got)
	}
	write(out, "two")
	got := add(out)
	if got == "b.png" || !strings.HasPrefix(got, "b-") {
		t.Errorf("another picture by the same name: %q", got)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "b.png")); string(b) != "one" {
		t.Errorf("overwritten: %q", b)
	}
}

// Pictures in a line get a paragraph of their own, where a slide shows
// them, and links with odd characters are found.
func TestPartInlinePictures(t *testing.T) {
	dir := t.TempDir()
	jpg, err := os.ReadFile("../../examples/landscape.jpg")
	if err != nil {
		t.Fatal(err)
	}
	name := "100% (new).jpg"
	os.WriteFile(filepath.Join(dir, name), jpg, 0o644)
	link := "![A view](" + PictureLink(name) + ")"
	// A second picture of the same size, and one that is not there.
	os.WriteFile(filepath.Join(dir, "same.jpg"), append(jpg, 0), 0o644)
	const other, gone = "![Other](same.jpg)", "![Gone](https://example.com/gone.png)"
	p := &Part{Dir: dir}
	md, err := p.Markdown(p.RTF("before " + link + " after\n\n" + other + "\n\n- item\n\n" + gone))
	if err != nil {
		t.Fatal(err)
	}
	if want := "before\n\n" + link + "\n\nafter\n\n" + other + "\n\n- item\n\n" + gone; md != want {
		t.Errorf("got\n%s\nwant\n%s", md, want)
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 2 {
		t.Errorf("pictures were saved again: %v", files)
	}
}

// Another picture of the size of one in the text is saved, and does not turn
// into that one.
func TestPartOtherPicture(t *testing.T) {
	write := func(dir string, c color.Color) {
		img := image.NewRGBA(image.Rect(0, 0, 60, 40))
		draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
		var b bytes.Buffer
		png.Encode(&b, img)
		os.WriteFile(filepath.Join(dir, "p.png"), b.Bytes(), 0o644)
	}
	mine, other := t.TempDir(), t.TempDir()
	write(mine, color.RGBA{200, 0, 0, 255})
	write(other, color.RGBA{0, 0, 200, 255})
	p := &Part{Dir: mine}
	p.RTF("![P](p.png)")
	md, err := p.Markdown((&Part{Dir: other}).RTF("![P](p.png)"))
	if err != nil || md == "" || strings.Contains(md, "(p.png)") {
		t.Errorf("%v, got %q", err, md)
	}
	if files, _ := os.ReadDir(mine); len(files) != 2 {
		t.Errorf("not saved: %v", files)
	}
}
