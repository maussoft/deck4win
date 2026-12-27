package doc

import (
	"bytes"
	"crypto/sha256"
	"image"
	"image/color"
	"image/draw"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
)

// Part converts a text column of a slide between Markdown and RTF. A picture
// goes into the RTF small, as a metafile: every text box takes that, but none
// keeps the file or its name. So every picture gets a size in pixels of its
// own, by which it is known when the RTF comes back. Another picture, that was
// pasted with text, is saved in the folder of the deck (or embedded, when the
// deck has no folder yet).
type Part struct {
	Dir   string
	Embed bool // the deck has no file yet: new pictures are embedded
	sizes map[image.Point]source
	known map[source]*Image // small, as in the RTF
	small map[image.Point]*image.RGBA
}

// source is where a picture came from, with its description.
type source struct {
	link, alt string
	sum       [32]byte // of the content of the file
}

// The largest size of a picture in the text box, in pixels.
const thumbW, thumbH = 240, 135

// RTF reads Markdown and writes it as an RTF document.
func (p *Part) RTF(markdown string) []byte {
	d := readMarkdown([]byte(markdown), p.Dir, true)
	if p.sizes == nil {
		p.sizes = map[image.Point]source{}
		p.known = map[source]*Image{}
		p.small = map[image.Point]*image.RGBA{}
	}
	walkRuns(d.Blocks, func(r *Run) {
		if r.Image != nil {
			r.Image = p.shrink(r.Image)
		}
	})
	return WriteRTF(d)
}

// shrink makes the picture for the text box; it is grey when there is no
// picture to show.
func (p *Part) shrink(im *Image) *Image {
	src := source{im.Src, im.Alt, sha256.Sum256(im.Data)}
	if have := p.known[src]; have != nil {
		return have
	}
	full, _, err := image.Decode(bytes.NewReader(im.Data))
	if err != nil {
		full = image.NewUniform(color.Gray{0xD0})
	}
	w, h := thumbW/2, thumbH/2
	if err == nil {
		b := full.Bounds()
		s := min(1, thumbW/float64(b.Dx()), thumbH/float64(b.Dy()))
		w, h = max(8, int(float64(b.Dx())*s)), max(8, int(float64(b.Dy())*s))
	}
	for {
		if _, used := p.sizes[image.Pt(w, h)]; !used {
			break
		}
		w++
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	if err != nil {
		draw.Draw(dst, dst.Bounds(), full, image.Point{}, draw.Src)
	} else {
		xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), full, full.Bounds(), xdraw.Over, nil)
	}
	out := &Image{Data: wmf(dst), Format: "wmf", Width: float64(w) * 0.75, Height: float64(h) * 0.75, Src: im.Src, Alt: im.Alt}
	p.sizes[image.Pt(w, h)] = src
	p.known[src] = out
	p.small[image.Pt(w, h)] = dst
	return out
}

// Small returns the picture of w by h pixels in the text box, or nil.
func (p *Part) Small(w, h int) *image.RGBA { return p.small[image.Pt(w, h)] }

// same tells whether a picture that came back is the one of its size, and
// not another one that was pasted. The text box may have drawn it again, so
// the colours can be a little off.
func same(a, b image.Image) bool {
	r := a.Bounds()
	if r.Size() != b.Bounds().Size() {
		return false
	}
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
	return d <= 8*3*r.Dx()*r.Dy()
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
	save := func(img *Image) (string, error) {
		if got, _, err := image.Decode(bytes.NewReader(img.Data)); err == nil {
			size := got.Bounds().Size()
			if src, ok := p.sizes[size]; ok && same(got, p.small[size]) {
				img.Alt = src.alt
				return src.link, nil
			}
		}
		return saveNew(img)
	}
	d.Blocks = ownParagraphs(d.Blocks)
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

// ownParagraphs gives the pictures in the text paragraphs of their own: a
// slide shows those, and of a picture within a line only the description.
func ownParagraphs(blocks []Block) []Block {
	var out []Block
	for _, b := range blocks {
		p, ok := b.(*Paragraph)
		if !ok || p.List != nil || p.Heading > 0 || p.Quote || p.Code || p.Rule || !hasImage(p) {
			out = append(out, b)
			continue
		}
		var runs []Run
		picture := false
		flush := func() {
			for len(runs) > 0 && runs[0].Image == nil && strings.TrimSpace(runs[0].Text) == "" {
				runs = runs[1:]
			}
			if len(runs) > 0 {
				q := *p
				q.Runs = append([]Run(nil), runs...)
				if first := &q.Runs[0]; first.Image == nil {
					first.Text = strings.TrimLeft(first.Text, " \n")
				}
				if last := &q.Runs[len(q.Runs)-1]; last.Image == nil {
					last.Text = strings.TrimRight(last.Text, " \n")
				}
				out = append(out, &q)
			}
			runs = nil
		}
		for _, r := range p.Runs {
			blank := r.Image == nil && strings.TrimSpace(r.Text) == ""
			if is := r.Image != nil; is != picture && !blank {
				flush()
				picture = is
			}
			runs = append(runs, r)
		}
		flush()
	}
	return out
}
