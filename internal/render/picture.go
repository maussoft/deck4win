package render

import (
	"image/color"
	"math"
	"strings"

	"github.com/maussoft/deck4win/internal/theme"
)

// samplePicture stands for the pictures of a slide.
var samplePicture = &Image{Ref: "sample.svg", Format: "svg", W: 160, H: 90, Data: []byte(
	`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 160 90" width="160" height="90">` +
		`<rect x="0" y="0" width="160" height="90" fill="#a9cdea"/>` +
		`<circle cx="104" cy="24" r="9" fill="#fff3c4"/>` +
		`<path d="M0 90 L0 74 L62 32 L120 90 Z" fill="#5f8f6b"/>` +
		`<path d="M70 90 L112 50 L160 84 L160 90 Z" fill="#47745a"/></svg>`)}

// The bars that stand for text, in thousandths of the slide's width. They
// are thicker than text, to be visible in a picture of 80 pixels.
const (
	pictureTitle = 50
	pictureHead  = 37.5
	pictureLine  = 25
	picturePitch = 62.5
	pictureStep  = 12.5 // a pixel of 80
)

// LayoutPicture is a small picture of a layout, to choose it by: the
// regions of the layout in the colours of the theme, with bars for the
// text and a landscape for the pictures.
func (r *Renderer) LayoutPicture(th *theme.Theme, name string) *Page {
	L := th.Resolve(name)
	c := &ctx{r: r, L: L, scale: 1, page: &Page{Layout: name, Step: map[Item]int{}}}
	c.w, c.h = c.slideLength("width", 1280), c.slideLength("height", 720)
	c.page.W, c.page.H = c.w, c.h
	c.rem = rootStyle.size
	base := c.inherit(rootStyle, L.Slide)
	c.rem = base.size
	c.background(L.Slide, Box{0, 0, c.w, c.h}, 0)

	var images []Box
	for _, reg := range L.Regions {
		if c.regionKind(reg) == "images" {
			images = append(images, c.regionBox(reg.Decls))
		}
	}
	for _, reg := range L.Regions {
		kind := c.regionKind(reg)
		box := c.regionBox(reg.Decls)
		if box.Empty() {
			continue
		}
		st := c.inherit(base, reg.Decls)
		bx := c.box(reg.Decls, st.size, box.W)
		inner := Box{box.X + bx.padding[3], box.Y + bx.padding[0], box.W - bx.padding[1] - bx.padding[3], box.H - bx.padding[0] - bx.padding[2]}
		switch {
		case kind == "title":
			c.background(reg.Decls, box, bx.radius)
			st = c.inherit(st, L.Element(reg.Name, "h2"))
			c.bars(reg, inner, st.align, []bar{{0.7, pictureTitle, st.color}})
		case kind == "body" || partContent.MatchString(kind):
			if covered(box, images) {
				continue // the text would be on top of the picture
			}
			c.background(reg.Decls, box, bx.radius)
			c.textBars(reg, inner, base, st)
		case kind == "images":
			c.background(reg.Decls, box, bx.radius)
			c.page.Items = append(c.page.Items, place(samplePicture, inner, "cover", "center"))
		case strings.HasPrefix(kind, `"`) || strings.HasPrefix(kind, "'"):
			// The footer and the like are too small to see.
		default:
			c.regionItems(reg, base, &content{})
		}
	}
	return c.page
}

func (c *ctx) regionKind(reg *theme.Region) string {
	return strings.ToLower(strings.TrimSpace(c.value(reg.Decls, "content")))
}

// covered tells whether a box is within one of the others.
func covered(b Box, in []Box) bool {
	for _, o := range in {
		if b.X >= o.X && b.Y >= o.Y && b.X+b.W <= o.X+o.W && b.Y+b.H <= o.Y+o.H {
			return true
		}
	}
	return false
}

// bar is a line of text: its part of the width, its height in thousandths
// of the slide's width, and its colour.
type bar struct {
	width, height float64
	color         color.NRGBA
}

// textBars draws the text of a region: a quote when the layout makes
// quotes larger than text, a heading above it when the layout has headings
// of its own in the region, and lines otherwise.
func (c *ctx) textBars(reg *theme.Region, b Box, base, st textStyle) {
	soft := func(col color.NRGBA) color.NRGBA {
		col.A = uint8(int(col.A) * 6 / 10)
		return col
	}
	quote := c.inherit(st, c.L.Element(reg.Name, "blockquote"))
	if quote.size > base.size*1.2 {
		accent := c.inherit(st, c.L.Element(reg.Name, "h2")).color
		line := bar{0.9, pictureHead, soft(quote.color)}
		last := line
		last.width = 0.6
		c.bars(reg, b, quote.align, []bar{line, last})
		c.quoteMark(b, quote, accent)
		return
	}
	var bars []bar
	for _, r := range c.L.Rules() {
		if r.Region == reg.Name && r.Element == "h3" {
			bars = append(bars, bar{0.6, pictureHead, c.inherit(st, c.L.Element(reg.Name, "h3")).color})
			break
		}
	}
	for _, w := range []float64{0.95, 0.8, 0.9, 0.6} {
		bars = append(bars, bar{w, pictureLine, soft(st.color)})
	}
	c.bars(reg, b, st.align, bars)
}

// quoteMark draws a large quote mark above the lines in the middle of a box.
func (c *ctx) quoteMark(b Box, st textStyle, col color.NRGBA) {
	st.italic, st.bold = false, true
	face := c.face(st)
	if face.Font == nil {
		return
	}
	const mark = '\u201c'
	size := c.w * 0.25
	w := face.Font.Advance(mark) * size
	// The mark hangs from the top of the letters, 0.7 above the baseline.
	c.page.Items = append(c.page.Items, &Text{X: b.X + (b.W-w)/2, Y: b.Y + b.H/2 - c.w*0.13 + size*0.7,
		Face: face, Size: size, Color: col, Text: string(mark)})
}

// bars draws lines of text in a box, as many as fit, aligned as the
// region's text is.
func (c *ctx) bars(reg *theme.Region, b Box, align string, bars []bar) {
	u := c.w / 1000
	pitch := picturePitch * u
	n := max(1, min(len(bars), int((b.H+pitch-pictureLine*u)/pitch)))
	bars = bars[:n]
	h := float64(n-1)*pitch + bars[n-1].height*u
	y := b.Y
	switch strings.ToLower(c.value(reg.Decls, "vertical-align")) {
	case "middle", "center":
		y += (b.H - h) / 2
	case "bottom":
		y += b.H - h - pictureStep*u // free of the text below it
	}
	// Whole steps, to be sharp in a small picture.
	step := pictureStep * u
	snap := func(v float64) float64 { return math.Round(v/step) * step }
	for _, r := range bars {
		w := max(step, snap(b.W*r.width))
		x := b.X
		switch align {
		case "center":
			x += (b.W - w) / 2
		case "right":
			x += b.W - w
		}
		c.page.Items = append(c.page.Items, &Rect{X: snap(x), Y: snap(y), W: w, H: r.height * u, Fill: r.color})
		y += pitch
	}
}
