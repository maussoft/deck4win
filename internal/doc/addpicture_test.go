package doc

import (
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
	for _, markers := range []bool{false, true} {
		p := &Part{Dir: dir, Markers: markers}
		rtf := p.RTF("before " + link + " after\n\n" + link + "\n\n- item")
		if markers == strings.Contains(string(rtf), `\pict`) {
			t.Errorf("markers %v: a picture in the text: %v", markers, !markers)
		}
		md, err := p.Markdown(rtf)
		if err != nil {
			t.Fatal(err)
		}
		if want := "before\n\n" + link + "\n\nafter\n\n" + link + "\n\n- item"; md != want {
			t.Errorf("markers %v: got\n%s\nwant\n%s", markers, md, want)
		}
	}
}
