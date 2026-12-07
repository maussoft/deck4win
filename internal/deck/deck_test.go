package deck

import "testing"

func TestParse(t *testing.T) {
	src := "---\ntitle: \"Hello\"\ntheme: dark\n---\n\n# One\n\n<!-- Layout: Columns -->\n\nleft\n\n***\n\nright\n\n---\n\n```\n---\n```\n\n<!-- a note -->\n\n- [x] done\n- [ ] open\n\n![pic](a.png) ![b](b.png)\n---\n"
	d := Parse(src)
	if d.Meta["title"] != "Hello" || d.Meta["theme"] != "dark" {
		t.Errorf("meta %v", d.Meta)
	}
	if len(d.Slides) != 2 {
		t.Fatalf("%d slides", len(d.Slides))
	}
	s := d.Slides[0]
	if s.Layout != "columns" {
		t.Errorf("layout %q", s.Layout)
	}
	if n := len(Parts(s.Blocks[1:])); n != 2 {
		t.Errorf("%d parts", n)
	}
	s = d.Slides[1]
	if _, ok := s.Blocks[0].(*Code); !ok {
		t.Errorf("the --- in code divided the slide: %#v", s.Blocks[0])
	}
	if len(s.Notes) != 1 || s.Notes[0] != "a note" {
		t.Errorf("notes %v", s.Notes)
	}
	l := s.Blocks[1].(*List)
	if l.Items[0].Task != 2 || l.Items[1].Task != 1 || PlainText(l.Items[0].Blocks[0].(*Paragraph).Text) != "done" {
		t.Errorf("tasks %+v", l.Items[0])
	}
	if im, ok := s.Blocks[3].(*Image); !ok || im.Src != "b.png" {
		t.Errorf("images %#v", s.Blocks[2:])
	}
	if d.SlideAt(0) != 0 || d.SlideAt(s.Line) != 1 {
		t.Errorf("SlideAt")
	}
}

func TestInlines(t *testing.T) {
	d := Parse("**bold**text and `code` [link](http://x)")
	in := d.Slides[0].Blocks[0].(*Paragraph).Text
	if !in[0].Bold || in[0].Text != "bold" || in[1].Text != "text and " || !in[2].Code || in[4].Link != "http://x" {
		t.Errorf("%+v", in)
	}
}

func TestLayoutDirective(t *testing.T) {
	if n, ok := LayoutDirective("  <!--LAYOUT:image-left-->"); !ok || n != "image-left" {
		t.Errorf("%q %v", n, ok)
	}
	if _, ok := LayoutDirective("<!-- explain the layout: briefly -->"); ok {
		t.Error("a note was taken for a directive")
	}
}

func TestSlideFrontMatter(t *testing.T) {
	src := "---\ntitle: Deck\ntransition: fade\n---\nlayout: section\n---\n\n# One\n\n---\nlayout: two-content\ntransition: push\nbuild: yes\nnotes: |\n  First line.\n\n  Second line.\n---\n\n## Two\n\n- a\n- b\n\n***\n\nright\n\n---\nPrice: 10 euro\n\n---\n\nlayout: not meta\n"
	d := Parse(src)
	if d.Meta["title"] != "Deck" || d.Meta["transition"] != "fade" {
		t.Fatalf("meta %v", d.Meta)
	}
	if len(d.Slides) != 4 {
		t.Fatalf("%d slides", len(d.Slides))
	}
	s := d.Slides[0]
	if s.Layout != "section" || s.Sep != 3 || s.MetaEnd != 5 || s.Line != 6 {
		t.Errorf("slide 1: %+v", s)
	}
	s = d.Slides[1]
	if s.Layout != "two-content" || s.Transition != "push" || len(s.Notes) != 1 || s.Notes[0] != "First line.\n\nSecond line." {
		t.Errorf("slide 2: %+v %q", s, s.Notes)
	}
	if l, ok := s.Blocks[1].(*List); !ok || !l.Build {
		t.Errorf("slide 2: the list does not build")
	}
	if len(Parts(s.Blocks)) != 2 {
		t.Errorf("slide 2: %d parts", len(Parts(s.Blocks)))
	}
	if s := d.Slides[2]; s.Layout != "" || len(s.Blocks) != 1 {
		t.Errorf("slide 3 is content: %+v", s)
	}
	if s := d.Slides[3]; s.Layout != "" || len(s.Blocks) != 1 {
		t.Errorf("slide 4 is content: %+v", s)
	}
}

func TestBuildMarker(t *testing.T) {
	d := Parse("* a\n* b\n\n- c\n\n1) d\n")
	b := d.Slides[0].Blocks
	if !b[0].(*List).Build || b[1].(*List).Build || !b[2].(*List).Build {
		t.Errorf("builds wrong")
	}
}

func TestFirstSlideSeparator(t *testing.T) {
	if s := Parse("---\ntitle: T\n---\n\n# One\n").Slides[0]; s.Sep != 2 || s.MetaEnd != -1 {
		t.Errorf("with document meta: %+v", s)
	}
	if s := Parse("# One\n").Slides[0]; s.Sep != -1 {
		t.Errorf("without: %+v", s)
	}
}
