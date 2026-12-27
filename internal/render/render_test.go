package render

import (
	"os"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	src, err := os.ReadFile("../../examples/demo.md")
	if err != nil {
		t.Fatal(err)
	}
	r := New()
	doc := r.Open(string(src), "../../examples")
	want := []string{"title-slide", "title-and-content", "section-header", "two-content", "comparison", "image-right", "picture-with-caption", "image", "quote", "lead", "title-and-content", "blank"}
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

func TestStepsAndTransitions(t *testing.T) {
	r := New()
	src := "---\ntransition: fade 300ms\n---\n\n# T\n\n---\ntransition: push\nlayout: two-content\n---\n\n## S\n\n* a\n* b\n  * c\n\n***\n\n1) d\n\n- e\n"
	doc := r.Open(src, "")
	p0 := r.Slide(doc.Deck, doc.Theme, 0, "")
	if p0.Transition != "fade" || p0.Duration != 0.3 || p0.Steps != 0 {
		t.Errorf("slide 1: %q %v %d", p0.Transition, p0.Duration, p0.Steps)
	}
	p := r.Slide(doc.Deck, doc.Theme, 1, "")
	if p.Transition != "push" || p.Layout != "two-content" || p.Steps != 4 {
		t.Fatalf("slide 2: %q %q %d", p.Transition, p.Layout, p.Steps)
	}
	prev := -1
	for s := 0; s <= p.Steps; s++ {
		n := len(p.At(s).Items)
		if n <= prev {
			t.Errorf("step %d: %d items, not more than %d", s, n, prev)
		}
		prev = n
	}
	if len(p.At(p.Steps).Items) != len(p.Items) {
		t.Errorf("the last step does not show everything")
	}
}

func TestBuildKindAndStepBox(t *testing.T) {
	r := New()
	doc := r.Open("---\nbuild: slide\n---\n\n## S\n\n- one\n- two\n- three\n\n---\n\n## T\n\n* x\n* y\n", "")
	p := r.Slide(doc.Deck, doc.Theme, 0, "")
	if p.Build != "slide" || p.Steps != 3 {
		t.Fatalf("slide 1: %q, %d steps", p.Build, p.Steps)
	}
	prevY := -1.0
	for s := 1; s <= p.Steps; s++ {
		b := p.StepBox(s)
		if b.Empty() || b.Y <= prevY {
			t.Errorf("step %d: %+v after %v", s, b, prevY)
		}
		prevY = b.Y
	}
	if !p.StepBox(0).Empty() && p.StepBox(4).W != 0 {
		t.Error("a box for a step that does not exist")
	}
	if p := r.Slide(doc.Deck, doc.Theme, 1, ""); p.Build != "slide" {
		t.Errorf("slide 2: %q; the deck's build", p.Build)
	}
}

func TestNumberingAndOverrides(t *testing.T) {
	r := New()
	src := "---\nfooter: Deck\n---\n\n# T\n\n---\nnumbering: skip\nfooter: Special\n---\n\n## A\n\n---\n\n## B\n"
	doc := r.Open(src, "")
	text := func(p *Page) string {
		var b strings.Builder
		for _, it := range p.Items {
			if t, ok := it.(*Text); ok {
				b.WriteString(t.Text + "|")
			}
		}
		return b.String()
	}
	a, b := text(r.Slide(doc.Deck, doc.Theme, 1, "")), text(r.Slide(doc.Deck, doc.Theme, 2, ""))
	if !strings.Contains(a, "Special") || strings.Contains(a, " / ") {
		t.Errorf("slide 2: %s", a)
	}
	if !strings.Contains(b, "Deck") || !strings.Contains(b, "2 / 2") {
		t.Errorf("slide 3: %s", b)
	}
}
