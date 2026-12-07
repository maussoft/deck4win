package deck

import (
	"reflect"
	"strings"
	"testing"
)

func TestDocumentRoundTrip(t *testing.T) {
	src := "---\ntitle: Deck\nTheme: dark\n---\nlayout: lead\n---\n\n# One\n\nSub\n\n---\nlayout: two-content\nbuild: yes\nnotes: |\n  a\n\n  b\n---\n\n## Two\n\nleft\n\n```\n***\n```\n\n***\n\nright\n\n- - -\n\nthird\n\n---\n\nno title\n"
	doc := ParseDocument(src)
	if doc.Get("theme") != "dark" || len(doc.Slides) != 3 {
		t.Fatalf("%+v", doc)
	}
	s := doc.Slides[1]
	if s.Title != "Two" || s.TitleLevel != 2 || len(s.Parts) != 3 || s.Parts[1] != "right" || s.Meta.Build != "yes" || s.Meta.Notes != "a\n\nb" {
		t.Fatalf("slide 2: %+v", s)
	}
	if doc.Slides[0].Meta.Layout != "lead" || doc.Slides[2].TitleLevel != 0 {
		t.Fatalf("slides 1, 3: %+v %+v", doc.Slides[0], doc.Slides[2])
	}
	out := doc.Format()
	again := ParseDocument(out)
	if !reflect.DeepEqual(doc, again) {
		t.Errorf("round trip:\n%s\n%+v\n%+v", out, doc, again)
	}
	if out2 := again.Format(); out2 != out {
		t.Errorf("format is not stable:\n%s\n---\n%s", out, out2)
	}
	// The deck reads the same.
	a, b := Parse(src), Parse(out)
	for i := range a.Slides {
		if a.Slides[i].Layout != b.Slides[i].Layout || len(a.Slides[i].Blocks) != len(b.Slides[i].Blocks) {
			t.Errorf("slide %d differs", i+1)
		}
	}
}

func TestFirstSlideMetaWithoutDocumentMeta(t *testing.T) {
	doc := &Document{Slides: []*SlideDoc{{Meta: SlideMeta{Layout: "lead"}, Title: "Hi", TitleLevel: 1, Parts: []string{""}}}}
	d := Parse(doc.Format())
	if len(d.Slides) != 1 || d.Slides[0].Layout != "lead" {
		t.Errorf("%q", doc.Format())
	}
}

func TestSlideSource(t *testing.T) {
	src := "---\ntitle: T\n---\n\n# One\n\n---\n\n## Two\n\ntext\n\n---\n\n## Three\n"
	lines := strings.Split(src, "\n")
	d := Parse(src)
	s := d.Slides[1]
	sd := ParseDocument(src).Slides[1]
	sd.Meta.Layout = "lead"
	sd.Parts = append(sd.Parts, "right")
	out := strings.Join(lines[:s.Sep+1], "\n") + "\n" + sd.Source("") + strings.Join(lines[s.EndLine+1:], "\n")
	d2 := Parse(out)
	if len(d2.Slides) != 3 || d2.Slides[1].Layout != "lead" || len(Parts(d2.Slides[1].Blocks)) != 2 || d2.Meta["title"] != "T" {
		t.Errorf("%q", out)
	}
}

func TestSplitAndDefaults(t *testing.T) {
	src := "---\nsplit: 2\nbuild: yes\n---\n\n# One\n\n- a\n\n## Two\n\n```\n## not\n```\n\n### Three stays\n\n---\nbuild: no\n---\n\n## Four\n\n- b\n"
	d := Parse(src)
	if len(d.Slides) != 3 {
		t.Fatalf("%d slides", len(d.Slides))
	}
	if d.Slides[1].Sep != -1 || d.Slides[1].Line != 9 {
		t.Errorf("slide 2: %+v", d.Slides[1])
	}
	if !d.Slides[0].Blocks[1].(*List).Build || d.Slides[2].Blocks[1].(*List).Build {
		t.Errorf("build defaults wrong")
	}
}
