package render

import (
	"strconv"
	"strings"

	"github.com/maussoft/deck4win/internal/deck"
	"github.com/maussoft/deck4win/internal/theme"
)

// LayoutSlots tells what content a layout has regions for.
func LayoutSlots(th *theme.Theme, name string) deck.Slots {
	var s deck.Slots
	L := th.Resolve(name)
	for _, reg := range L.Regions {
		kind := strings.ToLower(strings.TrimSpace(L.Value(reg.Decls, "content")))
		if m := partContent.FindStringSubmatch(kind); m != nil {
			n, _ := strconv.Atoi(m[1])
			s.Parts = max(s.Parts, n)
		}
		s.Body = s.Body || kind == "body"
		s.Pictures = s.Pictures || kind == "images"
	}
	return s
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
