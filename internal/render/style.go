package render

import (
	"image/color"
	"strconv"
	"strings"

	"github.com/maussoft/deck4win/internal/fonts"
	"github.com/maussoft/deck4win/internal/theme"
)

// textStyle is the computed style of text: what is inherited from the
// slide to the region to the element to the inline element.
type textStyle struct {
	families   string // a font-family list, joined with commas
	size       float64
	bold       bool
	italic     bool
	color      color.NRGBA
	lineHeight float64 // times the size
	align      string  // left, center, right
	transform  string  // uppercase, lowercase, capitalize
	underline  bool
	strike     bool
	background color.NRGBA // of inline code
	spacing    float64     // letter-spacing, px
}

// boxStyle is what an element does not inherit: its box.
type boxStyle struct {
	marginTop, marginBottom float64
	padding                 [4]float64 // top, right, bottom, left
	background              color.NRGBA
	borderLeft              float64
	borderLeftColor         color.NRGBA
	borderBottom            float64
	borderBottomColor       color.NRGBA
	radius                  float64
	marker                  string // list-style-type of ul and ol
	width                   string // of tables
}

// length reads a length inside a region: absolute lengths grow and shrink
// with the region's fitting scale, em and % follow what they are relative
// to.
func (c *ctx) length(v string, em, pct float64) (float64, bool) {
	v = strings.TrimSpace(v)
	x, ok := theme.Length(v, theme.LengthBase{Pct: pct, Em: em, Rem: c.rem, W: c.w, H: c.h})
	if !ok {
		return 0, false
	}
	if !strings.HasSuffix(v, "em") || strings.HasSuffix(v, "rem") {
		if !strings.HasSuffix(v, "%") {
			x *= c.scale
		}
	}
	return x, true
}

func (c *ctx) value(d theme.Decls, prop string) string { return c.L.Value(d, prop) }

// inherit applies the text properties of declarations to a style.
func (c *ctx) inherit(st textStyle, d theme.Decls) textStyle {
	if v := c.value(d, "font-family"); v != "" {
		st.families = strings.Join(theme.Families(v), ",")
	}
	if v := c.value(d, "font-size"); v != "" {
		if x, ok := c.length(v, st.size, st.size); ok && x > 0 {
			st.size = x
		}
	}
	if v := strings.ToLower(c.value(d, "font-weight")); v != "" {
		switch v {
		case "bold", "bolder":
			st.bold = true
		case "normal", "lighter":
			st.bold = false
		default:
			if n, err := strconv.Atoi(v); err == nil {
				st.bold = n >= 600
			}
		}
	}
	if v := strings.ToLower(c.value(d, "font-style")); v != "" {
		st.italic = v == "italic" || v == "oblique"
	}
	if v := c.value(d, "font"); v != "" {
		c.fontShorthand(&st, v)
	}
	if v := c.value(d, "color"); v != "" {
		if col, ok := theme.Color(v); ok {
			st.color = col
		}
	}
	if v := c.value(d, "line-height"); v != "" {
		if x, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			st.lineHeight = x
		} else if x, ok := c.length(v, st.size, st.size); ok && st.size > 0 {
			st.lineHeight = x / st.size
		}
	}
	if v := strings.ToLower(c.value(d, "text-align")); v != "" {
		switch v {
		case "center", "right", "left":
			st.align = v
		case "start", "justify":
			st.align = "left"
		case "end":
			st.align = "right"
		}
	}
	if v := strings.ToLower(c.value(d, "text-transform")); v != "" {
		st.transform = v
	}
	if v := strings.ToLower(c.value(d, "text-decoration")); v != "" {
		st.underline = strings.Contains(v, "underline")
		st.strike = strings.Contains(v, "line-through")
	}
	if v := c.value(d, "letter-spacing"); v != "" {
		if x, ok := c.length(v, st.size, st.size); ok {
			st.spacing = x
		} else if v == "normal" {
			st.spacing = 0
		}
	}
	return st
}

// fontShorthand reads "font: [italic] [bold] size[/line-height] family".
func (c *ctx) fontShorthand(st *textStyle, v string) {
	f := theme.Fields(v)
	for i, s := range f {
		ls := strings.ToLower(s)
		switch {
		case ls == "italic" || ls == "oblique":
			st.italic = true
		case ls == "bold" || ls == "600" || ls == "700" || ls == "800" || ls == "900":
			st.bold = true
		case ls == "normal":
		default:
			size, lh, _ := strings.Cut(s, "/")
			if x, ok := c.length(size, st.size, st.size); ok && x > 0 {
				st.size = x
				if lh != "" {
					if n, err := strconv.ParseFloat(lh, 64); err == nil {
						st.lineHeight = n
					}
				}
				if fam := strings.Join(f[i+1:], " "); fam != "" {
					st.families = strings.Join(theme.Families(fam), ",")
				}
				return
			}
		}
	}
}

// box reads the box of an element whose font size is em.
func (c *ctx) box(d theme.Decls, em, width float64) boxStyle {
	var b boxStyle
	if v := c.value(d, "margin-top"); v != "" {
		b.marginTop, _ = c.length(v, em, width)
	}
	if v := c.value(d, "margin-bottom"); v != "" {
		b.marginBottom, _ = c.length(v, em, width)
	}
	if v := c.value(d, "margin"); v != "" {
		if m, ok := c.box4(v, em, width); ok {
			b.marginTop, b.marginBottom = m[0], m[2]
		}
	}
	if v := c.value(d, "padding"); v != "" {
		b.padding, _ = c.box4(v, em, width)
	}
	for i, side := range []string{"top", "right", "bottom", "left"} {
		if v := c.value(d, "padding-"+side); v != "" {
			b.padding[i], _ = c.length(v, em, width)
		}
	}
	b.background = c.colorOf(d, "background")
	if bc := c.value(d, "background-color"); bc != "" {
		b.background, _ = theme.Color(bc)
	}
	b.borderLeft, b.borderLeftColor = c.border(d, "border-left", em)
	b.borderBottom, b.borderBottomColor = c.border(d, "border-bottom", em)
	if v := c.value(d, "border-radius"); v != "" {
		b.radius, _ = c.length(v, em, width)
	}
	b.marker = c.value(d, "list-style-type")
	if b.marker == "" {
		b.marker = c.value(d, "list-style")
	}
	b.width = c.value(d, "width")
	return b
}

func (c *ctx) box4(v string, em, width float64) ([4]float64, bool) {
	var vals []float64
	for _, s := range strings.Fields(v) {
		x, ok := c.length(s, em, width)
		if !ok {
			return [4]float64{}, false
		}
		vals = append(vals, x)
	}
	switch len(vals) {
	case 1:
		return [4]float64{vals[0], vals[0], vals[0], vals[0]}, true
	case 2:
		return [4]float64{vals[0], vals[1], vals[0], vals[1]}, true
	case 3:
		return [4]float64{vals[0], vals[1], vals[2], vals[1]}, true
	case 4:
		return [4]float64{vals[0], vals[1], vals[2], vals[3]}, true
	}
	return [4]float64{}, false
}

func (c *ctx) border(d theme.Decls, prop string, em float64) (float64, color.NRGBA) {
	v := c.value(d, prop)
	if v == "" {
		return 0, color.NRGBA{}
	}
	var w float64
	var col color.NRGBA
	for _, f := range theme.Fields(v) {
		if x, ok := c.length(f, em, 0); ok {
			w = x
		} else if cl, ok := theme.Color(f); ok {
			col = cl
		}
	}
	if v := c.value(d, prop+"-color"); v != "" {
		col, _ = theme.Color(v)
	}
	if col.A == 0 {
		return 0, col
	}
	return w, col
}

// colorOf reads the colour of a background value (which may also have a
// url()).
func (c *ctx) colorOf(d theme.Decls, prop string) color.NRGBA {
	for _, f := range theme.Fields(c.value(d, prop)) {
		if col, ok := theme.Color(f); ok {
			return col
		}
	}
	return color.NRGBA{}
}

type faceKey struct {
	families     string
	bold, italic bool
}

func (c *ctx) face(st textStyle) fonts.Face {
	k := faceKey{st.families, st.bold, st.italic}
	if f, ok := c.r.faces[k]; ok {
		return f
	}
	f := c.r.Fonts.Find(theme.Families(st.families), st.bold, st.italic)
	c.r.faces[k] = f
	return f
}
