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

// Pictures stay in their line, with their link, description, height and place,
// also when they cannot be shown.
func TestPartInlinePictures(t *testing.T) {
	dir := t.TempDir()
	jpg, err := os.ReadFile("../../examples/landscape.jpg")
	if err != nil {
		t.Fatal(err)
	}
	name := "100% (new).jpg"
	os.WriteFile(filepath.Join(dir, name), jpg, 0o644)
	os.WriteFile(filepath.Join(dir, "same.jpg"), append(jpg, 0), 0o644)
	link := PictureLink(name)
	const gone = "![Gone](https://example.com/a,b.png \"1.5 lines, top\")"
	p := &Part{Dir: dir}
	for _, md := range []string{
		"![A view](" + link + ")\n\n![Other](same.jpg \"5 lines\")\n\n- item\n\n" + gone,
		"![A view](" + link + ") ![A view](" + link + " \"1 line\") ![A view](" + link + " \"middle\")",
		"- one\n- ![Other](same.jpg)\n- see ![Other](same.jpg \"1 line\"), **there**",
		"### A ![Other](same.jpg) view",
		"[![Other](same.jpg)](https://example.com)",
		"![Other](same.jpg \"98 lines\") ![Other](same.jpg \"99 lines\")", // the same size in the box
	} {
		if got, err := p.Markdown(p.RTF(md)); err != nil || got != md {
			t.Errorf("%v, got\n%s\nwant\n%s", err, got, md)
		}
	}
	if files, _ := os.ReadDir(dir); len(files) != 2 {
		t.Errorf("pictures were saved again: %v", files)
	}
}

// Text that the text box raised next to a picture is just text.
func TestPartRaised(t *testing.T) {
	p := &Part{}
	md, err := p.Markdown([]byte(`{\rtf1\ansi {\up100 one} two\par}`))
	if err != nil || md != "one two" || !p.Raised {
		t.Errorf("%v, got %q, raised %v", err, md, p.Raised)
	}
	if p.Markdown([]byte(`{\rtf1\ansi one\par}`)); p.Raised {
		t.Error("raised")
	}
}

// One picture can be read, changed and put back.
func TestPartPicture(t *testing.T) {
	p := &Part{Dir: "../../examples"}
	pic := p.Picture(p.RTF("![View](landscape.jpg \"5 lines, top\")"))
	if pic == nil || pic.Src != "landscape.jpg" || pic.Alt != "View" || pic.Lines != 5 || pic.Align != "top" {
		t.Fatalf("got %+v", pic)
	}
	pic.Lines, pic.Align = 1, ""
	if md, err := p.Markdown(p.PictureRTF(*pic)); err != nil || md != "![View](landscape.jpg \"1 line\")" {
		t.Errorf("%v, got %q", err, md)
	}
	for _, md := range []string{"", "x", "a ![View](landscape.jpg)", "![View](landscape.jpg) ![View](landscape.jpg)"} {
		if got := p.Picture(p.RTF(md)); got != nil {
			t.Errorf("%q: got %+v", md, got)
		}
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
