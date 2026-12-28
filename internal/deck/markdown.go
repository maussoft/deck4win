package deck

import (
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var md = goldmark.New(goldmark.WithExtensions(extension.Table, extension.Strikethrough,
	extension.TaskList, extension.Linkify))

// directive is <!-- layout: name -->, kept for decks from Marpit; a slide
// names its layout in its front matter (layout: name).
var directive = regexp.MustCompile(`(?i)^<!--\s*layout\s*:\s*([A-Za-z0-9_-]+)\s*-->$`)

// LayoutDirective returns the layout a line names when the line is a
// layout directive, such as <!-- layout: two-content -->.
func LayoutDirective(line string) (string, bool) {
	m := directive.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return "", false
	}
	return strings.ToLower(m[1]), true
}

// parseSlide reads the Markdown of a slide; with build, all its lists
// build.
func parseSlide(s *Slide, src string, build bool) {
	b := []byte(src)
	root := md.Parser().Parse(text.NewReader(b))
	r := &reader{src: b, slide: s, build: build}
	s.Blocks = r.blocks(root)
}

type reader struct {
	src   []byte
	slide *Slide
	build bool
}

func (r *reader) blocks(parent ast.Node) []Block {
	var out []Block
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		out = append(out, r.block(n)...)
	}
	return out
}

func (r *reader) block(n ast.Node) []Block {
	switch v := n.(type) {
	case *ast.Heading:
		return []Block{&Heading{Level: v.Level, Text: r.inlines(v, style{})}}
	case *ast.Paragraph, *ast.TextBlock:
		if imgs := r.imagesOnly(n); imgs != nil {
			return imgs
		}
		if in := r.inlines(n, style{}); len(in) > 0 {
			_, tight := n.(*ast.TextBlock)
			return []Block{&Paragraph{Text: in, Tight: tight}}
		}
	case *ast.ThematicBreak:
		return []Block{&Break{}}
	case *ast.Blockquote:
		return []Block{&Quote{Blocks: r.blocks(v)}}
	case *ast.FencedCodeBlock:
		return []Block{&Code{Lang: string(v.Language(r.src)), Text: r.lines(v)}}
	case *ast.CodeBlock:
		return []Block{&Code{Text: r.lines(v)}}
	case *ast.List:
		l := &List{Ordered: v.IsOrdered(), Start: v.Start, Build: r.build || v.Marker == '*' || v.Marker == ')'}
		if l.Start == 0 && l.Ordered {
			l.Start = 1
		}
		for it := v.FirstChild(); it != nil; it = it.NextSibling() {
			item := &Item{Blocks: r.blocks(it)}
			// The checkbox of a task list is the first inline of the item.
			if len(item.Blocks) > 0 {
				if p, ok := item.Blocks[0].(*Paragraph); ok && len(p.Text) > 0 && strings.HasPrefix(p.Text[0].Text, "\x00task") {
					item.Task = 1
					if strings.HasPrefix(p.Text[0].Text, "\x00task+") {
						item.Task = 2
						p.Text[0].Text = strings.TrimPrefix(p.Text[0].Text, "\x00task+")
					} else {
						p.Text[0].Text = strings.TrimPrefix(p.Text[0].Text, "\x00task")
					}
					p.Text = trimLeadingSpace(p.Text)
				}
			}
			l.Items = append(l.Items, item)
		}
		return []Block{l}
	case *east.Table:
		return []Block{r.table(v)}
	case *ast.HTMLBlock:
		r.comment(strings.TrimSpace(r.lines(v)))
	}
	return nil
}

// comment takes a layout directive or a speaker note from an HTML block;
// other HTML is left out, the deck has content only.
func (r *reader) comment(html string) {
	if !strings.HasPrefix(html, "<!--") {
		return
	}
	if m := directive.FindStringSubmatch(html); m != nil {
		r.slide.Layout = strings.ToLower(m[1])
		return
	}
	note := strings.TrimSuffix(strings.TrimPrefix(html, "<!--"), "-->")
	if note = strings.TrimSpace(note); note != "" {
		r.slide.Notes = append(r.slide.Notes, note)
	}
}

func (r *reader) lines(n ast.Node) string {
	var b strings.Builder
	l := n.Lines()
	for i := 0; i < l.Len(); i++ {
		seg := l.At(i)
		b.Write(seg.Value(r.src))
	}
	return strings.TrimRight(b.String(), "\n")
}

// imagesOnly returns the pictures of a paragraph that has nothing else.
func (r *reader) imagesOnly(n ast.Node) []Block {
	var imgs []Block
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch v := c.(type) {
		case *ast.Image:
			imgs = append(imgs, r.image(v))
		case *ast.Text:
			if strings.TrimSpace(string(v.Segment.Value(r.src))) != "" {
				return nil
			}
		default:
			return nil
		}
	}
	return imgs
}

func (r *reader) image(v *ast.Image) *Image {
	return NewImage(string(v.Destination), plain(v, r.src), string(v.Title))
}

// textOf is the text of a text node as it is shown: with the backslash
// escapes (\*) and the entity and character references (&amp;) resolved.
func textOf(t *ast.Text, src []byte) string {
	v := t.Segment.Value(src)
	if t.IsRaw() {
		return string(v)
	}
	v = util.UnescapePunctuations(v)
	v = util.ResolveNumericReferences(v)
	return string(util.ResolveEntityNames(v))
}

func plain(n ast.Node, src []byte) string {
	var b strings.Builder
	ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch v := c.(type) {
			case *ast.Text:
				b.Write(v.Segment.Value(src))
			case *ast.String:
				b.Write(v.Value)
			}
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

type style struct {
	bold, italic, code, strike bool
	link                       string
}

func (r *reader) inlines(parent ast.Node, st style) []Inline {
	var out []Inline
	add := func(s string, st style) {
		if s == "" {
			return
		}
		if n := len(out); n > 0 && !out[n-1].Break && out[n-1].Image == nil {
			last := &out[n-1]
			if last.Bold == st.bold && last.Italic == st.italic && last.Code == st.code && last.Strike == st.strike && last.Link == st.link {
				last.Text += s
				return
			}
		}
		out = append(out, Inline{Text: s, Bold: st.bold, Italic: st.italic, Code: st.code, Strike: st.strike, Link: st.link})
	}
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		switch v := n.(type) {
		case *ast.Text:
			add(textOf(v, r.src), st)
			switch {
			case v.HardLineBreak():
				out = append(out, Inline{Break: true})
			case v.SoftLineBreak():
				add(" ", st)
			}
		case *ast.String:
			add(string(v.Value), st)
		case *ast.CodeSpan:
			s := st
			s.code = true
			add(plain(v, r.src), s)
		case *ast.Emphasis:
			s := st
			if v.Level >= 2 {
				s.bold = true
			} else {
				s.italic = true
			}
			out = appendInlines(out, r.inlines(v, s))
		case *east.Strikethrough:
			s := st
			s.strike = true
			out = appendInlines(out, r.inlines(v, s))
		case *ast.Link:
			s := st
			s.link = string(v.Destination)
			out = appendInlines(out, r.inlines(v, s))
		case *ast.AutoLink:
			s := st
			url := string(v.URL(r.src))
			s.link = url
			if v.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(url, "mailto:") {
				s.link = "mailto:" + url
			}
			add(string(v.Label(r.src)), s)
		case *ast.Image:
			im := r.image(v)
			out = append(out, Inline{Image: im, Text: im.Alt, Bold: st.bold, Italic: st.italic, Strike: st.strike, Link: st.link})
		case *east.TaskCheckBox:
			if v.IsChecked {
				out = append(out, Inline{Text: "\x00task+"})
			} else {
				out = append(out, Inline{Text: "\x00task"})
			}
		case *ast.RawHTML:
			// Inline HTML is left out: the deck has content only.
		default:
			out = appendInlines(out, r.inlines(v, st))
		}
	}
	return out
}

// appendInlines appends b to a, joining runs with the same emphasis.
func appendInlines(a, b []Inline) []Inline {
	for _, in := range b {
		if n := len(a); n > 0 && !in.Break && !a[n-1].Break && in.Image == nil && a[n-1].Image == nil && !strings.HasPrefix(in.Text, "\x00") && !strings.HasPrefix(a[n-1].Text, "\x00") {
			last := &a[n-1]
			if last.Bold == in.Bold && last.Italic == in.Italic && last.Code == in.Code && last.Strike == in.Strike && last.Link == in.Link {
				last.Text += in.Text
				continue
			}
		}
		a = append(a, in)
	}
	return a
}

func trimLeadingSpace(in []Inline) []Inline {
	if len(in) > 0 && in[0].Image == nil {
		in[0].Text = strings.TrimLeft(in[0].Text, " ")
		if in[0].Text == "" && !in[0].Break {
			in = in[1:]
		}
	}
	return in
}

func (r *reader) table(t *east.Table) *Table {
	out := &Table{}
	for _, a := range t.Alignments {
		switch a {
		case east.AlignLeft:
			out.Align = append(out.Align, AlignLeft)
		case east.AlignCenter:
			out.Align = append(out.Align, AlignCenter)
		case east.AlignRight:
			out.Align = append(out.Align, AlignRight)
		default:
			out.Align = append(out.Align, AlignNone)
		}
	}
	for row := t.FirstChild(); row != nil; row = row.NextSibling() {
		var cells [][]Inline
		for c := row.FirstChild(); c != nil; c = c.NextSibling() {
			cells = append(cells, r.inlines(c, style{}))
		}
		if _, ok := row.(*east.TableHeader); ok {
			out.Head = cells
		} else {
			out.Rows = append(out.Rows, cells)
		}
	}
	return out
}

// InlineText is the text of a line of inline Markdown, without its markup:
// what a reader sees of it.
func InlineText(markdown string) string {
	d := Parse("## " + strings.ReplaceAll(markdown, "\n", " "))
	if len(d.Slides) == 0 || len(d.Slides[0].Blocks) == 0 {
		return markdown
	}
	h, ok := d.Slides[0].Blocks[0].(*Heading)
	if !ok {
		return markdown
	}
	var b strings.Builder
	for _, in := range h.Text {
		b.WriteString(in.Text)
	}
	return b.String()
}

// EscapeText writes plain text as inline Markdown that reads back as the
// same text: the characters that would start markup get a backslash.
func EscapeText(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\\', '`', '*', '_', '[', ']', '~', '|', '<', '&', '#':
			b.WriteRune('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}
