package deck

import (
	"regexp"
	"strings"
)

// Document is a deck as fields to edit, as the slide editor shows it: the
// document meta, then the slides, each with its meta, its title and its
// columns. Format writes it back as Markdown, and ParseDocument reads it,
// so a deck can be edited a field at a time without a text editor.
type Document struct {
	// Meta is the document's front matter, in the order of the file.
	Meta []Field
	// HasMeta tells whether the deck has a front matter, even an empty one.
	HasMeta bool
	Slides  []*SlideDoc
}

// Field is a key of a front matter and its value; a value may span lines.
type Field struct{ Key, Value string }

// SlideDoc is one slide: its meta fields and its content.
type SlideDoc struct {
	Meta SlideMeta
	// Title is the text of the heading the slide starts with, without the
	// #s, and TitleLevel its level (1 to 6); 0 when the slide has no title.
	Title      string
	TitleLevel int
	// Parts are the columns of the slide, as Markdown: the content after
	// the title, divided at the lines of *** (or ___). A slide without
	// columns has one part.
	Parts []string
}

// SlideMeta are the fields of a slide's front matter. Empty fields take
// the value of the document meta.
type SlideMeta struct {
	Layout     string // a layout of the theme, or "" for the automatic one
	Style      string // a style of the layout, such as width-33, or more of them
	Transition string // none, fade, push, wipe or zoom, perhaps with a duration
	Build      string // yes: all lists appear item by item; no
	Notes      string // the speaker notes
	Numbering  string // hide: no slide number; skip: not counted either
	Background string // a picture covering the slide
	Header     string // text for the theme's header
	Footer     string // text for the theme's footer
}

// Empty tells whether the meta has no fields.
func (m SlideMeta) Empty() bool { return m == SlideMeta{} }

// Fields returns the meta in the order they are written.
func (m SlideMeta) Fields() []Field {
	var out []Field
	if m.Layout != "" {
		out = append(out, Field{"layout", m.Layout})
	}
	if m.Style != "" {
		out = append(out, Field{"style", m.Style})
	}
	if m.Transition != "" {
		out = append(out, Field{"transition", m.Transition})
	}
	for _, f := range []Field{{"build", m.Build}, {"numbering", m.Numbering}, {"background", m.Background},
		{"header", m.Header}, {"footer", m.Footer}} {
		if f.Value != "" {
			out = append(out, f)
		}
	}
	if strings.TrimSpace(m.Notes) != "" {
		out = append(out, Field{"notes", m.Notes})
	}
	return out
}

// Get returns the value of a document meta field, or "".
func (d *Document) Get(key string) string {
	for _, f := range d.Meta {
		if strings.EqualFold(f.Key, key) {
			return f.Value
		}
	}
	return ""
}

// Set sets a document meta field, adding it at the end when it is new; an
// empty value removes it.
func (d *Document) Set(key, value string) {
	for i, f := range d.Meta {
		if strings.EqualFold(f.Key, key) {
			if value == "" {
				d.Meta = append(d.Meta[:i], d.Meta[i+1:]...)
			} else {
				d.Meta[i].Value = value
			}
			return
		}
	}
	if value != "" {
		d.Meta = append(d.Meta, Field{key, value})
		d.HasMeta = true
	}
}

// ParseDocument reads a deck into fields. HTML comments stay in the parts
// they are in.
func ParseDocument(src string) *Document {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.TrimPrefix(src, "\uFEFF")
	lines := strings.Split(src, "\n")
	parsed := Parse(src)
	doc := &Document{}
	if len(lines) > 0 && isSeparator(lines[0]) {
		for i := 1; i < len(lines); i++ {
			if isSeparator(lines[i]) {
				doc.HasMeta = true
				doc.Meta = orderedFields(lines[1:i])
				break
			}
		}
	}
	for _, s := range parsed.Slides {
		sd := &SlideDoc{Meta: SlideMeta{
			Layout:     s.Meta["layout"],
			Style:      s.Meta["style"],
			Transition: s.Meta["transition"],
			Build:      s.Meta["build"],
			Notes:      s.Meta["notes"],
			Numbering:  s.Meta["numbering"],
			Background: s.Meta["background"],
			Header:     s.Meta["header"],
			Footer:     s.Meta["footer"],
		}}
		var body []string
		if s.Line < len(lines) {
			body = lines[s.Line:min(s.EndLine+1, len(lines))]
		}
		body = trimBlank(body)
		if len(body) > 0 {
			if m := atxHeading.FindStringSubmatch(body[0]); m != nil {
				sd.TitleLevel = len(m[1])
				sd.Title = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(m[2]), "#"))
				body = trimBlank(body[1:])
			}
		}
		for _, p := range splitParts(body) {
			sd.Parts = append(sd.Parts, strings.Join(trimBlank(p), "\n"))
		}
		doc.Slides = append(doc.Slides, sd)
	}
	return doc
}

var (
	atxHeading = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*))?$`)
	partBreak  = regexp.MustCompile(`^ {0,3}(?:(?:\*[ \t]*){3,}|(?:_[ \t]*){3,}|(?:-[ \t]*){3,})$`)
)

// splitParts divides lines at the part breaks outside code.
func splitParts(lines []string) [][]string {
	parts := [][]string{nil}
	fence := ""
	for _, l := range lines {
		if f := fenceOf(l); f != "" {
			fence = nextFence(fence, f, l)
		} else if fence == "" && partBreak.MatchString(l) && !isSeparator(l) {
			parts = append(parts, nil)
			continue
		}
		parts[len(parts)-1] = append(parts[len(parts)-1], l)
	}
	return parts
}

func trimBlank(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// orderedFields reads a front matter as ParseFrontMatter does, keeping the
// order and the case of the keys.
func orderedFields(lines []string) []Field {
	values := ParseFrontMatter(lines)
	var out []Field
	seen := map[string]bool{}
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t") {
			continue
		}
		k, _, ok := strings.Cut(t, ":")
		k = strings.TrimSpace(k)
		lk := strings.ToLower(k)
		if !ok || k == "" || seen[lk] {
			continue
		}
		seen[lk] = true
		out = append(out, Field{k, values[lk]})
	}
	return out
}

// Format writes the document as Markdown.
func (d *Document) Format() string {
	var b strings.Builder
	if d.HasMeta || len(d.Meta) > 0 {
		b.WriteString("---\n")
		writeFields(&b, d.Meta)
		b.WriteString("---\n")
	}
	for i, s := range d.Slides {
		switch {
		case i > 0:
			b.WriteString("\n---\n")
		case !s.Meta.Empty() && !(d.HasMeta || len(d.Meta) > 0):
			// The first slide's meta needs a document meta before it.
			b.WriteString("---\n---\n")
		}
		if !s.Meta.Empty() {
			writeFields(&b, s.Meta.Fields())
			b.WriteString("---\n")
		}
		b.WriteString(s.Markdown())
	}
	return b.String()
}

// Source writes a slide as it goes in the file, from the line after its
// separator up to the next separator: its front matter and its content.
// open goes before the front matter, when there is one: "" after a
// separator, "---\n" for a slide that starts at a heading, "---\n---\n"
// for the first slide of a deck without document meta.
func (s *SlideDoc) Source(open string) string {
	var b strings.Builder
	if !s.Meta.Empty() {
		b.WriteString(open)
		writeFields(&b, s.Meta.Fields())
		b.WriteString("---\n")
	}
	b.WriteString(s.Markdown())
	b.WriteString("\n")
	return b.String()
}

// Markdown writes the content of a slide: its title and its parts, with a
// blank line before them.
func (s *SlideDoc) Markdown() string {
	var b strings.Builder
	if s.TitleLevel > 0 {
		b.WriteString("\n" + strings.Repeat("#", s.TitleLevel) + " " + s.Title + "\n")
	}
	for i, p := range s.Parts {
		if i > 0 {
			b.WriteString("\n***\n")
		}
		if p = strings.Trim(p, "\n"); p != "" {
			b.WriteString("\n" + p + "\n")
		}
	}
	return b.String()
}

func writeFields(b *strings.Builder, fields []Field) {
	for _, f := range fields {
		v := strings.Trim(f.Value, "\n")
		switch {
		case strings.Contains(v, "\n"):
			b.WriteString(f.Key + ": |\n")
			for _, l := range strings.Split(v, "\n") {
				if l == "" {
					b.WriteString("\n")
				} else {
					b.WriteString("  " + l + "\n")
				}
			}
		case v != strings.TrimSpace(v) || v == "|" || v == ">":
			b.WriteString(f.Key + ": \"" + v + "\"\n")
		default:
			b.WriteString(f.Key + ": " + v + "\n")
		}
	}
}
