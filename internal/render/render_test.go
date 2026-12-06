package render

import (
	"os"
	"testing"
)

func TestDemo(t *testing.T) {
	src, err := os.ReadFile("../../examples/demo.md")
	if err != nil {
		t.Fatal(err)
	}
	r := New()
	doc := r.Open(string(src), "../../examples")
	want := []string{"title", "default", "section", "columns", "image-right", "image", "quote", "default", "blank"}
	for i, p := range r.Pages(doc) {
		if p.Layout != want[i] {
			t.Errorf("slide %d: layout %s, want %s", i+1, p.Layout, want[i])
		}
		if len(p.Warnings) > 0 {
			t.Errorf("slide %d: %v", i+1, p.Warnings)
		}
		if p.W != 1280 || p.H != 720 || len(p.Items) == 0 {
			t.Errorf("slide %d: %vx%v, %d items", i+1, p.W, p.H, len(p.Items))
		}
	}
}

func manyPoints(n int) string {
	src := "# T\n\n---\n\n## Many\n\n"
	for range n {
		src += "- a point that takes a line\n"
	}
	return src
}

func TestOverflowShrinks(t *testing.T) {
	r := New()
	doc := r.Open(manyPoints(20), "")
	p := r.Slide(doc.Deck, doc.Theme, 1, "")
	if len(p.Warnings) > 0 {
		t.Errorf("%v", p.Warnings)
	}
	small := false
	for _, it := range p.Items {
		if tx, ok := it.(*Text); ok {
			if tx.Y > 652 && tx.Text == "a point that takes a line" {
				t.Errorf("text below the body: %q at %v", tx.Text, tx.Y)
			}
			if tx.Text == "a point that takes a line" && tx.Size < 30 {
				small = true
			}
		}
	}
	if !small {
		t.Error("the points were not made smaller")
	}
}

func TestOverflowWarns(t *testing.T) {
	r := New()
	doc := r.Open(manyPoints(60), "")
	if p := r.Slide(doc.Deck, doc.Theme, 1, ""); len(p.Warnings) == 0 {
		t.Error("no warning for content that cannot fit")
	}
}
