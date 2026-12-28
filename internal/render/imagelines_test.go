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
	if got := heights(`![a](PIC "2 lines") ![b](PIC "1 line")`); len(got) != 2 || got[0] != two[0] || math.Abs(got[1]-two[0]/2) > 0.1 {
		t.Errorf("a row: %v, want %v and half of it", got, two[0])
	}
	if got := heights(`![a](PIC)`); len(got) != 1 || math.Abs(got[0]-two[0]) > 0.1 {
		t.Errorf("no height: %v", got)
	}
}

// A picture in a line of text is two lines high, or as high as it says, and
// the theme can style each height.
func TestInlinePictures(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "p.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100"/>`), 0o644)
	os.WriteFile(filepath.Join(dir, "x.css"), []byte(`@import "default";
.height-1-line { height: 11px; }
img { vertical-align: baseline; }
img.height-2-lines { vertical-align: middle; }
img.height-3-lines { height: 77px; }
`), 0o644)
	r := New()
	slide := func(theme, md string) (pics []*Picture, texts []*Text) {
		doc := r.Open("---\ntheme: "+theme+"\n---\n\n# T\n\n---\nlayout: title-and-content\n---\n\n## A\n\n"+strings.ReplaceAll(md, "PIC", "p.svg"), dir)
		page := r.Slide(doc.Deck, doc.Theme, 1, dir)
		if len(doc.Warnings)+len(page.Warnings) > 0 {
			t.Errorf("%s: %v %v", md, doc.Warnings, page.Warnings)
		}
		for _, it := range page.Items {
			switch v := it.(type) {
			case *Picture:
				pics = append(pics, v)
			case *Text:
				texts = append(texts, v)
			}
		}
		return
	}
	at := func(texts []*Text, s string) *Text {
		for _, x := range texts {
			if strings.TrimSpace(x.Text) == s {
				return x
			}
		}
		t.Fatalf("no text %q", s)
		return nil
	}
	const line = "one ![a](PIC \"1 line\") two\n\nnext"
	pics, texts := slide("default", line)
	one, two := at(texts, "one"), at(texts, "two")
	if len(pics) != 1 || one.Y != two.Y || pics[0].X <= one.X || pics[0].X+pics[0].W > two.X+20 {
		t.Fatalf("%+v between %+v and %+v", pics, one, two)
	}
	_, plain := slide("default", "one two\n\nnext")
	if a, b := at(texts, "next").Y, at(plain, "next").Y; math.Abs(a-b) > 0.1 {
		t.Errorf("a picture of one line moves the text below it from %v to %v", b, a)
	}
	auto := pics[0].H // of a line
	if pics, _ = slide("default", "one ![a](PIC) two"); len(pics) != 1 || math.Abs(pics[0].H-2*auto) > 0.1 {
		t.Errorf("no height: %+v, one line is %v", pics, auto)
	}
	pics, _ = slide("default", "one ![a](PIC \"3 lines\") two")
	if len(pics) != 1 || math.Abs(pics[0].H-3*auto) > 0.1 {
		t.Errorf("3 lines: %+v, one is %v", pics, auto)
	}
	for _, md := range []string{"- one\n- a ![a](PIC) b", "| a ![a](PIC) | b |\n| - | - |\n| c | ![a](PIC) |", "> a **![a](PIC)**", "a [![a](PIC)](https://example.com)"} {
		if pics, _ := slide("default", md); len(pics) != strings.Count(md, "PIC") {
			t.Errorf("%s: %d pictures", md, len(pics))
		}
	}
	// Wider than the slide: smaller.
	if pics, _ := slide("default", "a ![a](PIC \"30 lines\") b"); len(pics) != 1 || pics[0].W > 1200 || math.Abs(pics[0].W-2*pics[0].H) > 0.1 {
		t.Errorf("wide: %+v", pics)
	}
	pics, texts = slide("x.css", "one ![a](PIC \"1 line\") ![a](PIC) ![a](PIC \"3 lines\") two")
	if len(pics) != 3 || pics[0].H != 11 || pics[2].H != 77 || math.Abs(pics[0].Y+pics[0].H-at(texts, "one").Y) > 0.1 {
		t.Errorf("styled: %+v", pics)
	}
	if pics, _ = slide("x.css", "text\n\n![a](PIC \"3 lines\")"); len(pics) != 1 || pics[0].H != 77 {
		t.Errorf("styled, on its own: %+v", pics)
	}
	// The place in the line, of the picture itself and of the theme.
	_, texts = slide("default", "one ![a](PIC \"3 lines\") two")
	bottom := at(texts, "one").Y
	_, texts = slide("default", "one ![a](PIC \"3 lines, middle\") two")
	middle := at(texts, "one").Y
	_, texts = slide("default", "one ![a](PIC \"3 lines, top\") two")
	top := at(texts, "one").Y
	if math.Abs(bottom-top-2*auto) > 0.1 || math.Abs(middle-top-auto) > 0.1 {
		t.Errorf("text at %v (top), %v (middle), %v (bottom), line %v", top, middle, bottom, auto)
	}
	os.WriteFile(filepath.Join(dir, "y.css"), []byte("@import \"default\";\n.align-bottom { vertical-align: top; }\n"), 0o644)
	if _, texts = slide("y.css", "one ![a](PIC \"3 lines\") two"); math.Abs(at(texts, "one").Y-top) > 0.1 {
		t.Error("the theme does not set the place")
	}
	for title, want := range map[string]float64{"4 lines": 3, "4 lines, middle": 3, "1 line, top": 0, "middle": 1, "bottom": 2} {
		pics, _ = slide("default", "text\n\n![a](PIC \"4 lines\") ![b](PIC \""+title+"\")")
		if strings.HasPrefix(title, "4") {
			want = 0
		}
		if len(pics) != 2 || math.Abs(pics[1].Y-pics[0].Y-want*auto) > 0.1 {
			t.Errorf("in a row, %s: %+v", title, pics)
		}
	}
}
