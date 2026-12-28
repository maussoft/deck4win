package deck

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// The slide editor shows the content of a slide in boxes, next to each
// other. The layout decides which: a box with text for each of its columns,
// where pictures are part of the text, and a box with pictures when it has a
// place of its own for them.

// Slots is what a layout has room for.
type Slots struct {
	Parts        int  // the number of part regions
	Body         bool // a region for all parts together
	Pictures     bool // a region for the pictures
	Max          int  // the most pictures in that region
	PicturesLeft bool // that region is left of the text
}

// Box is a box of the slide editor.
type Box struct {
	Text    string // Markdown
	Picture bool   // for the pictures of the layout, not for text
	Break   bool   // it starts a new part
	Pad     bool   // it is there because the layout has room for it
	first   bool   // the pictures of the layout are before the text
}

// Empty tells whether there is nothing in the box.
func (b Box) Empty() bool { return strings.TrimSpace(b.Text) == "" }

// Boxes divides the parts of a slide over the boxes that the layout has room
// for. Parts it has no room for join the last box, as they do on the slide.
// With fixed the slide names its layout. If not, the layout follows from the
// content, and there is always a box to add some.
func Boxes(parts []string, room Slots, fixed bool) []Box {
	var pictures []string
	before := false
	if room.Pictures {
		// The first pictures of the slide are those of the layout.
		left := room.Max
		var rest []string
		for _, p := range parts {
			texts, pics, n, first := splitPictures(p, left)
			if n > 0 {
				before = before || first && strings.TrimSpace(strings.Join(rest, "")) == ""
				pictures = append(pictures, pics)
				left -= n
				if texts == "" {
					continue
				}
			}
			rest = append(rest, texts)
		}
		parts = rest
	}
	parts = joinLast(parts, max(1, room.Parts))
	var out []Box
	if len(parts) > 1 || len(parts) == 1 && strings.TrimSpace(parts[0]) != "" {
		for i, p := range parts {
			out = append(out, Box{Text: p, Break: i > 0})
		}
	}
	for len(out) < room.Parts {
		out = append(out, Box{Break: len(out) > 0, Pad: true})
	}
	if len(out) == 0 && (room.Body || !fixed) {
		out = []Box{{Pad: true}}
	}
	if room.Pictures {
		b := Box{Text: strings.Join(pictures, "\n\n"), Picture: true, Pad: len(pictures) == 0, first: before}
		if room.PicturesLeft {
			out = append([]Box{b}, out...)
		} else {
			out = append(out, b)
		}
	}
	return out
}

// LayoutPictures takes the first pictures out of blocks, at most n: those
// are for the region of the layout for pictures. The others stay in the
// text.
func LayoutPictures(blocks []Block, n int) (pictures []*Image, rest []Block) {
	for _, b := range blocks {
		if im, ok := b.(*Image); ok && len(pictures) < n {
			pictures = append(pictures, im)
			continue
		}
		rest = append(rest, b)
	}
	return pictures, rest
}

// joinLast joins the parts after the first n to the last of those.
func joinLast(parts []string, n int) []string {
	if len(parts) <= n {
		return parts
	}
	out := append([]string(nil), parts[:n]...)
	for _, p := range parts[n:] {
		out[n-1] = joinText(out[n-1], p)
	}
	return out
}

// splitPictures takes the first most pictures out of a part, of those that
// are a paragraph of their own. It returns how many, and whether they were
// before the text.
func splitPictures(part string, most int) (texts, pictures string, n int, first bool) {
	src := []byte(part)
	lines := strings.Split(part, "\n")
	r := &reader{src: src, slide: &Slide{}}
	root := md.Parser().Parse(text.NewReader(src))
	write := func(imgs []Block) string {
		var b []string
		for _, im := range imgs {
			im := im.(*Image)
			b = append(b, "!["+EscapeText(im.Alt)+"]("+im.Src+im.Title()+")")
		}
		return strings.Join(b, " ")
	}
	var found []string
	for c := root.FirstChild(); c != nil && n < most; c = c.NextSibling() {
		p, ok := c.(*ast.Paragraph)
		if !ok || p.Lines().Len() == 0 {
			continue
		}
		imgs := r.imagesOnly(p)
		if len(imgs) == 0 {
			continue
		}
		from := strings.Count(part[:p.Lines().At(0).Start], "\n")
		to := from + p.Lines().Len()
		own, stay := strings.Join(lines[from:to], "\n"), ""
		if take := most - n; take < len(imgs) {
			own, stay = write(imgs[:take]), write(imgs[take:])
			imgs = imgs[:take]
		} else if len(pictureLinks(own)) != len(imgs) {
			own = write(imgs) // ![alt][name], with the link somewhere else
		}
		if n == 0 {
			first = strings.TrimSpace(strings.Join(lines[:from], "")) == ""
		}
		n += len(imgs)
		found = append(found, own)
		for i := from; i < to; i++ {
			lines[i] = "" // the paragraphs around it stay apart
		}
		lines[from] = stay
	}
	if n == 0 {
		return part, "", 0, false
	}
	return strings.Join(trimBlank(lines), "\n"), strings.Join(found, "\n\n"), n, first
}

func pictureLinks(s string) []*Image {
	var out []*Image
	src := []byte(s)
	r := &reader{src: src, slide: &Slide{}}
	for _, b := range r.blocks(md.Parser().Parse(text.NewReader(src))) {
		if im, ok := b.(*Image); ok {
			out = append(out, im)
		}
	}
	return out
}

// Pictures returns the pictures of a picture box.
func (b Box) Pictures() []*Image {
	if !b.Picture {
		return nil
	}
	return pictureLinks(b.Text)
}

// PictureMarkdown writes a picture; the link has its spaces and parentheses
// escaped already.
func PictureMarkdown(alt, link string) string {
	return "![" + EscapeText(alt) + "](" + link + ")"
}

var (
	pictureHeight = regexp.MustCompile(`\d+(?:[.,]\d+)?`)
	pictureAlign  = regexp.MustCompile(`\b(top|middle)\b`)
	pictureTitle  = regexp.MustCompile(`^\s*(?:\d+(?:[.,]\d+)?\s*lines?)?\s*,?\s*(?:top|middle|bottom)?\s*$`)
)

// DefaultLines is the height of a picture in the text that does not say one.
const DefaultLines = 2

// Style reads the height and the place in the line of a picture from text
// such as "5 lines, middle". They are DefaultLines and the bottom when s
// does not have them.
func (im *Image) Style(s string) {
	s = strings.ToLower(s)
	im.Lines, im.Align = DefaultLines, pictureAlign.FindString(s)
	if n, _ := strconv.ParseFloat(strings.Replace(pictureHeight.FindString(s), ",", ".", 1), 64); n > 0 {
		im.Lines = min(n, 99)
	}
}

// Height writes the height: 1 line, 5 lines.
func (im *Image) Height() string {
	n := im.Lines
	if n <= 0 {
		n = DefaultLines
	}
	if n == 1 {
		return "1 line"
	}
	return strconv.FormatFloat(n, 'f', -1, 64) + " lines"
}

// DefaultHeight tells whether the height is the one of a picture that does
// not say it.
func (im *Image) DefaultHeight() bool { return im.Lines <= 0 || im.Lines == DefaultLines }

// Classes are the names of the height and the place in the line in a theme:
// height-1-line, height-5-lines or height-2-5-lines, and align-top,
// align-middle or align-bottom.
func (im *Image) Classes() []string {
	align := im.Align
	if align == "" {
		align = "bottom"
	}
	return []string{"height-" + strings.NewReplacer(" ", "-", ".", "-").Replace(im.Height()), "align-" + align}
}

// Title writes the style as the title of the picture in the Markdown, with a
// space before it: ![A chart](chart.svg "5 lines, middle"). It is empty for
// the default height at the bottom.
func (im *Image) Title() string {
	var out []string
	if !im.DefaultHeight() {
		out = append(out, im.Height())
	}
	if im.Align != "" {
		out = append(out, im.Align)
	}
	if len(out) == 0 {
		return ""
	}
	return ` "` + strings.Join(out, ", ") + `"`
}

// NewImage is a picture with the style in its title; any other title has no
// meaning.
func NewImage(src, alt, title string) *Image {
	im := &Image{Src: src, Alt: alt}
	if !pictureTitle.MatchString(strings.ToLower(title)) {
		title = ""
	}
	im.Style(title)
	return im
}

// JoinBoxes makes the parts of a slide of its boxes. Boxes that were only
// there for the layout are left out when nothing is in or after them.
func JoinBoxes(boxes []Box) []string {
	var texts []Box
	pictures, before := "", false
	for _, b := range boxes {
		if b.Picture {
			pictures, before = joinText(pictures, b.Text), before || b.first
		} else {
			texts = append(texts, b)
		}
	}
	if len(texts) < len(boxes) {
		// The pictures of the layout go before those in the text.
		parts := JoinBoxes(texts)
		if before || TextHasPictures(texts) {
			parts[0] = joinText(pictures, parts[0])
		} else {
			parts[len(parts)-1] = joinText(parts[len(parts)-1], pictures)
		}
		return parts
	}
	n := len(boxes)
	for n > 0 && boxes[n-1].Pad && boxes[n-1].Empty() {
		n--
	}
	parts := []string{""}
	for i, b := range boxes[:n] {
		if b.Break && i > 0 {
			parts = append(parts, "")
		}
		p := &parts[len(parts)-1]
		*p = joinText(*p, b.Text)
	}
	return parts
}

// TextHasPictures tells whether there are pictures in the text of boxes.
func TextHasPictures(boxes []Box) bool {
	for _, b := range boxes {
		if !b.Picture {
			if _, _, n, _ := splitPictures(b.Text, 1); n > 0 {
				return true
			}
		}
	}
	return false
}

func joinText(a, b string) string {
	if strings.TrimSpace(a) == "" {
		return b
	}
	if strings.TrimSpace(b) == "" {
		return a
	}
	return a + "\n\n" + b
}

// Columns makes a part of every box, without the empty ones at the end.
func Columns(boxes []Box) []string {
	var parts []string
	for _, b := range boxes {
		parts = append(parts, b.Text)
	}
	for len(parts) > 0 && strings.TrimSpace(parts[len(parts)-1]) == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}

// PlacePictures puts pictures, as Markdown, in the picture box at, instead
// of what it has. at is -1 when no box is chosen: then they go to the
// picture box when that is empty. Pictures there is no room for go to the end
// of the last text. It returns the box they are in, or -1 when they belong in
// the text of the box at.
func PlacePictures(boxes []Box, at int, pictures []string, room Slots) ([]Box, int) {
	out := append([]Box(nil), boxes...)
	if at >= 0 && !out[at].Picture {
		return out, -1
	}
	lastText := -1
	for i, b := range out {
		if !b.Picture {
			lastText = i
		} else if at < 0 && b.Empty() {
			at = i
		}
	}
	if at >= 0 {
		n := min(len(pictures), max(1, room.Max))
		out[at].Text, out[at].Pad = strings.Join(pictures[:n], " "), false
		pictures = pictures[n:]
	}
	if len(pictures) == 0 {
		return out, at
	}
	if lastText < 0 {
		out = append(out, Box{})
		lastText = len(out) - 1
	}
	out[lastText].Text = joinText(out[lastText].Text, strings.Join(pictures, " "))
	out[lastText].Pad = false
	if at < 0 {
		at = lastText
	}
	return out, at
}

// RemovePicture empties a picture box.
func RemovePicture(boxes []Box, i int) []Box {
	out := append([]Box(nil), boxes...)
	out[i].Text, out[i].Pad = "", true
	return out
}
