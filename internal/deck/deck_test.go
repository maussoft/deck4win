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
