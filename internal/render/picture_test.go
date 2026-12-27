package render

import (
	"testing"

	"github.com/maussoft/deck4win/internal/theme"
)

func TestLayoutPictures(t *testing.T) {
	r := New()
	for _, name := range theme.Builtin() {
		th := theme.Load(name, "")
		for _, l := range th.Layouts() {
			p := r.LayoutPicture(th, l)
			if len(p.Warnings) > 0 {
				t.Errorf("%s, %s: %v", name, l, p.Warnings)
			}
			if len(p.Items) < 2 {
				t.Errorf("%s, %s: the picture is empty", name, l)
			}
			for _, it := range p.Items {
				if b, ok := it.(*Rect); ok && (b.X < 0 || b.Y < 0 || b.X+b.W > p.W || b.Y+b.H > p.H) {
					t.Errorf("%s, %s: %+v is outside the slide", name, l, *b)
				}
			}
		}
	}
}

func TestLayoutPictureOfOwnTheme(t *testing.T) {
	th := theme.Parse(`@layout side { for: any; .pic { content: images; left: 50%; top: 0; width: 50%; height: 100%; } .body { content: body; left: 0; top: 0; width: 50%; height: 100%; } }`, "")
	p := New().LayoutPicture(th, "side")
	bars, pictures := 0, 0
	for _, it := range p.Items {
		switch it.(type) {
		case *Rect:
			bars++
		case *Picture:
			pictures++
		}
	}
	if bars != 4 || pictures != 1 {
		t.Errorf("got %d bars and %d pictures", bars, pictures)
	}
}
