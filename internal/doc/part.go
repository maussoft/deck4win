package doc

import (
	"crypto/sha256"
	"path/filepath"
	"strings"
)

// Part converts a column of a slide between Markdown and RTF. Pictures go
// into the RTF as pictures; when the RTF comes back, a picture that was in
// the Markdown gets its link back, and a new one is saved in the folder of
// the deck (or embedded, when the deck has no folder yet).
type Part struct {
	Dir  string
	srcs map[[32]byte]string
}

// RTF reads Markdown and writes it as an RTF document.
func (p *Part) RTF(markdown string) []byte {
	d := ReadMarkdown([]byte(markdown), p.Dir)
	if p.srcs == nil {
		p.srcs = map[[32]byte]string{}
	}
	walkRuns(d.Blocks, func(r *Run) {
		if r.Image != nil && r.Image.Src != "" {
			p.srcs[sha256.Sum256(r.Image.Data)] = r.Image.Src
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
	if p.Dir != "" {
		saveNew = FileImageSaver(filepath.Join(p.Dir, "picture.md"))
	}
	save := func(img *Image) (string, error) {
		if src, ok := p.srcs[sha256.Sum256(img.Data)]; ok {
			return src, nil
		}
		return saveNew(img)
	}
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
