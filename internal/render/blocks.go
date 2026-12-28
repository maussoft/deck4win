package render

import (
	"fmt"
	"image/color"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/maussoft/deck4win/internal/deck"
)

// flow is laid out content: items relative to its top left corner.
type flow struct {
	items []Item
	h     float64
	first float64 // the first baseline, -1 without text
}

// laid is a laid out block with its margins.
type laid struct {
	flow
	mt, mb float64
}

// blocks lays out blocks below each other in width; the margins between
// them collapse, those at the start and the end are left out.
func (c *ctx) blocks(bs []deck.Block, width float64, base textStyle, level int) flow {
	out := flow{first: -1}
	y, prevMB := 0.0, 0.0
	started := false
	for i := 0; i < len(bs); i++ {
		var l laid
		if _, ok := bs[i].(*deck.Image); ok {
			var imgs []*deck.Image
			for ; i < len(bs); i++ {
				im, ok := bs[i].(*deck.Image)
				if !ok {
					break
				}
				imgs = append(imgs, im)
			}
			i--
			l = c.imageRow(imgs, width, base)
		} else {
			l = c.block(bs[i], width, base, level)
		}
		if started {
			y += max(prevMB, l.mt)
		}
		translate(l.items, 0, y)
		out.items = append(out.items, l.items...)
		if out.first < 0 && l.first >= 0 {
			out.first = y + l.first
		}
		y += l.h
		prevMB = l.mb
		started = true
	}
	out.h = y
	return out
}

func (c *ctx) block(b deck.Block, width float64, base textStyle, level int) laid {
	switch v := b.(type) {
	case *deck.Heading:
		return c.textBlock("h"+strconv.Itoa(v.Level), v.Text, width, base)
	case *deck.Paragraph:
		l := c.textBlock("p", v.Text, width, base)
		if v.Tight {
			l.mt, l.mb = 0, 0
		}
		return l
	case *deck.Quote:
		d := c.L.Element(c.region, "blockquote")
		st := c.inherit(base, d)
		bx := c.box(d, st.size, width)
		return c.boxed(bx, width, func(w float64) flow { return c.blocks(v.Blocks, w, st, level) })
	case *deck.Code:
		return c.code(v, width, base)
	case *deck.List:
		return c.list(v, width, base, level)
	case *deck.Table:
		return c.table(v, width, base)
	}
	return laid{flow: flow{first: -1}}
}

// boxed lays out content inside an element's padding, background and
// borders.
func (c *ctx) boxed(bx boxStyle, width float64, inner func(w float64) flow) laid {
	p := bx.padding
	innerW := max(1, width-p[1]-p[3]-bx.borderLeft)
	f := inner(innerW)
	h := p[0] + f.h + p[2]
	var items []Item
	if bx.background.A > 0 {
		items = append(items, &Rect{W: width, H: h, Radius: bx.radius, Fill: bx.background})
	}
	if bx.borderLeft > 0 {
		items = append(items, &Rect{W: bx.borderLeft, H: h, Fill: bx.borderLeftColor})
	}
	translate(f.items, bx.borderLeft+p[3], p[0])
	items = append(items, f.items...)
	if bx.borderBottom > 0 {
		items = append(items, &Rect{Y: h, W: width, H: bx.borderBottom, Fill: bx.borderBottomColor})
		h += bx.borderBottom
	}
	first := -1.0
	if f.first >= 0 {
		first = p[0] + f.first
	}
	return laid{flow: flow{items: items, h: h, first: first}, mt: bx.marginTop, mb: bx.marginBottom}
}

func (c *ctx) textBlock(el string, text []deck.Inline, width float64, base textStyle) laid {
	d := c.L.Element(c.region, el)
	st := c.inherit(base, d)
	bx := c.box(d, st.size, width)
	return c.boxed(bx, width, func(w float64) flow {
		lines := c.wrap(c.spans(text, st), w, st)
		items, h, first := c.place(lines, 0, 0, w, st.align)
		return flow{items: items, h: h, first: first}
	})
}

// spans gives inlines the styles of strong, em, del, code and a.
func (c *ctx) spans(in []deck.Inline, st textStyle) []span {
	var out []span
	for _, r := range in {
		if r.Break {
			out = append(out, span{brk: true})
			continue
		}
		s := st
		s.background = color.NRGBA{}
		if r.Image != nil {
			out = append(out, span{pic: c.inlinePicture(r.Image, st), st: st, link: r.Link})
			continue
		}
		if r.Bold {
			s.bold = true
			s = c.inherit(s, c.L.Element(c.region, "strong"))
		}
		if r.Italic {
			s.italic = true
			s = c.inherit(s, c.L.Element(c.region, "em"))
		}
		if r.Strike {
			s.strike = true
			s = c.inherit(s, c.L.Element(c.region, "del"))
		}
		if r.Code {
			s.families = "monospace"
			d := c.L.Element(c.region, "code")
			s = c.inherit(s, d)
			s.background = c.colorOf(d, "background")
		}
		if r.Link != "" {
			d := c.L.Element(c.region, "a")
			if len(d) == 0 {
				s.underline = true
			}
			s = c.inherit(s, d)
		}
		out = append(out, span{text: r.Text, st: s, link: r.Link, code: r.Code})
	}
	return out
}

func (c *ctx) code(v *deck.Code, width float64, base textStyle) laid {
	d := c.L.Element(c.region, "pre")
	base.families = "monospace"
	st := c.inherit(base, d)
	bx := c.box(d, st.size, width)
	text := strings.ReplaceAll(v.Text, "\t", "    ")
	src := strings.Split(text, "\n")
	return c.boxed(bx, width, func(w float64) flow {
		s := st
		widest := 0.0
		for _, l := range src {
			widest = max(widest, c.textWidth([]span{{text: l, st: s}}))
		}
		// Code is not wrapped: a long line makes the font smaller.
		if widest > w && widest > 0 {
			s.size *= max(0.5, w/widest)
		}
		var lines []line
		for _, l := range src {
			ln := line{st: s}
			if l != "" {
				for _, f := range c.shape(l, s, "", false) {
					ln.frags = append(ln.frags, f)
					ln.w = f.x + f.w
				}
			}
			lines = append(lines, ln)
		}
		items, h, first := c.place(lines, 0, 0, w, "left")
		return flow{items: items, h: h, first: first}
	})
}

var bullets = []string{"•", "–", "◦"}

func (c *ctx) list(l *deck.List, width float64, base textStyle, level int) laid {
	el := "ul"
	if l.Ordered {
		el = "ol"
	}
	d := c.L.Element(c.region, el)
	st := c.inherit(base, d)
	bx := c.box(d, st.size, width)
	indent := bx.padding[3]
	if _, ok := d["padding-left"]; !ok {
		if _, ok := d["padding"]; !ok {
			indent = 1.3 * st.size
		}
	}
	out := laid{flow: flow{first: -1}, mt: bx.marginTop, mb: bx.marginBottom}
	y, prevMB := 0.0, 0.0
	for k, item := range l.Items {
		step := 0
		if l.Build {
			c.step++
			step = c.step
		}
		ld := c.L.Element(c.region, "li")
		lst := c.inherit(st, ld)
		lbx := c.box(ld, lst.size, width)
		content := c.blocks(item.Blocks, max(1, width-indent), lst, level+1)
		translate(content.items, indent, 0)

		marker := ""
		switch {
		case item.Task == 1:
			marker = "☐"
		case item.Task == 2:
			marker = "☑"
		case l.Ordered:
			marker = strconv.Itoa(l.Start+k) + "."
		default:
			marker = bullets[level%len(bullets)]
			if m := strings.TrimSpace(bx.marker); m != "" {
				switch strings.ToLower(m) {
				case "disc":
					marker = "•"
				case "circle":
					marker = "◦"
				case "square":
					marker = "▪"
				case "none":
					marker = ""
				default:
					marker = unquoteCSS(m)
				}
			}
		}
		items := content.items
		if marker != "" {
			mst := c.inherit(lst, c.L.Element(c.region, "li::marker"))
			mst.underline, mst.strike = false, false
			frags := c.shape(marker, mst, "", false)
			mw := 0.0
			for _, f := range frags {
				mw = max(mw, f.x+f.w)
			}
			ln := line{frags: frags, w: mw, st: mst}
			mitems, _, mfirst := c.place([]line{ln}, 0, 0, mw, "left")
			base := content.first
			if base < 0 {
				base = mfirst
			}
			translate(mitems, indent-mw-0.4*lst.size, base-mfirst)
			items = append(mitems, items...)
		}
		if step > 0 {
			// Items of nested lists that build keep their later steps.
			for _, it := range items {
				if c.page.Step[it] == 0 {
					c.page.Step[it] = step
				}
			}
		}
		h := content.h
		if content.first < 0 {
			h = max(h, lst.size*lst.lineHeight)
		}
		if k > 0 {
			y += max(prevMB, lbx.marginTop)
		}
		translate(items, 0, y)
		out.items = append(out.items, items...)
		if out.first < 0 && content.first >= 0 {
			out.first = y + content.first
		}
		y += h
		prevMB = lbx.marginBottom
	}
	out.h = y
	return out
}

func unquoteCSS(s string) string {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}

func (c *ctx) table(t *deck.Table, width float64, base textStyle) laid {
	d := c.L.Element(c.region, "table")
	st := c.inherit(base, d)
	bx := c.box(d, st.size, width)
	cols := len(t.Head)
	for _, r := range t.Rows {
		cols = max(cols, len(r))
	}
	if cols == 0 {
		return laid{flow: flow{first: -1}}
	}
	type cell struct {
		spans []span
		st    textStyle
		bx    boxStyle
		align string
	}
	mk := func(in []deck.Inline, el string, col int) cell {
		cd := c.L.Element(c.region, el)
		cst := c.inherit(st, cd)
		if col < len(t.Align) {
			switch t.Align[col] {
			case deck.AlignLeft:
				cst.align = "left"
			case deck.AlignCenter:
				cst.align = "center"
			case deck.AlignRight:
				cst.align = "right"
			}
		}
		if el == "th" {
			if _, ok := cd["font-weight"]; !ok {
				cst.bold = true
			}
		}
		return cell{spans: c.spans(in, cst), st: cst, bx: c.box(cd, cst.size, width), align: cst.align}
	}
	var rows [][]cell
	if len(t.Head) > 0 {
		var r []cell
		for i := 0; i < cols; i++ {
			var in []deck.Inline
			if i < len(t.Head) {
				in = t.Head[i]
			}
			r = append(r, mk(in, "th", i))
		}
		rows = append(rows, r)
	}
	for _, row := range t.Rows {
		var r []cell
		for i := 0; i < cols; i++ {
			var in []deck.Inline
			if i < len(row) {
				in = row[i]
			}
			r = append(r, mk(in, "td", i))
		}
		rows = append(rows, r)
	}
	natural := make([]float64, cols)
	least := make([]float64, cols)
	for _, r := range rows {
		for i, ce := range r {
			pad := ce.bx.padding[1] + ce.bx.padding[3]
			natural[i] = max(natural[i], c.textWidth(ce.spans)+pad+1)
			least[i] = max(least[i], c.minWidth(ce.spans)+pad+1)
		}
	}
	sum := func(v []float64) float64 {
		s := 0.0
		for _, x := range v {
			s += x
		}
		return s
	}
	widths := append([]float64(nil), natural...)
	switch total := sum(natural); {
	case total > width:
		spare := width - sum(least)
		extra := total - sum(least)
		for i := range widths {
			widths[i] = least[i]
			if spare > 0 && extra > 0 {
				widths[i] += (natural[i] - least[i]) * spare / extra
			}
		}
	case strings.TrimSpace(bx.width) == "100%" && total > 0:
		for i := range widths {
			widths[i] *= width / total
		}
	}
	tableW := sum(widths)
	return c.boxed(bx, width, func(w float64) flow {
		out := flow{first: -1}
		y := 0.0
		for _, r := range rows {
			type laidCell struct {
				f  flow
				ce cell
			}
			var cells []laidCell
			rowH := 0.0
			for i, ce := range r {
				p := ce.bx.padding
				cw := max(1, widths[i]-p[1]-p[3])
				lines := c.wrap(ce.spans, cw, ce.st)
				items, h, first := c.place(lines, 0, 0, cw, ce.align)
				cells = append(cells, laidCell{flow{items, h, first}, ce})
				rowH = max(rowH, p[0]+h+p[2])
			}
			x := 0.0
			if st.align == "center" {
				x = (w - tableW) / 2
			} else if st.align == "right" {
				x = w - tableW
			}
			border := 0.0
			for i, lc := range cells {
				p := lc.ce.bx.padding
				if lc.ce.bx.background.A > 0 {
					out.items = append(out.items, &Rect{X: x, Y: y, W: widths[i], H: rowH, Fill: lc.ce.bx.background})
				}
				translate(lc.f.items, x+p[3], y+p[0])
				out.items = append(out.items, lc.f.items...)
				if lc.ce.bx.borderBottom > 0 {
					out.items = append(out.items, &Rect{X: x, Y: y + rowH, W: widths[i], H: lc.ce.bx.borderBottom, Fill: lc.ce.bx.borderBottomColor})
					border = max(border, lc.ce.bx.borderBottom)
				}
				if out.first < 0 && lc.f.first >= 0 {
					out.first = y + p[0] + lc.f.first
				}
				x += widths[i]
			}
			y += rowH + border
		}
		out.h = y
		return out
	})
}

// ref makes a picture reference of the deck a path.
func (c *ctx) ref(src string) (string, error) {
	if strings.HasPrefix(src, "data:") {
		return src, nil
	}
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		return "", fmt.Errorf("picture %s: pictures on the web are not downloaded, save it next to the deck", src)
	}
	if u, err := url.PathUnescape(src); err == nil {
		src = u
	}
	src = strings.TrimPrefix(src, "file://")
	p := filepath.FromSlash(src)
	if !filepath.IsAbs(p) {
		p = filepath.Join(c.dir, p)
	}
	return p, nil
}

// picture loads a picture of the deck; it returns nil (and warns) when it
// cannot.
func (c *ctx) picture(src string) *Image {
	p, err := c.ref(src)
	if err == nil {
		var im *Image
		if im, err = c.r.Images.Load(p); err == nil {
			return im
		}
	}
	c.warn(err.Error())
	return nil
}

// lineOf is the height of a line of text.
func lineOf(st textStyle) float64 {
	if st.lineHeight <= 0 {
		return st.size * 1.2
	}
	return st.size * st.lineHeight
}

// pictureHeight is the height of a picture next to or in text: that of its
// class in the theme, or else the lines it says.
func (c *ctx) pictureHeight(im *deck.Image, text textStyle) float64 {
	_, own := c.L.Picture(c.region, im.Classes())
	if v := c.value(own, "height"); v != "" && !strings.HasSuffix(v, "%") {
		if h, ok := c.length(v, text.size, 0); ok && h > 0 {
			return h
		}
	}
	return max(im.Lines, 0.1) * lineOf(text)
}

// pictureAlign is the place of a picture in its line: what the theme has for
// its class, what the picture says, or what the theme has for all pictures.
func (c *ctx) pictureAlign(im *deck.Image) string {
	all, own := c.L.Picture(c.region, im.Classes())
	v := c.value(own, "vertical-align")
	if v == "" {
		v = im.Align
	}
	if v == "" {
		v = c.value(all, "vertical-align")
	}
	return strings.ToLower(v)
}

// inlinePicture is a picture in a line of text.
func (c *ctx) inlinePicture(im *deck.Image, text textStyle) *inlinePicture {
	p := &inlinePicture{im: c.picture(im.Src), alt: im.Alt, h: c.pictureHeight(im, text), align: c.pictureAlign(im)}
	p.w = p.h * p.im.ratio()
	return p
}

// ratio is the width of a picture divided by its height.
func (im *Image) ratio() float64 {
	if im == nil || im.W <= 0 || im.H <= 0 {
		return 4.0 / 3
	}
	return float64(im.W) / float64(im.H)
}

// imageRow lays out pictures side by side, smaller when they do not fit in
// the width.
func (c *ctx) imageRow(imgs []*deck.Image, width float64, base textStyle) laid {
	d, _ := c.L.Picture(c.region, imgs[0].Classes())
	st := c.inherit(base, d)
	bx := c.box(d, st.size, width)
	for _, im := range imgs[1:] {
		d, _ := c.L.Picture(c.region, im.Classes())
		b := c.box(d, st.size, width)
		bx.marginTop, bx.marginBottom = max(bx.marginTop, b.marginTop), max(bx.marginBottom, b.marginBottom)
	}
	out := laid{flow: flow{first: -1}, mt: bx.marginTop, mb: bx.marginBottom}
	// A height in lines is of the text around it.
	text := c.inherit(base, c.L.Element(c.region, "p"))
	gap := 16 * c.scale
	type pic struct {
		im  *Image
		alt string
		ar  float64
		h   float64
		at  string
	}
	var pics []pic
	sumW, rowH := 0.0, 0.0
	for _, im := range imgs {
		p := pic{im: c.picture(im.Src), alt: im.Alt, h: c.pictureHeight(im, text), at: c.pictureAlign(im)}
		rowH = max(rowH, p.h)
		p.ar = p.im.ratio()
		pics = append(pics, p)
		sumW += p.h * p.ar
	}
	gaps := gap * float64(len(pics)-1)
	s := min(1, (width-gaps)/sumW)
	total := s*sumW + gaps
	x := 0.0
	switch st.align {
	case "center":
		x = (width - total) / 2
	case "right":
		x = width - total
	}
	for _, p := range pics {
		h := s * p.h
		w := h * p.ar
		y := s*rowH - h
		switch p.at {
		case "top", "text-top":
			y = 0
		case "middle":
			y /= 2
		}
		if p.im != nil {
			out.items = append(out.items, &Picture{X: x, Y: y, W: w, H: h, Image: p.im})
		} else {
			out.items = append(out.items, c.placeholder(Box{x, y, w, h}, p.alt, st)...)
		}
		x += w + gap
	}
	out.h = s * rowH
	return out
}

// placeholder stands in for a picture that cannot be read.
func (c *ctx) placeholder(b Box, alt string, st textStyle) []Item {
	items := []Item{&Rect{X: b.X, Y: b.Y, W: b.W, H: b.H, Fill: color.NRGBA{0x80, 0x80, 0x80, 0x40}}}
	if alt != "" {
		s := st
		s.size = min(st.size, b.H/3)
		s.color = color.NRGBA{0x60, 0x60, 0x60, 0xFF}
		lines := c.wrap([]span{{text: alt, st: s}}, b.W, s)
		ti, th, _ := c.place(lines, b.X, 0, b.W, "center")
		translate(ti, 0, b.Y+(b.H-th)/2)
		items = append(items, ti...)
	}
	return items
}
