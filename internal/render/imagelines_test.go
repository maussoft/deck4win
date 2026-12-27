package render

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A height in lines sets the height of a picture in the text.
func TestImageLines(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "p.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100"/>`), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New()
	heights := func(md string) (out []float64) {
		doc := r.Open("# T\n\n---\nlayout: title-and-content\n---\n\n## A\n\ntext\n\n"+strings.ReplaceAll(md, "PIC", "p.svg"), dir)
		page := r.Slide(doc.Deck, doc.Theme, 1, dir)
		for _, it := range page.Items {
			if p, ok := it.(*Picture); ok {
				out = append(out, p.H)
				if math.Abs(p.W-2*p.H) > 0.1 {
					t.Errorf("%s: %v by %v", md, p.W, p.H)
				}
			}
		}
		return out
	}
	two, four := heights(`![a](PIC "2 lines")`), heights(`![a](PIC "4 lines")`)
	if len(two) != 1 || len(four) != 1 || two[0] < 40 || math.Abs(four[0]-2*two[0]) > 0.1 {
		t.Fatalf("2 lines %v, 4 lines %v", two, four)
	}
	if got := heights(`![a](PIC "2 lines") ![b](PIC)`); len(got) != 2 || got[0] != two[0] || got[1] != two[0] {
		t.Errorf("a row: %v, want %v", got, two[0])
	}
	if got := heights(`![a](PIC)`); len(got) != 1 || got[0] <= four[0] {
		t.Errorf("no height: %v", got)
	}
}
