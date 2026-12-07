package render

import (
	"fmt"
	"image/color"
	"regexp"
	"strconv"
	"strings"

	"github.com/maussoft/deck4win/internal/deck"
	"github.com/maussoft/deck4win/internal/fonts"
	"github.com/maussoft/deck4win/internal/theme"
)

// Renderer lays out slides. It keeps fonts and pictures between calls.
type Renderer struct {
	Fonts  *fonts.Library
	Images *Images
	faces  map[faceKey]fonts.Face
}

// New makes a renderer with the installed fonts.
func New() *Renderer {
	return &Renderer{Fonts: fonts.System(), Images: NewImages(), faces: map[faceKey]fonts.Face{}}
}

// Prepare loads the fonts that come with a theme; call it once for each
// theme that is read.
func (r *Renderer) Prepare(th *theme.Theme) []string {
	var warnings []string
	for _, f := range th.Fonts {
		data, err := theme.Open(f.Src)
		if err == nil {
			err = r.Fonts.Register(f.Family, data)
		}
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("font %s: %v", f.Family, err))
			continue
		}
		r.faces = map[faceKey]fonts.Face{}
	}
	return warnings
}

// LayoutAliases are the names PowerPoint and Marpit give to layouts of
// the built-in themes. A theme's own layout of such a name wins.
var LayoutAliases = map[string]string{
	"title-slide":       "title",
	"title-and-content": "default",
	"content":           "default",
	"section-header":    "section",
	"two-content":       "columns",
	"three-content":     "columns-3",
	"bg":                "image",
	"bg-left":           "image-left",
	"bg-right":          "image-right",
}

// ChooseLayout returns the layout of a slide: the one it names, or one
// that fits its content:
//
//   - the first slide: title
//   - only a heading: section
//   - only a quote (and a heading): quote
//   - pictures and nothing else but a heading: image
//   - pictures and text: image-right
//   - parts (divided by *** or ___): columns, or columns-3 for three
//   - anything else: default
//
// A name the theme does not have falls back to default.
func ChooseLayout(d *deck.Deck, th *theme.Theme, i int) (string, string) {
	s := d.Slides[i]
	if s.Layout != "" {
		if th.Has(s.Layout) {
			return s.Layout, ""
		}
		if a := LayoutAliases[s.Layout]; a != "" && th.Has(a) {
			return a, ""
		}
		return "default", fmt.Sprintf("slide %d: the theme has no layout %q", i+1, s.Layout)
	}
	pick := func(names ...string) string {
		for _, n := range names {
			if th.Has(n) {
				return n
			}
		}
		return "default"
	}
	blocks := s.Blocks
	if len(blocks) > 0 {
		if _, ok := blocks[0].(*deck.Heading); ok {
			blocks = blocks[1:]
		}
	}
	images, quotes, others := 0, 0, 0
	for _, b := range blocks {
		switch b.(type) {
		case *deck.Image:
			images++
		case *deck.Quote:
			quotes++
		case *deck.Break:
		default:
			others++
		}
	}
	parts := len(deck.Parts(blocks))
	switch {
	case i == 0:
		return pick("title"), ""
	case len(blocks) == 0 && len(s.Blocks) == 1:
		return pick("section"), ""
	case parts == 3:
		return pick("columns-3", "columns"), ""
	case parts >= 2:
		return pick("columns"), ""
	case images > 0 && others == 0 && quotes == 0:
		return pick("image"), ""
	case images > 0:
		return pick("image-right"), ""
	case quotes == 1 && others == 0:
		return pick("quote"), ""
	}
	return "default", ""
}

// Slide lays out slide i of a deck with a theme; dir is the deck's folder,
// for its pictures.
func (r *Renderer) Slide(d *deck.Deck, th *theme.Theme, i int, dir string) *Page {
	name, warning := ChooseLayout(d, th, i)
	L := th.Resolve(name)
	c := &ctx{r: r, L: L, dir: dir, deck: d, scale: 1, page: &Page{Layout: name, Step: map[Item]int{}}}
	if warning != "" {
		c.warn(warning)
	}
	slide := d.Slides[i]
	c.page.Notes = slide.Notes
	c.w = c.slideLength("width", 1280)
	c.h = c.slideLength("height", 720)
	c.page.W, c.page.H = c.w, c.h

	c.rem = rootStyle.size
	c.rem = c.inherit(rootStyle, L.Slide).size
	base := c.inherit(rootStyle, L.Slide)

	c.background(L.Slide, Box{0, 0, c.w, c.h}, 0)
	c.slideBackground(slide)

	content := c.split(slide, i, len(d.Slides), d.Meta)
	for _, reg := range L.Regions {
		c.regionItems(reg, base, content)
	}
	c.page.Steps = c.step
	if c.step > 0 {
		c.page.Build = slide.Build
		if c.page.Build == "" {
			c.page.Build = "fade" // lists written with * or 1)
		}
	}
	c.transition(slide, d.Meta, i)
	return c.page
}

// transition sets how the slide comes in: the transition named on its
// separator, else the one of the front matter, else the theme's
// (transition: fade 0.5s, on @slide or a layout).
func (c *ctx) transition(s *deck.Slide, meta map[string]string, i int) {
	name, dur := "", 0.4
	read := func(v, where string) {
		for _, f := range strings.Fields(strings.ToLower(v)) {
			switch {
			case deck.IsTransition(f):
				name = f
			case strings.HasSuffix(f, "ms"):
				if x, err := strconv.ParseFloat(strings.TrimSuffix(f, "ms"), 64); err == nil && x >= 0 {
					dur = x / 1000
				}
			case strings.HasSuffix(f, "s"):
				if x, err := strconv.ParseFloat(strings.TrimSuffix(f, "s"), 64); err == nil && x >= 0 {
					dur = x
				}
			default:
				c.warn(fmt.Sprintf("slide %d: %s: unknown transition %q", i+1, where, f))
			}
		}
	}
	read(c.value(c.L.Slide, "transition"), "theme")
	read(meta["transition"], "front matter")
	if s.Transition != "" {
		name = ""
		read(s.Transition, "slide meta")
	}
	if name == "none" {
		name = ""
	}
	c.page.Transition, c.page.Duration = name, min(dur, 5)
}

// rootStyle is the style before the theme's.
var rootStyle = textStyle{families: "sans-serif", size: 28, color: color.NRGBA{0, 0, 0, 0xFF}, lineHeight: 1.3, align: "left"}

// content is a slide's content, divided over the regions.
type content struct {
	title  []deck.Block
	body   []deck.Block
	parts  [][]deck.Block
	images []*deck.Image
	vars   map[string]string
}

type ctx struct {
	r         *Renderer
	deck      *deck.Deck
	L         *theme.Layout
	dir       string
	w, h, rem float64
	scale     float64
	region    string
	imgRowH   float64
	imgRows   int
	step      int // the last build step handed out
	page      *Page
}

func (c *ctx) warn(msg string) {
	for _, w := range c.page.Warnings {
		if w == msg {
			return
		}
	}
	c.page.Warnings = append(c.page.Warnings, msg)
}

func (c *ctx) slideLength(prop string, def float64) float64 {
	if v := c.value(c.L.Slide, prop); v != "" {
		if x, ok := theme.Length(v, theme.LengthBase{}); ok && x > 0 {
			return x
		}
	}
	return def
}

var partContent = regexp.MustCompile(`^part\s*\(?\s*(\d+)\s*\)?$`)

// numbers returns the number of slide i and the number of slides, for the
// templates. A slide with numbering: hide has no number, one with skip is
// not counted either.
func (c *ctx) numbers(i int) (string, string) {
	numbering := func(s *deck.Slide) string {
		if v, ok := s.Meta["numbering"]; ok {
			return strings.ToLower(strings.TrimSpace(v))
		}
		return strings.ToLower(strings.TrimSpace(c.deck.Meta["numbering"]))
	}
	n, total := 0, 0
	for j, s := range c.deck.Slides {
		if numbering(s) == "skip" {
			continue
		}
		total++
		if j <= i {
			n++
		}
	}
	switch numbering(c.deck.Slides[i]) {
	case "hide", "skip", "no", "none", "false":
		return "", ""
	}
	return strconv.Itoa(n), strconv.Itoa(total)
}

// slideBackground covers the slide with the picture of its background
// field, or the document's.
func (c *ctx) slideBackground(s *deck.Slide) {
	src, ok := s.Meta["background"]
	if !ok {
		src = c.deck.Meta["background"]
	}
	if src = strings.TrimSpace(src); src == "" || strings.EqualFold(src, "none") {
		return
	}
	if im := c.picture(src); im != nil {
		c.page.Items = append(c.page.Items, place(im, Box{0, 0, c.w, c.h}, "cover", "center"))
	}
}

// split divides a slide's content over what the regions of its layout
// show.
func (c *ctx) split(s *deck.Slide, index, count int, meta map[string]string) *content {
	has := map[string]bool{}
	maxPart := 0
	for _, reg := range c.L.Regions {
		kind := strings.ToLower(strings.TrimSpace(c.value(reg.Decls, "content")))
		has[kind] = true
		if m := partContent.FindStringSubmatch(kind); m != nil {
			n, _ := strconv.Atoi(m[1])
			maxPart = max(maxPart, n)
		}
	}
	out := &content{vars: map[string]string{}}
	for k, v := range meta {
		out.vars[k] = v
	}
	// The slide's meta overrides the document's for this slide, such as
	// its footer.
	for k, v := range s.Meta {
		out.vars[k] = v
	}
	out.vars["page"], out.vars["pages"] = c.numbers(index)
	out.vars["layout"] = c.page.Layout

	blocks := s.Blocks
	if has["title"] && len(blocks) > 0 {
		if h, ok := blocks[0].(*deck.Heading); ok {
			out.title = blocks[:1]
			blocks = blocks[1:]
			out.vars["slide-title"] = deck.PlainText(h.Text)
		}
	}
	if has["images"] {
		var rest []deck.Block
		for _, b := range blocks {
			if im, ok := b.(*deck.Image); ok {
				out.images = append(out.images, im)
				continue
			}
			rest = append(rest, b)
		}
		blocks = rest
	}
	out.parts = deck.Parts(blocks)
	// Parts beyond the last part region join it.
	if maxPart > 0 && len(out.parts) > maxPart {
		joined := out.parts[:maxPart-1]
		var last []deck.Block
		for _, p := range out.parts[maxPart-1:] {
			last = append(last, p...)
		}
		out.parts = append(joined, last)
	}
	for _, p := range out.parts {
		out.body = append(out.body, p...)
	}
	if !has["body"] && maxPart == 0 && len(out.body) > 0 {
		c.warn(fmt.Sprintf("slide %s: layout %s has no region for the body", out.vars["page"], c.page.Layout))
	} else if maxPart > 0 && !has["body"] && len(deck.Parts(blocks)) > maxPart {
		c.warn(fmt.Sprintf("slide %s: more parts than layout %s has columns", out.vars["page"], c.page.Layout))
	}
	return out
}

// regionItems lays out a region.
func (c *ctx) regionItems(reg *theme.Region, base textStyle, ct *content) {
	d := reg.Decls
	box := c.regionBox(d)
	if box.Empty() {
		return
	}
	c.region = reg.Name
	c.scale = 1
	st := c.inherit(base, d)
	bx := c.box(d, st.size, box.W)
	inner := Box{box.X + bx.padding[3], box.Y + bx.padding[0], box.W - bx.padding[1] - bx.padding[3], box.H - bx.padding[0] - bx.padding[2]}

	kind := strings.TrimSpace(c.value(d, "content"))
	lkind := strings.ToLower(kind)
	var blocks []deck.Block
	switch {
	case kind == "" || lkind == "none" || lkind == "normal":
		c.background(d, box, bx.radius)
		return
	case lkind == "title":
		blocks = ct.title
	case lkind == "body":
		blocks = ct.body
	case partContent.MatchString(lkind):
		m := partContent.FindStringSubmatch(lkind)
		n, _ := strconv.Atoi(m[1])
		if n >= 1 && n <= len(ct.parts) {
			blocks = ct.parts[n-1]
		}
	case lkind == "images":
		if len(ct.images) == 0 {
			return
		}
		c.background(d, box, bx.radius)
		c.fillImages(ct.images, inner, d, st)
		return
	case strings.HasPrefix(lkind, "url("):
		ref, _ := theme.URL(kind)
		im, err := c.r.Images.Load(ref)
		if err != nil {
			c.warn("theme: " + err.Error())
			return
		}
		c.background(d, box, bx.radius)
		c.fit(im, inner, d, st)
		return
	case strings.HasPrefix(kind, `"`) || strings.HasPrefix(kind, "'"):
		text, ok := expand(theme.Unquote(kind), ct.vars)
		if !ok {
			return
		}
		blocks = []deck.Block{&deck.Paragraph{Text: templateInlines(text)}}
	default:
		c.warn(fmt.Sprintf("theme: region .%s has unknown content %q", reg.Name, kind))
		return
	}
	if len(blocks) == 0 {
		return
	}
	c.background(d, box, bx.radius)

	fit := strings.ToLower(c.value(d, "fit")) != "none"
	firstStep := c.step
	lay := func(scale float64) flow {
		c.scale = scale
		c.step = firstStep
		s := c.inherit(c.inherit(rootStyle, c.L.Slide), d) // absolute sizes follow the scale
		c.imgRowH, c.imgRows = 0, 0
		f := c.blocks(blocks, inner.W, s, 0)
		if c.imgRows > 0 {
			rest := inner.H - f.h
			c.imgRowH = max(rest, inner.H*0.25) / float64(c.imgRows)
			c.imgRows = 0
			c.step = firstStep
			f = c.blocks(blocks, inner.W, s, 0)
		}
		return f
	}
	f := lay(1)
	if f.h > inner.H+0.5 && fit {
		lo, hi := 0.3, 1.0
		best := lay(lo)
		if best.h <= inner.H+0.5 {
			for range 7 {
				mid := (lo + hi) / 2
				if g := lay(mid); g.h <= inner.H+0.5 {
					lo, best = mid, g
				} else {
					hi = mid
				}
			}
		}
		f = best
		c.scale = lo
	}
	if f.h > inner.H+0.5 {
		c.warn(fmt.Sprintf("slide %s: the content does not fit in region .%s", ct.vars["page"], reg.Name))
	}
	y := inner.Y
	switch strings.ToLower(c.value(d, "vertical-align")) {
	case "middle", "center":
		y += (inner.H - f.h) / 2
	case "bottom":
		y += inner.H - f.h
	}
	translate(f.items, inner.X, y)
	c.page.Items = append(c.page.Items, f.items...)
}

// regionBox reads left, top, width, height, right and bottom.
func (c *ctx) regionBox(d theme.Decls) Box {
	get := func(prop string, ref float64) (float64, bool) {
		v := c.value(d, prop)
		if v == "" {
			return 0, false
		}
		return theme.Length(v, theme.LengthBase{Pct: ref, Em: c.rem, Rem: c.rem, W: c.w, H: c.h})
	}
	axis := func(start, size, end string, total float64) (float64, float64) {
		s, okS := get(start, total)
		w, okW := get(size, total)
		e, okE := get(end, total)
		switch {
		case okS && okW:
			return s, w
		case okS && okE:
			return s, total - s - e
		case okW && okE:
			return total - e - w, w
		case okS:
			return s, total - s
		case okE:
			return 0, total - e
		case okW:
			return 0, w
		}
		return 0, total
	}
	x, w := axis("left", "width", "right", c.w)
	y, h := axis("top", "height", "bottom", c.h)
	return Box{x, y, w, h}
}

// background draws the background of the slide or a region: a colour,
// a picture (url(...), as background-size says: cover by default) or both.
func (c *ctx) background(d theme.Decls, b Box, radius float64) {
	v := c.value(d, "background")
	col := c.colorOf(d, "background")
	if bc := c.value(d, "background-color"); bc != "" {
		col, _ = theme.Color(bc)
	}
	if col.A > 0 {
		c.page.Items = append(c.page.Items, &Rect{X: b.X, Y: b.Y, W: b.W, H: b.H, Radius: radius, Fill: col})
	}
	img := c.value(d, "background-image")
	for _, f := range theme.Fields(v) {
		if strings.HasPrefix(f, "url(") {
			img = f
		}
	}
	if ref, ok := theme.URL(img); ok {
		im, err := c.r.Images.Load(ref)
		if err != nil {
			c.warn("theme: " + err.Error())
			return
		}
		size := strings.ToLower(c.value(d, "background-size"))
		if size == "" {
			size = "cover"
		}
		c.page.Items = append(c.page.Items, place(im, b, size, "center"))
	}
}

// place puts a picture in a box: contain (all of it, centered), cover (all
// of the box, cropped) or fill (stretched).
func place(im *Image, b Box, fit, align string) *Picture {
	iw, ih := float64(im.W), float64(im.H)
	if iw <= 0 || ih <= 0 {
		iw, ih = b.W, b.H
	}
	switch fit {
	case "fill", "100% 100%":
		return &Picture{X: b.X, Y: b.Y, W: b.W, H: b.H, Image: im}
	case "cover":
		s := max(b.W/iw, b.H/ih)
		w, h := iw*s, ih*s
		return &Picture{X: b.X + (b.W-w)/2, Y: b.Y + (b.H-h)/2, W: w, H: h, Image: im, Clip: b}
	}
	s := min(b.W/iw, b.H/ih)
	w, h := iw*s, ih*s
	x := b.X + (b.W-w)/2
	switch align {
	case "left":
		x = b.X
	case "right":
		x = b.X + b.W - w
	}
	return &Picture{X: x, Y: b.Y + (b.H-h)/2, W: w, H: h, Image: im}
}

// fit places a picture of the theme in a region (object-fit: contain by
// default).
func (c *ctx) fit(im *Image, b Box, d theme.Decls, st textStyle) {
	mode := strings.ToLower(c.value(d, "object-fit"))
	if mode == "" {
		mode = "contain"
	}
	c.page.Items = append(c.page.Items, place(im, b, mode, st.align))
}

// fillImages divides a region between the slide's pictures, side by side.
func (c *ctx) fillImages(imgs []*deck.Image, b Box, d theme.Decls, st textStyle) {
	mode := strings.ToLower(c.value(d, "object-fit"))
	if mode == "" {
		mode = "contain"
	}
	gap := 16.0
	if v := c.value(d, "gap"); v != "" {
		gap, _ = theme.Length(v, theme.LengthBase{Em: st.size, Rem: c.rem, W: c.w, H: c.h})
	}
	n := float64(len(imgs))
	w := (b.W - gap*(n-1)) / n
	for i, im := range imgs {
		cell := Box{b.X + float64(i)*(w+gap), b.Y, w, b.H}
		pic := c.picture(im.Src)
		if pic == nil {
			c.page.Items = append(c.page.Items, c.placeholder(cell, im.Alt, st)...)
			continue
		}
		align := "center"
		if len(imgs) == 1 {
			align = st.align
		}
		c.page.Items = append(c.page.Items, place(pic, cell, mode, align))
	}
}

var placeholder = regexp.MustCompile(`\{([A-Za-z0-9_-]+)\}`)

// expand fills in a template; it reports false when the template has
// placeholders and all of them are empty.
func expand(tmpl string, vars map[string]string) (string, bool) {
	found, filled := false, false
	out := placeholder.ReplaceAllStringFunc(tmpl, func(m string) string {
		found = true
		v := vars[strings.ToLower(m[1:len(m)-1])]
		if v != "" {
			filled = true
		}
		return v
	})
	if found && !filled || strings.TrimSpace(out) == "" {
		return "", false
	}
	return out, true
}

// templateInlines turns a template's text into inlines; \A (or \n) is a
// line break.
func templateInlines(s string) []deck.Inline {
	s = strings.ReplaceAll(s, `\A `, "\n")
	s = strings.ReplaceAll(s, `\A`, "\n")
	s = strings.ReplaceAll(s, `\n`, "\n")
	s = strings.Trim(s, "\n")
	for strings.Contains(s, "\n\n") {
		s = strings.ReplaceAll(s, "\n\n", "\n")
	}
	var out []deck.Inline
	for i, l := range strings.Split(s, "\n") {
		if i > 0 {
			out = append(out, deck.Inline{Break: true})
		}
		if l != "" {
			out = append(out, deck.Inline{Text: l})
		}
	}
	return out
}

// Document is a deck with its theme.
type Document struct {
	Deck     *deck.Deck
	Theme    *theme.Theme
	Dir      string
	Warnings []string // of the theme
}

// Open parses a deck and loads its theme; dir is the deck's folder.
func (r *Renderer) Open(src, dir string) *Document {
	d := deck.Parse(src)
	th := theme.Load(d.Meta["theme"], dir)
	doc := &Document{Deck: d, Theme: th, Dir: dir}
	doc.Warnings = append(doc.Warnings, th.Warnings...)
	doc.Warnings = append(doc.Warnings, r.Prepare(th)...)
	return doc
}

// Pages lays out all slides.
func (r *Renderer) Pages(doc *Document) []*Page {
	var pages []*Page
	for i := range doc.Deck.Slides {
		pages = append(pages, r.Slide(doc.Deck, doc.Theme, i, doc.Dir))
	}
	return pages
}
