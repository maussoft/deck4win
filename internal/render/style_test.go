package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The width of the picture is a style of image-left and image-right.
func TestLayoutStyles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "p.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100"/>`), 0o644)
	r := New()
	for _, c := range []struct {
		meta string
		x, w float64
		warn string
	}{
		{"layout: image-left", 0, 640, ""},
		{"layout: image-left\nstyle: width-50", 0, 640, ""},
		{"layout: image-left\nstyle: width-33", 0, 424, ""},
		{"layout: image-right\nstyle: width-33", 856, 424, ""},
		{"style: width-33", 856, 424, ""}, // automatic: image-right
		{"layout: image-right\nstyle: width-40", 640, 640, `slide 2: layout image-right has no style "width-40", only width-33, width-50`},
		{"layout: image\nstyle: width-33", 0, 1280, `slide 2: layout image has no style "width-33"`},
	} {
		doc := r.Open("# T\n\n---\n"+c.meta+"\n---\n\n## A\n\ntext\n\n![a](p.svg)\n", dir)
		page := r.Slide(doc.Deck, doc.Theme, 1, dir)
		if got := strings.Join(page.Warnings, "; "); got != c.warn {
			t.Errorf("%q: warnings %q", c.meta, got)
		}
		found := false
		for _, it := range page.Items {
			if p, ok := it.(*Picture); ok {
				found = true
				if p.Clip.X != c.x || p.Clip.W != c.w {
					t.Errorf("%q: %+v", c.meta, p.Clip)
				}
			}
		}
		if !found {
			t.Errorf("%q: no picture", c.meta)
		}
	}
}
