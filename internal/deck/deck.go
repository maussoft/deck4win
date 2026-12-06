// Package deck reads a slide deck: a Markdown file with an optional front
// matter, slides separated by lines of three dashes, and nothing that says
// how the slides look. The look is the theme's (package theme): a slide may
// only name the layout it wants, with <!-- layout: name -->.
package deck

import (
	"strings"
)

// Deck is a parsed deck.
type Deck struct {
	// Meta is the front matter: the theme and values for the theme's
	// templates, such as title, author, date and footer.
	Meta   map[string]string
	Slides []*Slide
}

// Slide is one slide: its blocks, in the order of the Markdown.
type Slide struct {
	// Line and EndLine are the first and the last line of the slide in the
	// file, counted from 0; the separator lines are not part of a slide.
	Line, EndLine int
	// Layout is the layout named in a <!-- layout: name --> comment, or "".
	Layout string
	Blocks []Block
	// Notes are the other comments: the speaker notes.
	Notes []string
}

// Block is one of the block types below.
type Block interface{ block() }

type (
	// Heading is a heading of level 1 to 6.
	Heading struct {
		Level int
		Text  []Inline
	}
	// Paragraph is text. A tight paragraph is the text of an item of a
	// tight list (without blank lines between the items): it has no
	// margins.
	Paragraph struct {
		Text  []Inline
		Tight bool
	}
	// List is a bullet or numbered list.
	List struct {
		Ordered bool
		Start   int
		Items   []*Item
	}
	// Quote is a block quote.
	Quote struct{ Blocks []Block }
	// Code is a fenced or indented code block.
	Code struct{ Lang, Text string }
	// Table is a GitHub table.
	Table struct {
		Align []Align
		Head  [][]Inline
		Rows  [][][]Inline
	}
	// Image is a picture on a paragraph of its own: content, which the
	// layout places. Pictures inside text are left out (their alt text is
	// shown instead).
	Image struct{ Src, Alt string }
	// Break is a thematic break (*** or ___): it divides a slide into
	// parts, which a layout can place side by side.
	Break struct{}
)

// Item is a list item; Task is 0 for no checkbox, 1 open and 2 checked.
type Item struct {
	Blocks []Block
	Task   int
}

// Align is the alignment of a table column.
type Align int

const (
	AlignNone Align = iota
	AlignLeft
	AlignCenter
	AlignRight
)

func (*Heading) block()   {}
func (*Paragraph) block() {}
func (*List) block()      {}
func (*Quote) block()     {}
func (*Code) block()      {}
func (*Table) block()     {}
func (*Image) block()     {}
func (*Break) block()     {}

// Inline is a run of text with its emphasis. Break is a hard line break
// (its Text is empty).
type Inline struct {
	Text   string
	Bold   bool
	Italic bool
	Code   bool
	Strike bool
	Link   string
	Break  bool
}

// PlainText returns the text of inlines without emphasis.
func PlainText(in []Inline) string {
	var b strings.Builder
	for _, r := range in {
		if r.Break {
			b.WriteByte(' ')
		}
		b.WriteString(r.Text)
	}
	return b.String()
}

// Parse reads a deck.
func Parse(src string) *Deck {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.TrimPrefix(src, "\uFEFF")
	lines := strings.Split(src, "\n")
	d := &Deck{Meta: map[string]string{}}

	start := 0
	if len(lines) > 0 && isSeparator(lines[0]) {
		// Front matter: up to the next separator.
		for i := 1; i < len(lines); i++ {
			if isSeparator(lines[i]) {
				d.Meta = parseFrontMatter(lines[1:i])
				start = i + 1
				break
			}
		}
	}

	fence := ""
	from := start
	flush := func(to int) {
		s := &Slide{Line: from, EndLine: to - 1}
		parseSlide(s, strings.Join(lines[from:to], "\n"))
		d.Slides = append(d.Slides, s)
	}
	for i := start; i < len(lines); i++ {
		line := lines[i]
		if f := fenceOf(line); f != "" {
			switch {
			case fence == "":
				fence = f
			case strings.HasPrefix(strings.TrimSpace(line), fence) && strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), fence[:1])) == "":
				fence = ""
			}
			continue
		}
		if fence == "" && isSeparator(line) {
			flush(i)
			from = i + 1
		}
	}
	flush(len(lines))
	// A deck that ends with a separator has no empty slide after it.
	if n := len(d.Slides); n > 1 && empty(d.Slides[n-1]) {
		d.Slides = d.Slides[:n-1]
	}
	return d
}

func empty(s *Slide) bool { return len(s.Blocks) == 0 && len(s.Notes) == 0 && s.Layout == "" }

// isSeparator tells whether a line divides slides: three dashes and nothing
// else (trailing spaces are allowed).
func isSeparator(line string) bool { return strings.TrimRight(line, " \t") == "---" }

// fenceOf returns the fence a line opens or closes (``` or ~~~, or longer).
func fenceOf(line string) string {
	t := strings.TrimLeft(line, " ")
	if len(line)-len(t) > 3 || len(t) < 3 {
		return ""
	}
	c := t[0]
	if c != '`' && c != '~' {
		return ""
	}
	n := 0
	for n < len(t) && t[n] == c {
		n++
	}
	if n < 3 {
		return ""
	}
	return t[:n]
}

// parseFrontMatter reads "key: value" lines. Values may be quoted; nested
// YAML is not supported, and lines that are not "key: value" are skipped.
func parseFrontMatter(lines []string) map[string]string {
	m := map[string]string{}
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		k, v, ok := strings.Cut(t, ":")
		if !ok {
			continue
		}
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
		}
		if k != "" {
			m[k] = v
		}
	}
	return m
}

// SlideAt returns the index of the slide at a line of the file (counted
// from 0); the front matter belongs to the first slide.
func (d *Deck) SlideAt(line int) int {
	for i, s := range d.Slides {
		if line <= s.EndLine+1 {
			return i
		}
	}
	return max(0, len(d.Slides)-1)
}

// Parts divides blocks at the breaks; the result has at least one part.
func Parts(blocks []Block) [][]Block {
	parts := [][]Block{nil}
	for _, b := range blocks {
		if _, ok := b.(*Break); ok {
			parts = append(parts, nil)
			continue
		}
		parts[len(parts)-1] = append(parts[len(parts)-1], b)
	}
	return parts
}
