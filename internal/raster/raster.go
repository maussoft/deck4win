// Package raster draws laid out slides (render.Page) into images: for the
// preview and the presentation on screen, and for PNG export. Text is
// drawn from the outlines of the same TrueType fonts the layout measured,
// so it lands where the layout put it.
package raster

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"sync"

	"github.com/maussoft/deck4win/internal/fonts"
	"github.com/maussoft/deck4win/internal/render"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// Draw renders a page at scale (1 is the slide's own size in pixels).
func Draw(p *render.Page, scale float64) *image.RGBA {
	w := max(1, int(math.Round(p.W*scale)))
	h := max(1, int(math.Round(p.H*scale)))
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	DrawOn(img, p, scale, 0, 0)
	return img
}

// DrawOn renders a page on an image, at scale, with its top left corner at
// (ox, oy).
func DrawOn(dst *image.RGBA, p *render.Page, scale float64, ox, oy int) {
	sub := dst.SubImage(image.Rect(ox, oy, ox+int(math.Round(p.W*scale)), oy+int(math.Round(p.H*scale)))).(*image.RGBA)
	d := &drawer{dst: sub, s: scale, ox: float64(ox), oy: float64(oy)}
	for _, it := range p.Items {
		switch v := it.(type) {
		case *render.Rect:
			d.rect(v)
		case *render.Text:
			d.text(v)
		case *render.Picture:
			d.picture(v)
		}
	}
}

type drawer struct {
	dst    *image.RGBA
	s      float64
	ox, oy float64
}

func (d *drawer) x(v float64) float32 { return float32(d.ox + v*d.s) }
func (d *drawer) y(v float64) float32 { return float32(d.oy + v*d.s) }

func (d *drawer) rect(r *render.Rect) {
	if r.Fill.A == 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	b := d.dst.Bounds()
	x0, y0 := d.x(r.X), d.y(r.Y)
	x1, y1 := d.x(r.X+r.W), d.y(r.Y+r.H)
	if r.Radius <= 0 {
		// Plain boxes on whole pixels are filled directly; they are most of
		// the boxes (backgrounds, underlines are thin and go through the
		// rasterizer for their antialiasing).
		if isWhole(x0) && isWhole(y0) && isWhole(x1) && isWhole(y1) {
			rc := image.Rect(int(x0), int(y0), int(x1), int(y1)).Intersect(b)
			draw.Draw(d.dst, rc, image.NewUniform(r.Fill), image.Point{}, draw.Over)
			return
		}
	}
	minX, minY := int(math.Floor(float64(x0))), int(math.Floor(float64(y0)))
	maxX, maxY := int(math.Ceil(float64(x1))), int(math.Ceil(float64(y1)))
	area := image.Rect(minX, minY, maxX, maxY).Intersect(b)
	if area.Empty() {
		return
	}
	z := vector.NewRasterizer(maxX-minX, maxY-minY)
	fx, fy := float32(minX), float32(minY)
	rad := float32(math.Min(r.Radius*d.s, math.Min(float64(x1-x0), float64(y1-y0))/2))
	ax0, ay0, ax1, ay1 := x0-fx, y0-fy, x1-fx, y1-fy
	if rad <= 0 {
		z.MoveTo(ax0, ay0)
		z.LineTo(ax1, ay0)
		z.LineTo(ax1, ay1)
		z.LineTo(ax0, ay1)
	} else {
		z.MoveTo(ax0+rad, ay0)
		z.LineTo(ax1-rad, ay0)
		z.QuadTo(ax1, ay0, ax1, ay0+rad)
		z.LineTo(ax1, ay1-rad)
		z.QuadTo(ax1, ay1, ax1-rad, ay1)
		z.LineTo(ax0+rad, ay1)
		z.QuadTo(ax0, ay1, ax0, ay1-rad)
		z.LineTo(ax0, ay0+rad)
		z.QuadTo(ax0, ay0, ax0+rad, ay0)
	}
	z.ClosePath()
	mask := image.NewAlpha(image.Rect(0, 0, maxX-minX, maxY-minY))
	z.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})
	draw.DrawMask(d.dst, area, image.NewUniform(r.Fill), image.Point{}, mask, area.Min.Sub(image.Pt(minX, minY)), draw.Over)
}

func isWhole(v float32) bool { return v == float32(math.Round(float64(v))) }

func (d *drawer) picture(p *render.Picture) {
	rc := image.Rect(int(math.Round(float64(d.x(p.X)))), int(math.Round(float64(d.y(p.Y)))),
		int(math.Round(float64(d.x(p.X+p.W)))), int(math.Round(float64(d.y(p.Y+p.H)))))
	if rc.Empty() {
		return
	}
	dst := d.dst
	if !p.Clip.Empty() {
		clip := image.Rect(int(math.Round(float64(d.x(p.Clip.X)))), int(math.Round(float64(d.y(p.Clip.Y)))),
			int(math.Round(float64(d.x(p.Clip.X+p.Clip.W)))), int(math.Round(float64(d.y(p.Clip.Y+p.Clip.H)))))
		dst = dst.SubImage(clip.Intersect(dst.Bounds())).(*image.RGBA)
	}
	if rc.Intersect(dst.Bounds()).Empty() {
		return
	}
	src := p.Image.Rasterize(rc.Dx(), rc.Dy())
	if src == nil {
		return
	}
	if src.Bounds().Dx() == rc.Dx() && src.Bounds().Dy() == rc.Dy() {
		draw.Draw(dst, rc, src, src.Bounds().Min, draw.Over)
		return
	}
	xdraw.BiLinear.Scale(dst, rc, src, src.Bounds(), draw.Over, nil)
}

// ---- text ----

var (
	sfntMu    sync.Mutex
	sfntFonts = map[*fonts.Font]*sfnt.Font{}
)

func outline(f *fonts.Font) *sfnt.Font {
	sfntMu.Lock()
	defer sfntMu.Unlock()
	if s, ok := sfntFonts[f]; ok {
		return s
	}
	s, err := sfnt.Parse(f.Data())
	if err != nil {
		s = nil
	}
	sfntFonts[f] = s
	return s
}

type glyphKey struct {
	font   *fonts.Font
	glyph  uint16
	size   int32 // 1/64 pixel
	sub    uint8 // the quarter pixel the glyph starts at
	italic bool
}

type glyphMask struct {
	mask   *image.Alpha
	dx, dy int // of the mask's corner from the pen
}

var (
	glyphMu    sync.Mutex
	glyphCache = map[glyphKey]*glyphMask{}
)

func glyph(k glyphKey) *glyphMask {
	glyphMu.Lock()
	if g, ok := glyphCache[k]; ok {
		glyphMu.Unlock()
		return g
	}
	glyphMu.Unlock()
	g := rasterGlyph(k)
	glyphMu.Lock()
	if len(glyphCache) > 20000 {
		glyphCache = map[glyphKey]*glyphMask{}
	}
	glyphCache[k] = g
	glyphMu.Unlock()
	return g
}

func rasterGlyph(k glyphKey) *glyphMask {
	sf := outline(k.font)
	if sf == nil {
		return nil
	}
	var buf sfnt.Buffer
	segs, err := sf.LoadGlyph(&buf, sfnt.GlyphIndex(k.glyph), fixed.Int26_6(k.size), nil)
	if err != nil || len(segs) == 0 {
		return nil
	}
	sub := float32(k.sub) / 4
	pt := func(p fixed.Point26_6) (float32, float32) {
		x, y := float32(p.X)/64, float32(p.Y)/64
		if k.italic {
			x -= y * 0.2
		}
		return x + sub, y
	}
	minX, minY := float32(math.MaxFloat32), float32(math.MaxFloat32)
	maxX, maxY := float32(-math.MaxFloat32), float32(-math.MaxFloat32)
	for _, s := range segs {
		n := 1
		switch s.Op {
		case sfnt.SegmentOpQuadTo:
			n = 2
		case sfnt.SegmentOpCubeTo:
			n = 3
		}
		for i := 0; i < n; i++ {
			x, y := pt(s.Args[i])
			minX, minY = min(minX, x), min(minY, y)
			maxX, maxY = max(maxX, x), max(maxY, y)
		}
	}
	x0, y0 := int(math.Floor(float64(minX))), int(math.Floor(float64(minY)))
	x1, y1 := int(math.Ceil(float64(maxX))), int(math.Ceil(float64(maxY)))
	w, h := x1-x0, y1-y0
	if w <= 0 || h <= 0 || w > 4096 || h > 4096 {
		return nil
	}
	z := vector.NewRasterizer(w, h)
	off := func(p fixed.Point26_6) (float32, float32) {
		x, y := pt(p)
		return x - float32(x0), y - float32(y0)
	}
	for _, s := range segs {
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			z.MoveTo(off(s.Args[0]))
		case sfnt.SegmentOpLineTo:
			z.LineTo(off(s.Args[0]))
		case sfnt.SegmentOpQuadTo:
			ax, ay := off(s.Args[0])
			bx, by := off(s.Args[1])
			z.QuadTo(ax, ay, bx, by)
		case sfnt.SegmentOpCubeTo:
			ax, ay := off(s.Args[0])
			bx, by := off(s.Args[1])
			cx, cy := off(s.Args[2])
			z.CubeTo(ax, ay, bx, by, cx, cy)
		}
	}
	mask := image.NewAlpha(image.Rect(0, 0, w, h))
	z.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})
	return &glyphMask{mask: mask, dx: x0, dy: y0}
}

func (d *drawer) text(t *render.Text) {
	f := t.Face.Font
	if f == nil || t.Color.A == 0 {
		return
	}
	size := t.Size * d.s
	if size < 1 {
		return
	}
	src := image.NewUniform(t.Color)
	pen := float64(d.x(t.X))
	base := int(math.Round(float64(d.y(t.Y))))
	bold := 0
	if t.Face.SynthBold {
		bold = max(1, int(math.Round(size*0.04)))
	}
	b := d.dst.Bounds()
	for _, r := range t.Text {
		gi := f.GlyphIndex(r)
		adv := f.Advance(r)*t.Size*d.s + t.Spacing*d.s
		if r != ' ' && gi != 0 {
			ix := math.Floor(pen)
			sub := uint8(math.Floor((pen - ix) * 4))
			g := glyph(glyphKey{font: f, glyph: gi, size: int32(math.Round(size * 64)), sub: sub, italic: t.Face.SynthItalic})
			if g != nil {
				for k := 0; k <= bold; k++ {
					at := image.Pt(int(ix)+g.dx+k, base+g.dy)
					rc := image.Rectangle{Min: at, Max: at.Add(g.mask.Rect.Size())}
					if !rc.Overlaps(b) {
						continue
					}
					draw.DrawMask(d.dst, rc, src, image.Point{}, g.mask, image.Point{}, draw.Over)
				}
			}
		}
		pen += adv
	}
}

// Opaque reports whether a colour hides what is under it.
func Opaque(c color.NRGBA) bool { return c.A == 0xFF }
