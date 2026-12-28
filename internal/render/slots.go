package render

import (
	"math"
	"strconv"
	"strings"

	"github.com/maussoft/deck4win/internal/deck"
	"github.com/maussoft/deck4win/internal/theme"
)

// LayoutSlots tells what content a layout with styles has regions for.
func LayoutSlots(th *theme.Theme, name string, styles ...string) deck.Slots {
	var s deck.Slots
	L := th.Resolve(name, styles...)
	picturesAt, textAt := 0.0, math.Inf(1)
	for _, reg := range L.Regions {
		kind := strings.ToLower(strings.TrimSpace(L.Value(reg.Decls, "content")))
		if m := partContent.FindStringSubmatch(kind); m != nil {
			n, _ := strconv.Atoi(m[1])
			s.Parts = max(s.Parts, n)
		}
		s.Body = s.Body || kind == "body"
		if kind == "images" {
			s.Pictures, s.Max = true, maxImages(L)
			picturesAt = leftOf(L, reg)
		} else if kind == "body" || s.Parts > 0 {
			textAt = min(textAt, leftOf(L, reg))
		}
	}
	// A picture that covers the slide is not beside the text.
	s.PicturesLeft = s.Pictures && picturesAt < textAt && textAt >= 300
	return s
}

// leftOf is where a region starts, in pixels.
func leftOf(L *theme.Layout, reg *theme.Region) float64 {
	x, _ := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(L.Value(reg.Decls, "left")), "px"), 64)
	return x
}

// maxImages is the most pictures a layout has in its region for them
// (max-images: 2). The first ones of the slide go there.
func maxImages(L *theme.Layout) int {
	if n, err := strconv.Atoi(strings.TrimSpace(L.Value(L.Slide, "max-images"))); err == nil && n > 0 {
		return n
	}
	return 1
}

// PictureRow is a page of w by h with pictures of a deck next to each
// other, as large as fits, and a warning when one cannot be read. dir is the
// folder of the deck.
func (r *Renderer) PictureRow(imgs []*deck.Image, dir string, w, h float64) (*Page, string) {
	c := &ctx{r: r, dir: dir, scale: 1, page: &Page{W: w, H: h}}
	if len(imgs) == 0 || w <= 0 || h <= 0 {
		return c.page, ""
	}
	const gap = 8.0
	each := (w - gap*float64(len(imgs)-1)) / float64(len(imgs))
	for i, im := range imgs {
		b := Box{X: float64(i) * (each + gap), W: each, H: h}
		if b.Empty() {
			break
		}
		if p := c.picture(im.Src); p != nil {
			c.page.Items = append(c.page.Items, place(p, b, "contain", "center"))
		} else {
			c.page.Items = append(c.page.Items, c.placeholder(b, "", textStyle{})...)
		}
	}
	return c.page, strings.Join(c.page.Warnings, "\n")
}
