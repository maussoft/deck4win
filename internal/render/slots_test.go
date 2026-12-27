package render

import (
	"testing"

	"github.com/maussoft/deck4win/internal/deck"
	"github.com/maussoft/deck4win/internal/theme"
)

func TestLayoutSlots(t *testing.T) {
	th := theme.Load("default", "")
	for name, want := range map[string]deck.Slots{
		"title-only":           {},
		"title-and-content":    {Body: true},
		"section-header":       {Body: true},
		"comparison":           {Parts: 2},
		"content-with-caption": {Parts: 2},
		"three-content":        {Parts: 3},
		"image":                {Body: true, Pictures: true, Max: 1},
		"image-left":           {Body: true, Pictures: true, Max: 1, PicturesLeft: true},
		"image-right":          {Body: true, Pictures: true, Max: 1},
		"picture-with-caption": {Body: true, Pictures: true, Max: 1},
	} {
		if got := LayoutSlots(th, name); got != want {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
}

func TestPictureRow(t *testing.T) {
	r := New()
	p, warning := r.PictureRow([]*deck.Image{{Src: "landscape.jpg"}, {Src: "chart.svg"}}, "../../examples", 400, 100)
	if len(p.Items) != 2 || warning != "" {
		t.Fatalf("%d items, %q", len(p.Items), warning)
	}
	for _, it := range p.Items {
		if v := it.(*Picture); v.X < 0 || v.X+v.W > 400.01 || v.H > 100.01 {
			t.Errorf("outside the page: %+v", v)
		}
	}
	if _, warning = r.PictureRow([]*deck.Image{{Src: "gone.png"}}, "../../examples", 400, 100); warning == "" {
		t.Error("no warning for a picture that is not there")
	}
}
