// Package html writes laid out slides as one self-contained HTML file that
// plays the deck in a browser. Each slide is an inline SVG: text is drawn
// from the outlines of the fonts the layout measured (each glyph once, then
// reused), so the slides look as they do in the app and the PDF, with no
// fonts to install. An invisible copy of the text lies on top, so it can be
// selected and searched. Pictures are embedded as data URLs.
//
// The file plays in two windows: the display, for the audience, and the
// speaker view (S opens it), with the slide, the next slide, the speaker
// notes and a timer. Moving in either window moves the other, so the
// display follows the speaker.
package html

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/maussoft/deck4win/internal/fonts"
	"github.com/maussoft/deck4win/internal/render"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Write makes the HTML file of pages, with the speaker notes for the
// speaker view when notes is true. meta is the document meta of the deck:
// its title, author and lang go into the file.
func Write(pages []*render.Page, meta map[string]string, notes bool) ([]byte, error) {
	title, author, lang := meta["title"], meta["author"], meta["lang"]
	if len(pages) == 0 {
		return nil, fmt.Errorf("no slides")
	}
	w := &writer{
		glyphs: map[glyphKey]string{},
		images: map[*render.Image]string{},
	}
	var slides bytes.Buffer
	for i, p := range pages {
		w.page(&slides, i, p)
	}

	var b bytes.Buffer
	b.WriteString("<!DOCTYPE html>\n")
	if lang != "" {
		fmt.Fprintf(&b, "<html lang=\"%s\">\n", html.EscapeString(lang))
	} else {
		b.WriteString("<html>\n")
	}
	b.WriteString("<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	b.WriteString("<meta name=\"generator\" content=\"deck4win\">\n")
	if author != "" {
		fmt.Fprintf(&b, "<meta name=\"author\" content=\"%s\">\n", html.EscapeString(author))
	}
	if title == "" {
		title = "Slides"
	}
	fmt.Fprintf(&b, "<title>%s</title>\n", html.EscapeString(title))
	fmt.Fprintf(&b, "<style>\n@page { size: %spx %spx; margin: 0; }\n%s</style>\n</head>\n<body>\n", num(pages[0].W), num(pages[0].H), style)
	// The glyphs and the pictures, shared by all slides.
	b.WriteString("<svg class=\"defs\" aria-hidden=\"true\"><defs>\n")
	b.Write(w.defs.Bytes())
	b.WriteString("</defs></svg>\n")
	b.Write(slides.Bytes())
	// The speaker notes, for the speaker view.
	texts := make([]string, len(pages))
	for i, p := range pages {
		if notes {
			texts[i] = strings.Join(p.Notes, "\n\n")
		}
	}
	js, err := json.Marshal(texts) // escapes <, > and &, so it cannot end the script
	if err != nil {
		return nil, err
	}
	b.WriteString(chrome)
	fmt.Fprintf(&b, "<script type=\"application/json\" id=\"notes-data\">%s</script>\n<script>\n%s</script>\n</body>\n</html>\n", js, script)
	return b.Bytes(), nil
}

type glyphKey struct {
	font  *fonts.Font
	glyph uint16
}

type writer struct {
	defs   bytes.Buffer
	glyphs map[glyphKey]string // "" for glyphs without an outline
	images map[*render.Image]string
	clips  int
}

func (w *writer) page(b *bytes.Buffer, i int, p *render.Page) {
	fmt.Fprintf(b, "<svg class=\"slide\" id=\"slide-%d\" viewBox=\"0 0 %s %s\" xmlns=\"http://www.w3.org/2000/svg\"", i+1, num(p.W), num(p.H))
	if p.Transition != "" {
		fmt.Fprintf(b, " data-transition=\"%s\" data-duration=\"%s\"", html.EscapeString(p.Transition), num(p.Duration))
	}
	if p.Steps > 0 {
		fmt.Fprintf(b, " data-steps=\"%d\" data-build=\"%s\"", p.Steps, html.EscapeString(p.Build))
	}
	b.WriteString(">\n")
	fmt.Fprintf(b, "<rect width=\"%s\" height=\"%s\" fill=\"#fff\"/>\n", num(p.W), num(p.H))
	var text bytes.Buffer // the selectable copy, on top of everything
	for _, it := range p.Items {
		// An item of a list that builds is in a group of its step, in the
		// drawing and in the selectable copy.
		step := p.Step[it]
		mark, tmark := b.Len(), text.Len()
		open := fmt.Sprintf("<g data-step=\"%d\">", step)
		if step > 0 {
			b.WriteString(open)
			text.WriteString(open)
		}
		switch v := it.(type) {
		case *render.Rect:
			w.rect(b, v)
		case *render.Text:
			w.text(b, &text, v)
		case *render.Picture:
			w.picture(b, v)
		case *render.Link:
			if !strings.HasPrefix(v.URL, "#") {
				fmt.Fprintf(b, "<a href=\"%s\" target=\"_blank\" rel=\"noopener\"><rect class=\"link\" x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\"/></a>\n",
					html.EscapeString(v.URL), num(v.X), num(v.Y), num(v.W), num(v.H))
			}
		}
		if step > 0 {
			closeGroup(b, mark, len(open))
			closeGroup(&text, tmark, len(open))
		}
	}
	b.Write(text.Bytes())
	b.WriteString("</svg>\n")
}

// closeGroup ends a step group that was opened at mark, or takes it out
// again when nothing was written in it.
func closeGroup(b *bytes.Buffer, mark, open int) {
	if b.Len() == mark+open {
		b.Truncate(mark)
		return
	}
	b.WriteString("</g>\n")
}

func (w *writer) rect(b *bytes.Buffer, r *render.Rect) {
	if r.Fill.A == 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	fmt.Fprintf(b, "<rect x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\"", num(r.X), num(r.Y), num(r.W), num(r.H))
	if r.Radius > 0 {
		fmt.Fprintf(b, " rx=\"%s\"", num(min(r.Radius, r.W/2, r.H/2)))
	}
	b.WriteString(fill("fill", r.Fill))
	b.WriteString("/>\n")
}

func (w *writer) text(b, sel *bytes.Buffer, t *render.Text) {
	f := t.Face.Font
	if f == nil || t.Color.A == 0 || strings.TrimSpace(t.Text) == "" || f.UnitsPerEm <= 0 {
		return
	}
	k := t.Size / float64(f.UnitsPerEm)
	b.WriteString("<g")
	b.WriteString(fill("fill", t.Color))
	if t.Face.SynthBold {
		b.WriteString(fill("stroke", t.Color))
		fmt.Fprintf(b, " stroke-width=\"%s\" stroke-linejoin=\"round\"", num(0.03*float64(f.UnitsPerEm)))
	}
	b.WriteString(">")
	skew := ""
	if t.Face.SynthItalic {
		skew = " skewX(-11)"
	}
	x := t.X
	for _, r := range t.Text {
		if id := w.glyph(f, f.GlyphIndex(r)); id != "" && r != ' ' {
			fmt.Fprintf(b, "<use href=\"#%s\" transform=\"translate(%s %s)%s scale(%s)\"/>", id, num(x), num(t.Y), skew, numk(k))
		}
		x += f.Advance(r)*t.Size + t.Spacing
	}
	b.WriteString("</g>\n")
	// The copy for selecting and searching, stretched to the same width.
	fmt.Fprintf(sel, "<text class=\"sel\" x=\"%s\" y=\"%s\" font-size=\"%s\" textLength=\"%s\" lengthAdjust=\"spacingAndGlyphs\">%s</text>\n",
		num(t.X), num(t.Y), num(t.Size), num(max(x-t.X, 0.01)), html.EscapeString(t.Text))
}

// glyph returns the id of a glyph's path in the defs, adding it the first
// time. The path is in font units, with y down.
func (w *writer) glyph(f *fonts.Font, g uint16) string {
	if g == 0 {
		return ""
	}
	key := glyphKey{f, g}
	if id, ok := w.glyphs[key]; ok {
		return id
	}
	d := glyphPath(f, g)
	id := ""
	if d != "" {
		id = "g" + strconv.Itoa(len(w.glyphs)+1)
		fmt.Fprintf(&w.defs, "<path id=\"%s\" d=\"%s\"/>\n", id, d)
	}
	w.glyphs[key] = id
	return id
}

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

func glyphPath(f *fonts.Font, g uint16) string {
	sf := outline(f)
	if sf == nil {
		return ""
	}
	var buf sfnt.Buffer
	segs, err := sf.LoadGlyph(&buf, sfnt.GlyphIndex(g), fixed.I(f.UnitsPerEm), nil)
	if err != nil || len(segs) == 0 {
		return ""
	}
	var d strings.Builder
	pt := func(p fixed.Point26_6) {
		d.WriteString(numk(float64(p.X) / 64))
		d.WriteByte(' ')
		d.WriteString(numk(float64(p.Y) / 64))
	}
	for _, s := range segs {
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			if d.Len() > 0 {
				d.WriteByte('Z')
			}
			d.WriteByte('M')
			pt(s.Args[0])
		case sfnt.SegmentOpLineTo:
			d.WriteByte('L')
			pt(s.Args[0])
		case sfnt.SegmentOpQuadTo:
			d.WriteByte('Q')
			pt(s.Args[0])
			d.WriteByte(' ')
			pt(s.Args[1])
		case sfnt.SegmentOpCubeTo:
			d.WriteByte('C')
			pt(s.Args[0])
			d.WriteByte(' ')
			pt(s.Args[1])
			d.WriteByte(' ')
			pt(s.Args[2])
		}
	}
	d.WriteByte('Z')
	return d.String()
}

func (w *writer) picture(b *bytes.Buffer, p *render.Picture) {
	if p.W <= 0 || p.H <= 0 {
		return
	}
	id := w.image(p.Image)
	if id == "" {
		return
	}
	clip := ""
	if !p.Clip.Empty() {
		w.clips++
		cid := "c" + strconv.Itoa(w.clips)
		fmt.Fprintf(b, "<clipPath id=\"%s\"><rect x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\"/></clipPath>\n",
			cid, num(p.Clip.X), num(p.Clip.Y), num(p.Clip.W), num(p.Clip.H))
		clip = " clip-path=\"url(#" + cid + ")\""
	}
	// The picture is defined once at its natural size and scaled here.
	iw, ih := float64(max(p.Image.W, 1)), float64(max(p.Image.H, 1))
	fmt.Fprintf(b, "<g%s><use href=\"#%s\" transform=\"translate(%s %s) scale(%s %s)\"/></g>\n",
		clip, id, num(p.X), num(p.Y), numk(p.W/iw), numk(p.H/ih))
}

// image adds a picture to the defs once, as a data URL, and returns its id.
// GIFs are converted to PNG (a moving GIF would not match the other
// exports); SVG, PNG and JPEG are kept as they are.
func (w *writer) image(img *render.Image) string {
	if id, ok := w.images[img]; ok {
		return id
	}
	var mime string
	data := img.Data
	switch img.Format {
	case "svg":
		mime = "image/svg+xml"
	case "jpeg":
		mime = "image/jpeg"
	case "png":
		mime = "image/png"
	default:
		mime, data = "image/png", encode(img.Decoded())
	}
	id := ""
	if len(data) > 0 && img.W > 0 && img.H > 0 {
		id = "i" + strconv.Itoa(len(w.images)+1)
		fmt.Fprintf(&w.defs, "<image id=\"%s\" width=\"%d\" height=\"%d\" preserveAspectRatio=\"none\" href=\"data:%s;base64,%s\"/>\n",
			id, img.W, img.H, mime, base64.StdEncoding.EncodeToString(data))
	}
	w.images[img] = id
	return id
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

// fill gives a colour attribute, with its opacity when it has one.
func fill(attr string, c color.NRGBA) string {
	s := fmt.Sprintf(" %s=\"#%02x%02x%02x\"", attr, c.R, c.G, c.B)
	if c.A != 0xFF {
		s += fmt.Sprintf(" %s-opacity=\"%s\"", attr, numk(float64(c.A)/255))
	}
	return s
}

// num formats a coordinate in slide pixels, to a hundredth.
func num(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

// numk formats a scale factor or a font unit, to a hundred-thousandth.
func numk(v float64) string {
	return strconv.FormatFloat(math.Round(v*1e5)/1e5, 'f', -1, 64)
}

// The player: its style, its script and the parts of the page it uses.
var (
	//go:embed player.css
	style string
	//go:embed player.js
	script string
)

const chrome = `<div id="cover"></div>
<div id="counter"></div>
<div id="bar"><span id="pos"></span><span id="timer" title="Click to start again"></span><span id="clock"></span></div>
<div id="nextlabel">Next</div>
<div id="end">End of the deck</div>
<div id="notes"></div>
`
