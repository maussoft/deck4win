package render

import (
	"strings"
	"unicode"

	"github.com/maussoft/deck4win/internal/fonts"
)

// span is text in one style; a span with brk set is a hard line break.
type span struct {
	text string
	st   textStyle
	link string
	code bool
	brk  bool
	pic  *inlinePicture
}

// inlinePicture is a picture in a line of text.
type inlinePicture struct {
	im    *Image // nil when it cannot be read
	alt   string
	w, h  float64
	align string // vertical-align
}

// frag is text in one font on a line, at x from the start of the line.
type frag struct {
	text string
	face fonts.Face
	st   textStyle
	link string
	code bool
	x, w float64
	pic  *inlinePicture
}

type token struct {
	frags []frag
	w     float64
	space bool
	brk   bool
}

type line struct {
	frags []frag
	w     float64
	st    textStyle // of the block, for empty lines
}

func transform(s, how string) string {
	switch how {
	case "uppercase":
		return strings.ToUpper(s)
	case "lowercase":
		return strings.ToLower(s)
	case "capitalize":
		prev := ' '
		return strings.Map(func(r rune) rune {
			defer func() { prev = r }()
			if unicode.IsSpace(prev) {
				return unicode.ToTitle(r)
			}
			return r
		}, s)
	}
	return s
}

// shape splits text in one style into frags by font: characters that the
// font lacks are taken from a fallback font.
func (c *ctx) shape(s string, st textStyle, link string, code bool) []frag {
	face := c.face(st)
	var out []frag
	var cur *frag
	for _, r := range s {
		f := face
		if f.Font != nil && !f.Font.HasGlyph(r) && !unicode.IsSpace(r) {
			if fb, ok := c.r.Fonts.Fallback(r); ok {
				f = fonts.Face{Font: fb, SynthBold: st.bold, SynthItalic: st.italic}
			}
		}
		adv := 0.0
		if f.Font != nil {
			adv = f.Font.Advance(r)*st.size + st.spacing
		}
		if cur == nil || cur.face != f {
			out = append(out, frag{face: f, st: st, link: link, code: code})
			cur = &out[len(out)-1]
			if len(out) > 1 {
				cur.x = out[len(out)-2].x + out[len(out)-2].w
			}
		}
		cur.text += string(r)
		cur.w += adv
	}
	return out
}

// tokens splits spans into words and spaces. A word may have several
// styles (as in **bold**text): it is only broken at spaces.
func (c *ctx) tokens(spans []span) []token {
	var out []token
	cur := -1
	for _, sp := range spans {
		if sp.brk {
			out = append(out, token{brk: true})
			cur = -1
			continue
		}
		if sp.pic != nil {
			// A line can be broken before and after a picture.
			out = append(out, token{frags: []frag{{pic: sp.pic, face: c.face(sp.st), st: sp.st, link: sp.link, w: sp.pic.w}}, w: sp.pic.w})
			cur = -1
			continue
		}
		text := transform(sp.text, sp.st.transform)
		text = strings.ReplaceAll(text, "\t", "    ")
		for len(text) > 0 {
			isSpace := text[0] == ' '
			i := 0
			for i < len(text) && (text[i] == ' ') == isSpace {
				i++
			}
			frags := c.shape(text[:i], sp.st, sp.link, sp.code)
			text = text[i:]
			if cur < 0 || out[cur].space != isSpace {
				out = append(out, token{space: isSpace})
				cur = len(out) - 1
			}
			t := &out[cur]
			for _, f := range frags {
				f.x += t.w
				t.frags = append(t.frags, f)
			}
			for _, f := range frags {
				t.w += f.w
			}
		}
	}
	return out
}

// wrap breaks spans into lines of at most width.
func (c *ctx) wrap(spans []span, width float64, base textStyle) []line {
	toks := c.tokens(spans)
	var lines []line
	cur := line{st: base}
	push := func() {
		// Spaces at the end of a line take no room.
		for len(cur.frags) > 0 && cur.frags[len(cur.frags)-1].pic == nil && strings.TrimSpace(cur.frags[len(cur.frags)-1].text) == "" {
			cur.w -= cur.frags[len(cur.frags)-1].w
			cur.frags = cur.frags[:len(cur.frags)-1]
		}
		lines = append(lines, cur)
		cur = line{st: base}
	}
	add := func(t token) {
		for _, f := range t.frags {
			f.x += cur.w
			cur.frags = append(cur.frags, f)
		}
		cur.w += t.w
	}
	for _, t := range toks {
		if len(t.frags) == 1 && t.frags[0].pic != nil && t.w > width && width > 0 {
			f := t.frags[0]
			small := *f.pic
			small.w, small.h = width, small.h*width/small.w
			f.pic, f.w = &small, width
			t = token{frags: []frag{f}, w: width}
		}
		switch {
		case t.brk:
			push()
		case t.space:
			if len(cur.frags) > 0 {
				add(t)
			}
		case cur.w+t.w <= width+0.01 || len(cur.frags) == 0 && t.w <= width+0.01:
			add(t)
		case len(cur.frags) > 0:
			push()
			if t.w <= width {
				add(t)
				continue
			}
			fallthrough
		default:
			// A word longer than the line is broken between characters.
			for _, piece := range c.breakWord(t, width) {
				if len(cur.frags) > 0 {
					push()
				}
				add(piece)
			}
		}
	}
	if len(cur.frags) > 0 || len(lines) == 0 {
		push()
	}
	return lines
}

func (c *ctx) breakWord(t token, width float64) []token {
	var out []token
	cur := token{}
	for _, f := range t.frags {
		for _, r := range f.text {
			piece := c.shape(string(r), f.st, f.link, f.code)
			if len(piece) == 0 {
				continue
			}
			p := piece[0]
			p.face = f.face
			if cur.w+p.w > width && cur.w > 0 {
				out = append(out, cur)
				cur = token{}
			}
			if n := len(cur.frags); n > 0 && cur.frags[n-1].face == p.face && cur.frags[n-1].st == p.st && cur.frags[n-1].link == p.link {
				cur.frags[n-1].text += p.text
				cur.frags[n-1].w += p.w
			} else {
				p.x = cur.w
				cur.frags = append(cur.frags, p)
			}
			cur.w += p.w
		}
	}
	if cur.w > 0 {
		out = append(out, cur)
	}
	return out
}

// metrics returns the part of a line box above and below the baseline.
func metrics(fr frag) (float64, float64) {
	asc, desc := 0.9, 0.25
	if fr.face.Font != nil {
		asc, desc = fr.face.Font.AscentEm(), fr.face.Font.DescentEm()
	}
	lh := fr.st.lineHeight
	if lh <= 0 {
		lh = 1.2
	}
	half := (lh - asc - desc) / 2
	above, below := (asc+half)*fr.st.size, (desc+half)*fr.st.size
	if fr.pic == nil {
		return above, below
	}
	h := fr.pic.h
	switch fr.pic.align {
	case "baseline":
		return h, 0
	case "top", "text-top":
		return above, h - above
	case "middle":
		mid := (above - below) / 2
		return mid + h/2, h/2 - mid
	}
	// On the bottom of the line, so that one line fits in it.
	return h - below, below
}

// place positions lines from y, aligned in width, and returns the items,
// the height and the baseline of the first line.
func (c *ctx) place(lines []line, x, y, width float64, align string) ([]Item, float64, float64) {
	var back, front []Item
	top := y
	first := -1.0
	for _, ln := range lines {
		above, below := 0.0, 0.0
		if len(ln.frags) == 0 {
			above, below = metrics(frag{face: c.face(ln.st), st: ln.st})
		}
		for _, f := range ln.frags {
			a, b := metrics(f)
			above, below = max(above, a), max(below, b)
		}
		base := y + above
		if first < 0 {
			first = base
		}
		lx := x
		switch align {
		case "center":
			lx += (width - ln.w) / 2
		case "right":
			lx += width - ln.w
		}
		for _, f := range mergeFrags(ln.frags) {
			fx := lx + f.x
			if p := f.pic; p != nil {
				up, _ := metrics(f)
				at := Box{fx, base - up, p.w, p.h}
				if p.im != nil {
					front = append(front, &Picture{X: at.X, Y: at.Y, W: at.W, H: at.H, Image: p.im})
				} else {
					front = append(front, c.placeholder(at, p.alt, f.st)...)
				}
				if f.link != "" {
					front = append(front, &Link{X: at.X, Y: at.Y, W: at.W, H: at.H, URL: f.link})
				}
				continue
			}
			if f.code && f.st.background.A > 0 && strings.TrimSpace(f.text) != "" {
				pad := f.st.size * 0.15
				a := f.face.Font.AscentEm() * f.st.size
				d := f.face.Font.DescentEm() * f.st.size
				back = append(back, &Rect{X: fx - pad, Y: base - a, W: f.w + 2*pad, H: a + d, Radius: f.st.size * 0.15, Fill: f.st.background})
			}
			if strings.TrimSpace(f.text) != "" || f.st.underline {
				front = append(front, &Text{X: fx, Y: base, Face: f.face, Size: f.st.size, Color: f.st.color, Text: f.text, Spacing: f.st.spacing})
			}
			thick := max(1, f.st.size*0.06)
			if f.st.underline {
				front = append(front, &Rect{X: fx, Y: base + f.st.size*0.1, W: f.w, H: thick, Fill: f.st.color})
			}
			if f.st.strike {
				front = append(front, &Rect{X: fx, Y: base - f.st.size*0.3, W: f.w, H: thick, Fill: f.st.color})
			}
			if f.link != "" {
				front = append(front, &Link{X: fx, Y: base - above, W: f.w, H: above + below, URL: f.link})
			}
		}
		y = base + below
	}
	return append(back, front...), y - top, first
}

// mergeFrags joins neighbouring frags with the same font and style, so
// that a line is drawn with few text items.
func mergeFrags(in []frag) []frag {
	var out []frag
	for _, f := range in {
		if n := len(out); n > 0 {
			p := &out[n-1]
			if p.pic == nil && f.pic == nil && p.face == f.face && p.st == f.st && p.link == f.link && p.code == f.code && f.st.spacing == 0 && abs(p.x+p.w-f.x) < 0.01 {
				p.text += f.text
				p.w += f.w
				continue
			}
		}
		out = append(out, f)
	}
	return out
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// textWidth measures spans on one line.
func (c *ctx) textWidth(spans []span) float64 {
	w := 0.0
	for _, t := range c.tokens(spans) {
		w += t.w
	}
	return w
}

// minWidth is the width of the widest word.
func (c *ctx) minWidth(spans []span) float64 {
	w := 0.0
	for _, t := range c.tokens(spans) {
		if len(t.frags) == 1 && t.frags[0].pic != nil {
			w = max(w, min(t.w, t.frags[0].pic.h)) // it can be made smaller
		} else if !t.space {
			w = max(w, t.w)
		}
	}
	return w
}
