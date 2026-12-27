package render

import (
	"testing"

	"github.com/maussoft/deck4win/internal/deck"
	"github.com/maussoft/deck4win/internal/theme"
)

func TestChooseLayout(t *testing.T) {
	d := deck.Parse("# T\n\n---\n\n## H\n\n---\n\na\n\n***\n\nb\n\n---\n\na\n\n***\n\nb\n\n***\n\nc\n\n---\n\na\n\n***\n\nb\n\n***\n\nc\n\n***\n\nd\n\n---\n\n![x](x.png)\n\n---\n\n![x](x.png)\n\ntext\n\n---\n\n> q\n\n---\n\ntext\n\n---\nlayout: two-content\n---\n\ntext\n\n---\nlayout: nope\n---\n\ntext\n")
	want := []string{"title-slide", "section-header", "two-content", "three-content", "two-content", "image", "image-right", "quote", "title-and-content", "two-content", "title-and-content"}
	if len(d.Slides) != len(want) {
		t.Fatalf("%d slides", len(d.Slides))
	}
	for _, name := range theme.Builtin() {
		th := theme.Load(name, "")
		for i, w := range want {
			got, warning := ChooseLayout(d, th, i)
			if got != w || (warning != "") != (i == len(want)-1) {
				t.Errorf("%s, slide %d: got %q (%s), want %q", name, i+1, got, warning, w)
			}
		}
	}
}
