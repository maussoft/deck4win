package doc

import (
	"bytes"
	"crypto/sha256"
	"image"
	"image/color"
	"image/draw"
	"path/filepath"
	"strings"

	"github.com/maussoft/deck4win/internal/deck"
	xdraw "golang.org/x/image/draw"
)

// Part converts a text column of a slide between Markdown and RTF. A picture
// goes into the RTF small, as a metafile: every text box takes that, but none
// keeps the file, its name or how high it is on the slide. So every picture
// gets a size in pixels of its own, by which it is known when the RTF comes
// back. Another picture, that was pasted with text, is saved in the folder of
// the deck (or embedded, when the deck has no folder yet).
type Part struct {
	Dir   string
	Embed bool // the deck has no file yet: new pictures are embedded
	sizes map[image.Point]*small
	known map[source]*small
	// Raised tells whether the last RTF that Markdown read had text above or
	// below its line. Slides have none; the text box shows the place of a
	// picture with it.
	Raised bool
}

// Picture is a picture in the text.
type Picture struct {
	deck.Image
	Link string // that the picture is of, mostly none
}

// source is a picture as the text box has it: another height is another one.
type source struct {
	Picture
	sum [32]byte // of the content of the file
}

type small struct {
	src    source
	pixels *image.RGBA
	image  *Image // as in the RTF
}

// Sizes in the text box, in pixels at 96 dpi: of a line, and the largest of a
// picture. The bitmaps have SmallScale times as many, for sharper screens.
const (
	smallLine        = 18
	smallW, smallH   = 240, 180
	SmallScale       = 2
	pointsPerPixel   = 0.75
	mostColourChange = 24 // of 255, on average
)

// RTF reads Markdown and writes it as an RTF document.
func (p *Part) RTF(markdown string) []byte {
	d := readMarkdown([]byte(markdown), p.Dir, true)
	walkRuns(d.Blocks, func(r *Run) {
		if r.Image != nil {
			im := r.Image.Style
			im.Src, im.Alt = r.Image.Src, r.Image.Alt
			r.Image, r.Link = p.shrink(Picture{im, r.Link}).image, ""
		}
	})
	return WriteRTF(d)
}

// PictureRTF writes only a picture, to put it in a line of text.
func (p *Part) PictureRTF(pic Picture) []byte {
	w := &rtfWriter{}
	w.font(DefaultFont)
	var body bytes.Buffer
	w.image(&body, p.shrink(pic).image)
	return w.document(body.Bytes())
}

// Picture returns the picture in an RTF document that has nothing else, or
// nil.
func (p *Part) Picture(rtf []byte) *Picture {
	d, err := ReadRTF(rtf)
	if err != nil {
		return nil
	}
	var found *Picture
	other := false
	walkRuns(d.Blocks, func(r *Run) {
		if s := p.recognize(r.Image); s != nil && found == nil {
			pic := s.src.Picture
			found = &pic
		} else if r.Image != nil || strings.TrimSpace(r.Text) != "" {
			other = true
		}
	})
	if other {
		return nil
	}
	return found
}

// shrink makes the picture for the text box; it is grey when there is no
// picture to show.
func (p *Part) shrink(pic Picture) *small {
	if p.sizes == nil {
		p.sizes, p.known = map[image.Point]*small{}, map[source]*small{}
	}
	src := source{Picture: pic}
	var full image.Image
	if im := (&mdReader{base: p.Dir}).image(pic.Src); im != nil {
		src.sum = sha256.Sum256(im.Data)
		if have := p.known[src]; have != nil {
			return have
		}
		full, _, _ = image.Decode(bytes.NewReader(im.Data))
	} else if have := p.known[src]; have != nil {
		return have
	}
	fw, fh := 4.0, 3.0
	if full != nil {
		fw, fh = float64(full.Bounds().Dx()), float64(full.Bounds().Dy())
	}
	lines := pic.Lines
	if lines <= 0 {
		lines = deck.DefaultLines
	}
	h := min(lines*smallLine, smallH, smallW*fh/fw)
	size := image.Pt(max(8, int(h*fw/fh*SmallScale)), max(8, int(h*SmallScale)))
	for p.sizes[size] != nil {
		size.X++
	}
	s := &small{src: src, pixels: image.NewRGBA(image.Rectangle{Max: size})}
	if full == nil {
		draw.Draw(s.pixels, s.pixels.Bounds(), image.NewUniform(color.Gray{0xD0}), image.Point{}, draw.Src)
	} else {
		draw.Draw(s.pixels, s.pixels.Bounds(), image.White, image.Point{}, draw.Src)
		xdraw.CatmullRom.Scale(s.pixels, s.pixels.Bounds(), full, full.Bounds(), xdraw.Over, nil)
	}
	s.image = &Image{Data: wmf(s.pixels), Format: "wmf",
		Width: float64(size.X) * pointsPerPixel / SmallScale, Height: float64(size.Y) * pointsPerPixel / SmallScale}
	p.sizes[size], p.known[src] = s, s
	return s
}

// Small returns the bitmap of w by h pixels in the text box, or nil.
func (p *Part) Small(w, h int) *image.RGBA {
	if s := p.sizes[image.Pt(w, h)]; s != nil {
		return s.pixels
	}
	return nil
}

// Align returns the place in the line of the picture of w by h pixels in the
// text box: top, middle or "" for the bottom.
func (p *Part) Align(w, h int) string {
	if s := p.sizes[image.Pt(w, h)]; s != nil {
		return s.src.Align
	}
	return ""
}

// recognize finds the picture that a picture in the RTF is, or nil when it is
// another one.
func (p *Part) recognize(im *Image) *small {
	if im == nil || im.Data == nil {
		return nil
	}
	got, _, err := image.Decode(bytes.NewReader(im.Data))
	if err != nil {
		return nil
	}
	if s := p.sizes[got.Bounds().Size()]; s != nil && same(got, s.pixels) {
		return s
	}
	return nil
}

// same tells whether a picture that came back is the one of its size, and
// not another one that was pasted. The text box may have drawn it again, so
// the colours can be a little off.
func same(a, b image.Image) bool {
	r := a.Bounds()
	d, o := 0, b.Bounds().Min.Sub(r.Min)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			r1, g1, b1, _ := a.At(x, y).RGBA()
			r2, g2, b2, _ := b.At(x+o.X, y+o.Y).RGBA()
			for _, v := range []int{int(r1) - int(r2), int(g1) - int(g2), int(b1) - int(b2)} {
				d += max(v, -v) >> 8
			}
		}
	}
	return d <= mostColourChange*3*r.Dx()*r.Dy()
}

// Markdown reads an RTF document and writes it as Markdown.
func (p *Part) Markdown(rtf []byte) (string, error) {
	d, err := ReadRTF(rtf)
	if err != nil {
		return "", err
	}
	var saveNew ImageSaver = DataImageSaver
	if p.Dir != "" && !p.Embed {
		saveNew = FileImageSaver(filepath.Join(p.Dir, "picture.md"))
	}
	p.Raised = false
	walkRuns(d.Blocks, func(r *Run) {
		p.Raised = p.Raised || r.Super || r.Sub
		r.Super, r.Sub = false, false
		if s := p.recognize(r.Image); s != nil {
			r.Image = &Image{Src: s.src.Src, Alt: s.src.Alt, Style: s.src.Image}
			r.Link = s.src.Link
		}
	})
	save := func(img *Image) (string, error) {
		if img.Data == nil {
			return img.Src, nil // one that is known
		}
		return saveNew(img)
	}
	md, err := WriteMarkdownPart(d, save)
	return strings.TrimRight(string(md), "\n"), err
}

func walkRuns(blocks []Block, f func(*Run)) {
	for _, b := range blocks {
		switch v := b.(type) {
		case *Paragraph:
			for i := range v.Runs {
				f(&v.Runs[i])
			}
		case *Table:
			for _, row := range v.Rows {
				for _, c := range row.Cells {
					walkRuns(c.Blocks, f)
				}
			}
		}
	}
}
