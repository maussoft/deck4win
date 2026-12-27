package doc

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
)

// Part converts a column of a slide between Markdown and RTF. Pictures go
// into the RTF as pictures; when the RTF comes back, a picture that was in
// the Markdown gets its link back, and a new one is saved in the folder of
// the deck (or embedded, when the deck has no folder yet).
type Part struct {
	Dir   string
	Embed bool // the deck has no file yet: new pictures are embedded
	// Markers shows a picture in the text as [picture: name.png], for a
	// text box that cannot hold pictures.
	Markers bool
	srcs    map[[32]byte]source
	marked  map[string]source // by marker
}

// source is where a picture came from. The text box does not keep the
// description of a picture.
type source struct{ link, alt string }

// RTF reads Markdown and writes it as an RTF document.
func (p *Part) RTF(markdown string) []byte {
	d := ReadMarkdown([]byte(markdown), p.Dir)
	if p.srcs == nil {
		p.srcs = map[[32]byte]source{}
		p.marked = map[string]source{}
	}
	walkRuns(d.Blocks, func(r *Run) {
		if r.Image != nil && r.Image.Src != "" {
			src := source{r.Image.Src, r.Image.Alt}
			p.srcs[sha256.Sum256(r.Image.Data)] = src
			if p.Markers {
				r.Text, r.Image = p.marker(src), nil
			}
		}
	})
	return WriteRTF(d)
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
	d.Blocks = p.unmark(d.Blocks)
	save := func(img *Image) (string, error) {
		if img.Data == nil {
			return img.Src, nil // it was a marker
		}
		if src, ok := p.srcs[sha256.Sum256(img.Data)]; ok {
			if img.Alt == "" {
				img.Alt = src.alt
			}
			return src.link, nil
		}
		return saveNew(img)
	}
	d.Blocks = ownParagraphs(d.Blocks)
	md, err := WriteMarkdownPart(d, save)
	return strings.TrimRight(string(md), "\n"), err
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

// marker is the text that stands for a picture.
func (p *Part) marker(src source) string {
	name := src.link
	if strings.HasPrefix(name, "data:") {
		sum := sha256.Sum256([]byte(name))
		name = "embedded " + hex.EncodeToString(sum[:4])
	}
	m := "[picture: " + name + "]"
	p.marked[m] = src
	return m
}

// unmark puts the pictures back where their markers are.
func (p *Part) unmark(blocks []Block) []Block {
	if len(p.marked) == 0 {
		return blocks
	}
	for _, b := range blocks {
		switch v := b.(type) {
		case *Paragraph:
			var runs []Run
			for _, r := range v.Runs {
				for r.Image == nil {
					at, marker := -1, ""
					for m := range p.marked {
						if i := strings.Index(r.Text, m); i >= 0 && (at < 0 || i < at) {
							at, marker = i, m
						}
					}
					if at < 0 {
						break
					}
					if at > 0 {
						before := r
						before.Text = r.Text[:at]
						runs = append(runs, before)
					}
					src := p.marked[marker]
					runs = append(runs, Run{Link: r.Link, Image: &Image{Src: src.link, Alt: src.alt}})
					r.Text = r.Text[at+len(marker):]
				}
				if r.Image != nil || r.Text != "" {
					runs = append(runs, r)
				}
			}
			v.Runs = runs
		case *Table:
			for _, row := range v.Rows {
				for _, c := range row.Cells {
					p.unmark(c.Blocks)
				}
			}
		}
	}
	return blocks
}
