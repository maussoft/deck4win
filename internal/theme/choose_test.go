package theme

import (
	"strings"
	"testing"
)

func TestLayoutFor(t *testing.T) {
	own := Parse(`@import "default";
@layout cover extends title-slide { for: first; }
@layout four extends two-content { for: parts-4; }`, "")
	small := Parse(`@layout main { color: red; } @layout words { for: quote, heading; }`, "")
	for _, c := range []struct {
		th    *Theme
		kinds string
		want  string
	}{
		{own, "first", "cover"}, // the theme wins from the one it imports
		{own, "parts-4 parts", "four"},
		{own, "parts-3 parts", "three-content"},
		{own, "parts-2 parts", "two-content"},
		{own, "", "title-and-content"},
		{small, "quote", "words"},
		{small, "first", "main"}, // nothing for any: the first layout
	} {
		if got := c.th.LayoutFor(strings.Fields(c.kinds)...); got != c.want {
			t.Errorf("%q: got %q, want %q", c.kinds, got, c.want)
		}
	}
	if len(own.Warnings) > 0 {
		t.Errorf("warnings: %v", own.Warnings)
	}
}

func TestLayoutWarnings(t *testing.T) {
	for css, want := range map[string]string{
		`@layout x { for: any, qoute; }`:        "unknown slides in for: qoute",
		`@layout x { color: red; }`:             "no @layout has for: any, so x is used",
		`@layout x extends title { for: any; }`: "x extends title, which the theme does not have",
	} {
		if w := Parse(css, "").Warnings; len(w) != 1 || !strings.Contains(w[0], want) {
			t.Errorf("%s: %v", css, w)
		}
	}
}

func TestLayoutTitle(t *testing.T) {
	for name, want := range map[string]string{"title-and-content": "Title and content", "quote": "Quote", "big_number": "Big number", "": ""} {
		if got := LayoutTitle(name); got != want {
			t.Errorf("%q: %q", name, got)
		}
	}
}
