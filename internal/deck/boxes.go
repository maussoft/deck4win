package deck

import (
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
	Parts    int  // the number of part regions
	Body     bool // a region for all parts together
	Pictures bool // a region for the pictures
}

// Box is a box of the slide editor.
type Box struct {
	Text    string // Markdown
	Picture bool   // only pictures, or room for one
	Break   bool   // it starts a new part
	Pad     bool   // it is there because the layout has room for it
}

// Empty tells whether there is nothing in the box.
func (b Box) Empty() bool { return strings.TrimSpace(b.Text) == "" }

// Boxes divides the parts of a slide over the boxes that the layout has room
// for. Parts it has no room for join the last box, as they do on the slide.
// With fixed the slide names its layout. If not, the layout follows from the
// content, and there is always a box to add some.
func Boxes(parts []string, room Slots, fixed bool) []Box {
	var pictures []string
	pictureFirst := false
	if room.Pictures {
		own := picturesApart(parts)
		var rest []string
		for _, p := range parts {
			texts, pics, first := splitPictures(p)
			if own && texts != "" {
				rest = append(rest, p)
				continue
			}
			if pics != "" {
				pictureFirst = pictureFirst || first && strings.TrimSpace(strings.Join(rest, "")) == ""
				pictures = append(pictures, pics)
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
		b := Box{Text: strings.Join(pictures, "\n\n"), Picture: true, Pad: len(pictures) == 0}
		if pictureFirst && len(out) == 1 && !out[0].Empty() {
			out = []Box{b, out[0]}
		} else {
			out = append(out, b)
		}
	}
	return out
}

// picturesApart tells whether the last of more parts is only pictures, or
// empty. That part is then for the region of the layout for pictures, and
// the pictures in the text of the other parts stay there. Otherwise all
// pictures go to that region.
func picturesApart(parts []string) bool {
	if len(parts) < 2 {
		return false
	}
	texts, _, _ := splitPictures(parts[len(parts)-1])
	return strings.TrimSpace(texts) == ""
}

// PicturesApart is the same for blocks: it returns the pictures for the
// region and the other blocks.
func PicturesApart(blocks []Block) (pictures []*Image, rest []Block) {
	parts := Parts(blocks)
	only := func(p []Block) bool {
		for _, b := range p {
			if _, ok := b.(*Image); !ok {
				return false
			}
		}
		return true
	}
	apart := len(parts) > 1 && only(parts[len(parts)-1])
	if !apart {
		for _, b := range blocks {
			if im, ok := b.(*Image); ok {
				pictures = append(pictures, im)
			} else {
				rest = append(rest, b)
			}
		}
		return pictures, rest
	}
	n := 0
	for i, p := range parts {
		if only(p) && (len(p) > 0 || i == len(parts)-1) {
			for _, b := range p {
				pictures = append(pictures, b.(*Image))
			}
			continue
		}
		if n > 0 {
			rest = append(rest, &Break{})
		}
		rest = append(rest, p...)
		n++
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

// splitPictures takes the paragraphs that are only pictures out of a part.
func splitPictures(part string) (texts, pictures string, pictureFirst bool) {
	src := []byte(part)
	lines := strings.Split(part, "\n")
	isPicture := make([]bool, len(lines))
	r := &reader{src: src, slide: &Slide{}}
	root := md.Parser().Parse(text.NewReader(src))
	var found []string
	for n := root.FirstChild(); n != nil; n = n.NextSibling() {
		p, ok := n.(*ast.Paragraph)
		if !ok || p.Lines().Len() == 0 {
			continue
		}
		imgs := r.imagesOnly(p)
		if len(imgs) == 0 {
			continue
		}
		from := strings.Count(part[:p.Lines().At(0).Start], "\n")
		to := from + p.Lines().Len()
		own := strings.Join(lines[from:to], "\n")
		if len(pictureLinks(own)) != len(imgs) {
			// ![alt][name], with the link somewhere else in the part.
			var b []string
			for _, im := range imgs {
				b = append(b, PictureMarkdown(im.(*Image).Alt, im.(*Image).Src))
			}
			own = strings.Join(b, " ")
		}
		found = append(found, own)
		for i := from; i < to; i++ {
			isPicture[i] = true
		}
	}
	if len(found) == 0 {
		return part, "", false
	}
	var rest []string
	seen := false
	for i, l := range lines {
		if isPicture[i] {
			pictureFirst = pictureFirst || !seen
			rest = append(rest, "") // the paragraphs around it stay apart
			continue
		}
		seen = seen || strings.TrimSpace(l) != ""
		rest = append(rest, l)
	}
	return strings.Join(trimBlank(rest), "\n"), strings.Join(found, "\n\n"), pictureFirst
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

// JoinBoxes makes the parts of a slide of its boxes. Boxes that were only
// there for the layout are left out when nothing is in or after them.
func JoinBoxes(boxes []Box) []string {
	// Next to text with pictures in it, the picture box is the last part.
	var texts, pictures []Box
	for _, b := range boxes {
		if b.Picture {
			pictures = append(pictures, b)
		} else {
			texts = append(texts, b)
		}
	}
	if len(pictures) > 0 && TextHasPictures(texts) {
		last := ""
		for _, b := range pictures {
			last = joinText(last, b.Text)
		}
		return append(JoinBoxes(texts), last)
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
			if _, pictures, _ := splitPictures(b.Text); pictures != "" {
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

// SetColumns makes n parts of what is in the boxes: the content of the
// boxes after that joins the last one, and new parts are empty.
func SetColumns(boxes []Box, n int) []string {
	parts := joinLast(Columns(boxes), n)
	for len(parts) < n {
		parts = append(parts, "")
	}
	return parts
}

// PlacePicture puts pictures, as Markdown, in a box: in the box at when that
// is for pictures. at is -1 when no box is chosen: then it is an empty box
// for pictures, or else the end of the last text. It returns the box they
// are in, or -1 when they belong in the text of the box at: a text box
// stays one.
func PlacePicture(boxes []Box, at int, markdown string) ([]Box, int) {
	out := append([]Box(nil), boxes...)
	if at >= 0 && !out[at].Picture {
		return out, -1
	}
	if at >= 0 {
		out[at].Text, out[at].Pad = markdown, false
		return out, at
	}
	for i, b := range out {
		if b.Picture && b.Empty() {
			out[i].Text, out[i].Pad = markdown, false
			return out, i
		}
	}
	if len(out) == 0 {
		return []Box{{Text: markdown}}, 0
	}
	at = len(out) - 1
	for i, b := range out {
		if !b.Picture {
			at = i
		}
	}
	out[at].Text, out[at].Pad = joinText(out[at].Text, markdown), false
	return out, at
}

// RemovePicture empties a picture box.
func RemovePicture(boxes []Box, i int) []Box {
	out := append([]Box(nil), boxes...)
	out[i].Text, out[i].Pad = "", true
	return out
}
