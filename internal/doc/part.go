package doc

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
)

// Part converts a text column of a slide between Markdown and RTF. A picture
// is a marker in the text, that can be typed and changed as well:
//
//	[picture: chart.svg, height: 5 lines, align: bottom]
//
// A picture that was pasted with text is saved in the folder of the deck (or embedded, when the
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
	align := im.Style.Align
	if align == "" {
		align = "bottom"
	}
	return "[picture: " + name + ", height: " + im.Style.Height() + ", align: " + align + "]"
}

var markerText = regexp.MustCompile(`(?i)\[picture:\s*([^\[\],\r\n]*[^\[\],\s])\s*(?:,([^\[\]\r\n]*))?\]`)

// picture is what a marker with a name and a style stands for.
func (p *Part) picture(name, style string) *Image {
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
	im := &Image{Src: src.link, Alt: src.alt}
	im.Style.Style(style)
	return im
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
		style := ""
		if m[4] >= 0 {
			style = text[m[4]:m[5]]
		}
		im := p.picture(text[m[2]:m[3]], style)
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
