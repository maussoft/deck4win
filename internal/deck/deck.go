// Package deck reads a slide deck: a Markdown file of slides separated by
// lines of three dashes. It may start with a front matter, for the
// document; every slide may start with one of its own, for its meta
// fields: its layout, its transition, whether its lists build and its
// speaker notes. Within a slide, *** divides columns. Nothing in a deck says how the slides look: that
// is the theme's (package theme), and a slide can only name one of its
// layouts.
package deck

import (
	"regexp"
	"strconv"
	"strings"
)

// Deck is a parsed deck.
type Deck struct {
	// Meta is the front matter: the theme and values for the theme's
	// templates, such as title, author, date and footer.
	Meta   map[string]string
	Slides []*Slide
}

// Slide is one slide: its meta fields and its blocks, in the order of the
// Markdown.
type Slide struct {
	// Line and EndLine are the first and the last line of the slide in the
	// file, counted from 0, after its meta fields; the separator lines are
	// not part of a slide.
	Line, EndLine int
	// Sep is the line of dashes before the slide, or -1 when it has none:
	// the first slide of a deck without front matter, or a slide that starts
	// at a heading (split: in the document meta).
	Sep int
	// MetaEnd is the line of dashes that ends the slide's front matter,
	// or -1 when it has none.
	MetaEnd int
	// Meta are the slide's meta fields, from its front matter.
	Meta map[string]string
	// Layout is the layout the slide names (layout: two-content), or "".
	Layout string
	// Styles are the styles of the layout that the slide has (style: width-33).
	Styles []string
	// Transition is the transition the slide comes in with (transition:
	// fade), or "" for the one of the deck or the theme.
	Transition string
	// Build is how the items of its lists that build come in, one at a
	// time: appear, fade or slide; "" when the lists do not build, unless
	// they are written with * or 1) (then they fade).
	Build  string
	Blocks []Block
	// Notes are the speaker notes: the notes field, and HTML comments
	// other than a layout directive (as in Marpit).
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
	// List is a bullet or numbered list. A list that builds shows its
	// items one by one when presenting: a bullet list written with *, or a
	// numbered list written with 1), as in Marpit.
	List struct {
		Ordered bool
		Start   int
		Build   bool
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
	// Image is a picture. On a paragraph of its own it is content, which the
	// layout places; within a line of text it is part of an Inline.
	Image struct {
		Src, Alt string
		Lines    float64 // the height in lines of text
		Align    string  // in the line: top, middle, or "" for bottom
	}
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
// (its Text is empty). A picture has its alt text as Text.
type Inline struct {
	Image  *Image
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

// SlideKeys are the meta fields of a slide. A slide's front matter has
// only these, so that a slide that starts with "Price: 10 euro" is still
// content.
var SlideKeys = []string{"layout", "style", "transition", "build", "notes", "numbering", "background", "header", "footer"}

func isSlideKey(k string) bool {
	for _, s := range SlideKeys {
		if strings.EqualFold(k, s) {
			return true
		}
	}
	return false
}

// Parse reads a deck.
func Parse(src string) *Deck {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.TrimPrefix(src, "\uFEFF")
	lines := strings.Split(src, "\n")
	d := &Deck{Meta: map[string]string{}}

	start, sep, metaEnd := 0, -1, -1
	meta := map[string]string{}
	if len(lines) > 0 && isSeparator(lines[0]) {
		// The document's front matter: up to the next separator.
		for i := 1; i < len(lines); i++ {
			if isSeparator(lines[i]) {
				d.Meta = ParseFrontMatter(lines[1:i])
				start, sep = i+1, i
				// The first slide's own front matter may follow.
				if end := slideFrontMatter(lines, start); end > 0 {
					meta = ParseFrontMatter(lines[start:end])
					metaEnd, start = end, end+1
				}
				break
			}
		}
	}

	// split: N in the document meta starts a slide at every heading of
	// level N or less, too.
	split, _ := strconv.Atoi(strings.TrimSpace(d.Meta["split"]))
	fence := ""
	from := start
	flush := func(to int) {
		s := &Slide{Line: from, EndLine: to - 1, Sep: sep, MetaEnd: metaEnd, Meta: meta}
		s.Layout = strings.ToLower(meta["layout"])
		s.Styles = StyleNames(meta["style"])
		s.Transition = strings.ToLower(meta["transition"])
		if n := strings.TrimSpace(meta["notes"]); n != "" {
			s.Notes = append(s.Notes, n)
		}
		build, ok := meta["build"]
		if !ok {
			build = d.Meta["build"]
		}
		s.Build = BuildKind(build)
		parseSlide(s, strings.Join(lines[from:to], "\n"), s.Build != "")
		d.Slides = append(d.Slides, s)
	}
	for i := start; i < len(lines); i++ {
		line := lines[i]
		if f := fenceOf(line); f != "" {
			fence = nextFence(fence, f, line)
			continue
		}
		if fence != "" {
			continue
		}
		if m := atxHeading.FindStringSubmatch(line); m != nil && len(m[1]) <= split && hasContent(lines[from:i]) {
			flush(i)
			from, sep, metaEnd, meta = i, -1, -1, map[string]string{}
			continue
		}
		if !isSeparator(line) {
			continue
		}
		flush(i)
		from, sep, metaEnd, meta = i+1, i, -1, map[string]string{}
		if end := slideFrontMatter(lines, i+1); end > 0 {
			meta = ParseFrontMatter(lines[i+1 : end])
			from, metaEnd = end+1, end
			i = end
		}
	}
	flush(len(lines))
	// A deck that ends with a separator has no empty slide after it.
	if n := len(d.Slides); n > 1 && empty(d.Slides[n-1]) {
		d.Slides = d.Slides[:n-1]
	}
	return d
}

// slideFrontMatter returns the separator that ends the front matter of a
// slide starting at line from, or -1 when the slide has none. A front
// matter starts right after the separator (no blank line) and has only
// slide keys, with the indented lines of their | and > values.
func slideFrontMatter(lines []string, from int) int {
	if from >= len(lines) || !metaKeyLine(lines[from]) {
		return -1
	}
	for i := from + 1; i < len(lines); i++ {
		l := lines[i]
		switch {
		case isSeparator(l):
			return i
		case strings.TrimSpace(l) == "", strings.HasPrefix(l, " "), strings.HasPrefix(l, "\t"),
			strings.HasPrefix(strings.TrimSpace(l), "#"), metaKeyLine(l):
		default:
			return -1
		}
	}
	return -1
}

var keyLine = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_-]*)\s*:(\s|$)`)

func metaKeyLine(l string) bool {
	m := keyLine.FindStringSubmatch(l)
	return m != nil && isSlideKey(m[1])
}

func hasContent(lines []string) bool {
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			return true
		}
	}
	return false
}

// StyleNames reads the value of style: one or more names, divided by spaces
// or commas.
func StyleNames(v string) []string {
	return strings.FieldsFunc(strings.ToLower(v), func(r rune) bool { return r == ' ' || r == ',' || r == '\t' || r == '\n' })
}

// Builds are the values of build: other than no, the way the items of
// lists come in one at a time.
var Builds = []string{"no", "appear", "fade", "slide"}

// BuildKind reads a build value: "" for no build, else appear, fade or
// slide. yes (and true, on, lists) is fade.
func BuildKind(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	switch v {
	case "appear", "fade", "slide":
		return v
	}
	if truth(v) {
		return "fade"
	}
	return ""
}

func truth(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "yes", "on", "1", "lists":
		return true
	}
	return false
}

func empty(s *Slide) bool {
	return len(s.Blocks) == 0 && len(s.Notes) == 0 && len(s.Meta) == 0
}

// isSeparator tells whether a line divides slides: three dashes and nothing
// else (trailing spaces are allowed).
func isSeparator(line string) bool { return strings.TrimRight(line, " \t") == "---" }

// nextFence returns the fence that is open after a fence line.
func nextFence(open, f, line string) string {
	switch {
	case open == "":
		return f
	case strings.HasPrefix(strings.TrimSpace(line), open) && strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), open[:1])) == "":
		return ""
	}
	return open
}

// Transitions are the transitions a slide can come in with.
var Transitions = []string{"none", "fade", "push", "wipe", "zoom"}

// IsTransition tells whether a word is the name of a transition.
func IsTransition(w string) bool {
	for _, t := range Transitions {
		if strings.EqualFold(w, t) {
			return true
		}
	}
	return false
}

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

// ParseFrontMatter reads "key: value" lines. Values may be quoted, and a
// value of | or > takes the indented lines below it: as they are (|) or
// joined into one line (>). Nested YAML is not supported, and lines that
// are not "key: value" are skipped.
func ParseFrontMatter(lines []string) map[string]string {
	m := map[string]string{}
	for i := 0; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		k, v, ok := strings.Cut(t, ":")
		if !ok {
			continue
		}
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		if v == "|" || v == ">" || v == "|-" || v == ">-" {
			var block []string
			for i+1 < len(lines) && (strings.TrimSpace(lines[i+1]) == "" || lines[i+1][0] == ' ' || lines[i+1][0] == '\t') {
				i++
				block = append(block, lines[i])
			}
			v = blockValue(block, v[0] == '>')
		} else if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
		}
		if k != "" {
			m[k] = v
		}
	}
	return m
}

// blockValue removes the common indent of a block value's lines; folded,
// lines are joined with spaces and blank lines divide paragraphs.
func blockValue(lines []string, folded bool) string {
	indent := -1
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}
		n := len(l) - len(strings.TrimLeft(l, " \t"))
		if indent < 0 || n < indent {
			indent = n
		}
	}
	for i, l := range lines {
		if len(l) >= indent && indent > 0 {
			lines[i] = l[indent:]
		} else {
			lines[i] = strings.TrimSpace(l)
		}
	}
	out := strings.Trim(strings.Join(lines, "\n"), "\n")
	if folded {
		paras := strings.Split(out, "\n\n")
		for i, p := range paras {
			paras[i] = strings.Join(strings.Fields(p), " ")
		}
		out = strings.Join(paras, "\n\n")
	}
	return out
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
