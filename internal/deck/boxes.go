package deck

import (
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// The slide editor shows the content of a slide in boxes, next to each
// other: a box has text, which may have pictures in it, or it is a picture.
// How many boxes there are depends on the layout. A box is a part of the
// slide, except when the layout has a place of its own for the pictures:
// then the text and the pictures of a part have a box each.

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

// Boxes divides the parts of a slide over boxes, and adds empty ones up to
// what the layout has room for. With fixed the slide names its layout. If
// not, the layout follows from the content, and there is always a box to
// add some.
func Boxes(parts []string, room Slots, fixed bool) []Box {
	if fixed {
		// Empty parts that the layout has no room for are not shown.
		for len(parts) > max(1, room.Parts) && strings.TrimSpace(parts[len(parts)-1]) == "" {
			parts = parts[:len(parts)-1]
		}
	}
	var out []Box
	if len(parts) > 1 || len(parts) == 1 && strings.TrimSpace(parts[0]) != "" {
		for i, p := range parts {
			bs := partBoxes(p, room.Pictures)
			bs[0].Break = i > 0
			out = append(out, bs...)
		}
	}
	for Columns(out) < room.Parts {
		out = append(out, Box{Break: len(out) > 0, Pad: true})
	}
	texts, pictures := 0, 0
	for _, b := range out {
		if b.Picture {
			pictures++
		} else {
			texts++
		}
	}
	if texts == 0 && room.Body && (len(out) == 0 || room.Pictures) {
		out = append([]Box{{Pad: true}}, out...)
	}
	if pictures == 0 && room.Pictures {
		out = append(out, Box{Picture: true, Pad: true})
	}
	if len(out) == 0 && !fixed {
		out = []Box{{Pad: true}}
	}
	return out
}

// partBoxes returns the box of a part, or with split one for its text and
// one for its pictures, the one that comes first in the part first.
func partBoxes(part string, split bool) []Box {
	texts, pictures, pictureFirst := splitPictures(part)
	switch {
	case pictures == "":
		return []Box{{Text: part}}
	case texts == "":
		return []Box{{Text: pictures, Picture: true}}
	case !split:
		return []Box{{Text: part}}
	case pictureFirst:
		return []Box{{Text: pictures, Picture: true}, {Text: texts}}
	}
	return []Box{{Text: texts}, {Text: pictures, Picture: true}}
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

func joinText(a, b string) string {
	if strings.TrimSpace(a) == "" {
		return b
	}
	if strings.TrimSpace(b) == "" {
		return a
	}
	return a + "\n\n" + b
}

// Columns is the number of parts the boxes make.
func Columns(boxes []Box) int {
	if len(boxes) == 0 {
		return 0
	}
	n := 1
	for _, b := range boxes[1:] {
		if b.Break {
			n++
		}
	}
	return n
}

// SetColumns adds empty columns, or joins the last ones to the column
// before them.
func SetColumns(boxes []Box, n int) []Box {
	out := append([]Box(nil), boxes...)
	for i := range out {
		out[i].Pad = false
	}
	for Columns(out) < n {
		out = append(out, Box{Break: len(out) > 0})
	}
	for n >= 1 && Columns(out) > n {
		i := len(out) - 1
		for !out[i].Break {
			i--
		}
		out[i].Break = false
		if out[i].Empty() || out[i-1].Empty() || !out[i].Picture && !out[i-1].Picture {
			b := out[i-1]
			if b.Empty() {
				b = out[i]
			} else {
				b.Text = joinText(b.Text, out[i].Text)
			}
			b.Break = out[i-1].Break
			out[i-1] = b
			out = append(out[:i], out[i+1:]...)
		}
	}
	return out
}

// PlacePicture puts pictures, as Markdown, in a box: in the box at if that
// is a picture or is empty, else in one that is empty, first one that is for
// a picture. at is -1 when no box is chosen. It returns the box they are in,
// or -1 when they belong in the text of the box at, which has text.
func PlacePicture(boxes []Box, at int, markdown string, room Slots) ([]Box, int) {
	out := append([]Box(nil), boxes...)
	put := func(i int) ([]Box, int) {
		out[i].Text, out[i].Picture, out[i].Pad = markdown, true, false
		return out, i
	}
	if at >= 0 && out[at].Picture {
		return put(at)
	}
	for i, b := range out {
		if b.Picture && b.Empty() {
			return put(i)
		}
	}
	if at >= 0 && out[at].Empty() {
		return put(at)
	}
	if at >= 0 {
		return out, -1
	}
	for i, b := range out {
		if b.Empty() {
			return put(i)
		}
	}
	out = append(out, Box{Break: room.Parts > 0 && len(out) > 0})
	return put(len(out) - 1)
}

// RemovePicture empties a picture box. It becomes a box for text when it is
// a column of its own.
func RemovePicture(boxes []Box, i int) []Box {
	out := append([]Box(nil), boxes...)
	alone := (i == 0 || out[i].Break) && (i == len(out)-1 || out[i+1].Break)
	if alone {
		out[i] = Box{Break: out[i].Break}
		return out
	}
	if i+1 < len(out) && out[i].Break {
		out[i+1].Break = true
	}
	return append(out[:i], out[i+1:]...)
}
