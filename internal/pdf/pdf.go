// Package pdf writes laid out slides as a PDF file, one slide per page,
// with the TrueType fonts embedded (as subsets), the pictures and the
// links. A slide pixel is 0.75 point, so a 1280 by 720 slide is a 960 by
// 540 point page.
package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"strings"

	"github.com/go-pdf/fpdf"
	"github.com/maussoft/deck4win/internal/fonts"
	"github.com/maussoft/deck4win/internal/render"
)

const pt = 0.75 // points per slide pixel

// Write makes a PDF of pages.
func Write(pages []*render.Page, title, author string) ([]byte, error) {
	if len(pages) == 0 {
		return nil, fmt.Errorf("no slides")
	}
	f := fpdf.NewCustom(&fpdf.InitType{UnitStr: "pt", Size: fpdf.SizeType{Wd: pages[0].W * pt, Ht: pages[0].H * pt}})
	f.SetAutoPageBreak(false, 0)
	f.SetMargins(0, 0, 0)
	f.SetCompression(true)
	f.SetCreator("deck4win", true)
	if title != "" {
		f.SetTitle(title, true)
	}
	if author != "" {
		f.SetAuthor(author, true)
	}
	w := &writer{f: f, fonts: map[*fonts.Font]string{}, images: map[imageKey]string{}}
	for _, p := range pages {
		// "P" takes the size as it is; "L" would swap width and height.
		f.AddPageFormat("P", fpdf.SizeType{Wd: p.W * pt, Ht: p.H * pt})
		for _, it := range p.Items {
			w.item(it)
		}
		if err := f.Error(); err != nil {
			return nil, err
		}
	}
	var b bytes.Buffer
	if err := f.Output(&b); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

type imageKey struct {
	img  *render.Image
	w, h int // the size an SVG is rendered at
}

type writer struct {
	f      *fpdf.Fpdf
	fonts  map[*fonts.Font]string
	images map[imageKey]string
}

func (w *writer) font(fn *fonts.Font) (string, bool) {
	if fn == nil {
		return "", false
	}
	if name, ok := w.fonts[fn]; ok {
		return name, name != ""
	}
	name := fmt.Sprintf("F%d", len(w.fonts)+1)
	w.f.AddUTF8FontFromBytes(name, "", fn.Data())
	if w.f.Err() {
		w.f.ClearError() // a font that cannot be embedded: its text is left out
		w.fonts[fn] = ""
		return "", false
	}
	w.fonts[fn] = name
	return name, true
}

func (w *writer) alpha(a uint8) {
	w.f.SetAlpha(float64(a)/255, "Normal")
}

func (w *writer) item(it render.Item) {
	f := w.f
	switch v := it.(type) {
	case *render.Rect:
		if v.Fill.A == 0 {
			return
		}
		f.SetFillColor(int(v.Fill.R), int(v.Fill.G), int(v.Fill.B))
		w.alpha(v.Fill.A)
		if v.Radius > 0 {
			r := min(v.Radius, v.W/2, v.H/2) * pt
			f.RoundedRect(v.X*pt, v.Y*pt, v.W*pt, v.H*pt, r, "1234", "F")
		} else {
			f.Rect(v.X*pt, v.Y*pt, v.W*pt, v.H*pt, "F")
		}
		w.alpha(0xFF)
	case *render.Text:
		name, ok := w.font(v.Face.Font)
		if !ok || strings.TrimSpace(v.Text) == "" {
			return
		}
		size := v.Size * pt
		x, y := v.X*pt, v.Y*pt
		f.SetFont(name, "", size)
		f.SetTextColor(int(v.Color.R), int(v.Color.G), int(v.Color.B))
		w.alpha(v.Color.A)
		if v.Face.SynthItalic {
			f.TransformBegin()
			f.TransformSkew(-11, 0, x, y)
		}
		if v.Face.SynthBold {
			f.SetDrawColor(int(v.Color.R), int(v.Color.G), int(v.Color.B))
			f.SetLineWidth(size * 0.03)
			f.SetTextRenderingMode(2) // fill and stroke
		}
		if v.Spacing != 0 {
			// Letter spacing: each character on its own.
			for _, r := range v.Text {
				f.Text(x, y, string(r))
				x += (v.Face.Font.Advance(r)*v.Size + v.Spacing) * pt
			}
		} else {
			f.Text(x, y, v.Text)
		}
		if v.Face.SynthBold {
			f.SetTextRenderingMode(0)
		}
		if v.Face.SynthItalic {
			f.TransformEnd()
		}
		w.alpha(0xFF)
	case *render.Picture:
		name, typ := w.image(v)
		if name == "" {
			return
		}
		if !v.Clip.Empty() {
			f.ClipRect(v.Clip.X*pt, v.Clip.Y*pt, v.Clip.W*pt, v.Clip.H*pt, false)
		}
		f.ImageOptions(name, v.X*pt, v.Y*pt, v.W*pt, v.H*pt, false, fpdf.ImageOptions{ImageType: typ}, 0, "")
		if !v.Clip.Empty() {
			f.ClipEnd()
		}
	case *render.Link:
		if strings.HasPrefix(v.URL, "#") {
			return
		}
		f.LinkString(v.X*pt, v.Y*pt, v.W*pt, v.H*pt, v.URL)
	}
}

// image registers a picture once. SVG pictures are rendered at twice the
// size they have on the slide; pictures the PDF writer cannot take as they
// are (GIF, 16-bit or interlaced PNG) are converted to plain PNG.
func (w *writer) image(p *render.Picture) (string, string) {
	key := imageKey{img: p.Image}
	if p.Image.Format == "svg" {
		key.w, key.h = int(p.W*2)+1, int(p.H*2)+1
	}
	if name, ok := w.images[key]; ok {
		if name == "" {
			return "", ""
		}
		return name, imageType(p.Image.Format)
	}
	name := fmt.Sprintf("I%d", len(w.images)+1)
	data, typ := p.Image.Data, imageType(p.Image.Format)
	switch {
	case p.Image.Format == "svg":
		data = encode(p.Image.Rasterize(key.w, key.h))
	case typ == "PNG" && (p.Image.Format != "png" || !simplePNG(data)):
		data = encode(p.Image.Decoded())
	}
	if data == nil {
		w.images[key] = ""
		return "", ""
	}
	w.f.RegisterImageOptionsReader(name, fpdf.ImageOptions{ImageType: typ}, bytes.NewReader(data))
	if w.f.Err() {
		w.f.ClearError()
		w.images[key] = ""
		return "", ""
	}
	w.images[key] = name
	return name, typ
}

func imageType(format string) string {
	if format == "jpeg" {
		return "JPG"
	}
	return "PNG"
}

// simplePNG reports whether a PNG has 8 bits per channel, no interlacing
// and no palette.
func simplePNG(data []byte) bool {
	if len(data) < 29 {
		return false
	}
	depth, ctype, interlace := data[24], data[25], data[28]
	return depth == 8 && interlace == 0 && ctype != 3
}

func encode(img image.Image) []byte {
	if img == nil {
		return nil
	}
	rgba := image.NewNRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
	var b bytes.Buffer
	if png.Encode(&b, rgba) != nil {
		return nil
	}
	return b.Bytes()
}
