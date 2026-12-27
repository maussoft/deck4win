package doc

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/maussoft/deck4win/internal/deck"
)

// Part converts a text column of a slide between Markdown and RTF. A picture
// is a marker in the text, that can be typed and changed as well:
//
//	[picture: chart.svg, height: 5 lines]
//
// The height is "auto" for what the text leaves free. A picture that was
// pasted with text is saved in the folder of the deck (or embedded, when the
// deck has no folder yet).
type Part struct {
	Dir   string
	Embed bool              // the deck has no file yet: new pictures are embedded
	known map[string]source // by the name in the marker
}

// source is where a picture came from. The marker does not have the
// description of a picture.
type source struct{ link, alt string }

// RTF reads Markdown and writes it as an RTF document.
func (p *Part) RTF(markdown string) []byte {
	d := readMarkdown([]byte(markdown), p.Dir, true)
	walkRuns(d.Blocks, func(r *Run) {
		if r.Image != nil {
			r.Text, r.Image = p.marker(r.Image), nil
		}
	})
	return WriteRTF(d)
}

// Markers returns the markers of the pictures in Markdown.
func (p *Part) Markers(markdown string) []string {
	var out []string
	walkRuns(readMarkdown([]byte(markdown), p.Dir, true).Blocks, func(r *Run) {
		if r.Image != nil {
			out = append(out, p.marker(r.Image))
		}
	})
	return out
}

// Markdown reads an RTF document and writes it as Markdown.
func (p *Part) Markdown(rtf []byte) (string, error) {
	d, err := ReadRTF(rtf)
	if err != nil {
		return "", err
	}
	var saveNew ImageSaver = DataImageSaver
	if p.Dir != "" && !p.Embed {
		saveNew = FileImageSaver(filepath.Join(p.Dir, "picture.md"))
	}
	save := func(img *Image) (string, error) {
		if img.Data == nil {
			return img.Src, nil // it was a marker
		}
		return saveNew(img)
	}
	p.unmark(d.Blocks)
	d.Blocks = ownParagraphs(d.Blocks)
	md, err := WriteMarkdownPart(d, save)
	return strings.TrimRight(string(md), "\n"), err
}

const embedded = "embedded "

// marker is the text that stands for a picture.
func (p *Part) marker(im *Image) string {
	name := im.Src
	if strings.HasPrefix(name, "data:") {
		sum := sha256.Sum256([]byte(name))
		name = embedded + hex.EncodeToString(sum[:4])
	} else if path, err := url.PathUnescape(name); err == nil && PictureLink(path) == name && !strings.ContainsAny(path, "[],\r\n") {
		name = path
	} else {
		name = strings.NewReplacer("[", "%5B", "]", "%5D", ",", "%2C").Replace(name)
	}
	if p.known == nil {
		p.known = map[string]source{}
	}
	p.known[name] = source{im.Src, im.Alt}
	height := "auto"
	if im.Lines > 0 {
		height = deck.FormatLines(im.Lines)
	}
	return "[picture: " + name + ", height: " + height + "]"
}

var markerText = regexp.MustCompile(`(?i)\[picture:\s*([^\[\],\r\n]*[^\[\],\s])\s*(?:,\s*(?:height:)?([^\[\]\r\n]*))?\]`)

// picture is what a marker with a name and a height stands for.
func (p *Part) picture(name, height string) *Image {
	src, ok := p.known[name]
	if !ok {
		if strings.HasPrefix(name, embedded) {
			return nil // of another deck
		}
		src.link = PictureLink(name)
		if strings.Contains(name, "%") {
			src.link = strings.NewReplacer("%25", "%").Replace(src.link) // it is a link already
		}
		base := filepath.Base(filepath.ToSlash(name))
		src.alt = strings.TrimSuffix(base, filepath.Ext(base))
	}
	return &Image{Src: src.link, Alt: src.alt, Lines: deck.ParseLines(height)}
}

// unmark puts pictures where their markers are, also when a part of a marker
// has another look.
func (p *Part) unmark(blocks []Block) {
	for _, b := range blocks {
		switch v := b.(type) {
		case *Paragraph:
			if !v.Code {
				v.Runs = p.unmarkRuns(v.Runs)
			}
		case *Table:
			for _, row := range v.Rows {
				for _, c := range row.Cells {
					p.unmark(c.Blocks)
				}
			}
		}
	}
}

func (p *Part) unmarkRuns(runs []Run) []Run {
	var all strings.Builder
	for _, r := range runs {
		if r.Image != nil {
			all.WriteByte('\n') // no marker goes across a picture
		} else {
			all.WriteString(r.Text)
		}
	}
	text := all.String()
	found := markerText.FindAllStringSubmatchIndex(text, -1)
	if len(found) == 0 {
		return runs
	}
	// cut returns the runs of a part of the text.
	cut := func(from, to int) []Run {
		var out []Run
		at := 0
		for _, r := range runs {
			n := len(r.Text)
			if r.Image != nil {
				n = 1
			}
			a, b := max(from, at)-at, min(to, at+n)-at
			at += n
			if a >= b {
				continue
			}
			if r.Image == nil {
				r.Text = r.Text[a:b]
			}
			out = append(out, r)
		}
		return out
	}
	var out []Run
	done := 0
	for _, m := range found {
		height := ""
		if m[4] >= 0 {
			height = text[m[4]:m[5]]
		}
		im := p.picture(text[m[2]:m[3]], height)
		if im == nil {
			continue
		}
		out = append(out, cut(done, m[0])...)
		out = append(out, Run{Image: im})
		done = m[1]
	}
	return append(out, cut(done, len(text))...)
}

func walkRuns(blocks []Block, f func(*Run)) {
	for _, b := range blocks {
		switch v := b.(type) {
		case *Paragraph:
			for i := range v.Runs {
				f(&v.Runs[i])
			}
		case *Table:
			for _, row := range v.Rows {
				for _, c := range row.Cells {
					walkRuns(c.Blocks, f)
				}
			}
		}
	}
}

// ownParagraphs gives the pictures in the text paragraphs of their own: a
// slide shows those, and of a picture within a line only the description.
func ownParagraphs(blocks []Block) []Block {
	var out []Block
	for _, b := range blocks {
		p, ok := b.(*Paragraph)
		if ok && !p.Code && onlyImages(p) {
			// Not an item of a list or a heading: those show no pictures.
			out = append(out, &Paragraph{Runs: p.Runs})
			continue
		}
		if !ok || p.List != nil || p.Heading > 0 || p.Quote || p.Code || p.Rule || !hasImage(p) {
			out = append(out, b)
			continue
		}
		var runs []Run
		picture := false
		flush := func() {
			for len(runs) > 0 && runs[0].Image == nil && strings.TrimSpace(runs[0].Text) == "" {
				runs = runs[1:]
			}
			if len(runs) > 0 {
				q := *p
				q.Runs = append([]Run(nil), runs...)
				if first := &q.Runs[0]; first.Image == nil {
					first.Text = strings.TrimLeft(first.Text, " \n")
				}
				if last := &q.Runs[len(q.Runs)-1]; last.Image == nil {
					last.Text = strings.TrimRight(last.Text, " \n")
				}
				out = append(out, &q)
			}
			runs = nil
		}
		for _, r := range p.Runs {
			blank := r.Image == nil && strings.TrimSpace(r.Text) == ""
			if is := r.Image != nil; is != picture && !blank {
				flush()
				picture = is
			}
			runs = append(runs, r)
		}
		flush()
	}
	return out
}

func onlyImages(p *Paragraph) bool {
	for _, r := range p.Runs {
		if r.Image == nil && strings.TrimSpace(r.Text) != "" {
			return false
		}
	}
	return hasImage(p)
}
