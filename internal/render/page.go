// Package render lays out the slides of a deck with a theme: it places the
// content of each slide in the regions of its layout and gives pages of
// positioned text, boxes and pictures. The preview, the presentation, the
// PNG export (package raster) and the PDF export (package pdf) all draw
// these pages, so they look the same.
package render

import (
	"image/color"

	"github.com/maussoft/deck4win/internal/fonts"
)

// Page is a laid out slide, in CSS pixels of the slide size.
type Page struct {
	W, H     float64
	Items    []Item
	Layout   string
	Notes    []string
	Warnings []string
	// Transition is how the slide comes in when presenting: "" (or none),
	// fade, push, wipe or zoom, taking Duration seconds.
	Transition string
	Duration   float64
	// Steps is the number of build steps: the items of lists that build
	// appear one by one. Step holds the step an item appears at; items
	// that are not in it are there from the start.
	Steps int
	Step  map[Item]int
	// Build is how an item comes in at its step: appear, fade or slide.
	Build string
}

// StepBox is the box around the items that come in at a build step, empty
// when there are none.
func (p *Page) StepBox(step int) Box {
	var b Box
	add := func(x, y, w, h float64) {
		if b.Empty() {
			b = Box{x, y, w, h}
			return
		}
		x2, y2 := max(b.X+b.W, x+w), max(b.Y+b.H, y+h)
		b.X, b.Y = min(b.X, x), min(b.Y, y)
		b.W, b.H = x2-b.X, y2-b.Y
	}
	for it, s := range p.Step {
		if s != step {
			continue
		}
		switch v := it.(type) {
		case *Rect:
			add(v.X, v.Y, v.W, v.H)
		case *Picture:
			add(v.X, v.Y, v.W, v.H)
		case *Text:
			// Y is the baseline: the box reaches a size up and a third down.
			w := 0.0
			for _, r := range v.Text {
				if v.Face.Font != nil {
					w += v.Face.Font.Advance(r) * v.Size
				} else {
					w += v.Size * 0.6
				}
				w += v.Spacing
			}
			add(v.X, v.Y-v.Size, w, v.Size*1.35)
		}
	}
	return b
}

// At returns the page as it is shown at a build step: 0 before the first
// item has appeared, Steps with everything.
func (p *Page) At(step int) *Page {
	if step >= p.Steps || len(p.Step) == 0 {
		return p
	}
	c := *p
	c.Items = nil
	for _, it := range p.Items {
		if p.Step[it] <= step {
			c.Items = append(c.Items, it)
		}
	}
	return &c
}

// Item is one of the types below.
type Item interface{ item() }

type (
	// Rect is a filled box, with rounded corners when Radius > 0.
	Rect struct {
		X, Y, W, H, Radius float64
		Fill               color.NRGBA
	}
	// Text is a run of text in one font; Y is the baseline.
	Text struct {
		X, Y    float64
		Face    fonts.Face
		Size    float64
		Color   color.NRGBA
		Text    string
		Spacing float64 // letter-spacing, added after each character
	}
	// Picture draws a picture stretched to its box; Clip, when not empty,
	// limits what is drawn of it (for object-fit: cover).
	Picture struct {
		X, Y, W, H float64
		Image      *Image
		Clip       Box
	}
	// Link makes a box clickable in PDF.
	Link struct {
		X, Y, W, H float64
		URL        string
	}
)

// Box is a rectangle.
type Box struct{ X, Y, W, H float64 }

// Empty tells whether a box has no area.
func (b Box) Empty() bool { return b.W <= 0 || b.H <= 0 }

func (*Rect) item()    {}
func (*Text) item()    {}
func (*Picture) item() {}
func (*Link) item()    {}

// translate moves items.
func translate(items []Item, dx, dy float64) {
	if dx == 0 && dy == 0 {
		return
	}
	for _, it := range items {
		switch v := it.(type) {
		case *Rect:
			v.X += dx
			v.Y += dy
		case *Text:
			v.X += dx
			v.Y += dy
		case *Picture:
			v.X += dx
			v.Y += dy
			if !v.Clip.Empty() {
				v.Clip.X += dx
				v.Clip.Y += dy
			}
		case *Link:
			v.X += dx
			v.Y += dy
		}
	}
}
