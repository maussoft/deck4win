package theme

import (
	"reflect"
	"strings"
	"testing"
)

func TestStyles(t *testing.T) {
	th := Parse(`
@layout child extends base {
  .images { width: 500px; }
  @style narrow { .images { left: 10px; } }
  @style dark { background: black; .images { width: 1px; } }
}
@layout base {
  for: any;
  .images { left: 0; width: 640px; }
  p { color: red; }
  .narrow { left: 5px; }
  @style narrow { .images { width: 420px; } p, .images h1 { color: blue; } }
  @style wide { }
}`, t.TempDir())
	if len(th.Warnings) > 0 {
		t.Fatal(th.Warnings)
	}
	if got := th.Styles("base"); !reflect.DeepEqual(got, []string{"narrow", "wide"}) {
		t.Errorf("base: %q", got)
	}
	if got := th.Styles("child"); !reflect.DeepEqual(got, []string{"narrow", "wide", "dark"}) {
		t.Errorf("child: %q", got)
	}
	if got := th.Layouts(); !reflect.DeepEqual(got, []string{"child", "base"}) {
		t.Errorf("layouts: %q", got)
	}
	for _, c := range []struct{ layout, styles, left, width, color, bg string }{
		{"base", "", "0", "640px", "red", ""},
		{"base", "wide", "0", "640px", "red", ""},
		{"base", "narrow", "0", "420px", "blue", ""},
		{"base", "nope", "0", "640px", "red", ""},
		{"child", "", "0", "500px", "red", ""},
		{"child", "narrow", "10px", "420px", "blue", ""},
		{"child", "dark narrow", "10px", "1px", "blue", "black"},
	} {
		l := th.Resolve(c.layout, strings.Fields(c.styles)...)
		d := l.Regions[0].Decls
		if d["left"] != c.left || d["width"] != c.width || l.Element("", "p")["color"] != c.color || l.Slide["background"] != c.bg {
			t.Errorf("%s %s: %v %v %v", c.layout, c.styles, d, l.Element("", "p"), l.Slide)
		}
	}
	for css, want := range map[string]string{
		"@layout a { for: any; @style { } }":               "expected @style and a name",
		"@layout a { for: any; @style 33% { } }":           "expected @style and a name",
		"@layout a { for: any; @style b { for: quote; } }": "for is for a layout",
		"@layout a { for: any; @other b { } }":             "unknown at-rule",
		"@layout a { for: any; } @style b { }":             "@style is only allowed in @layout",
		"@layout a { for: any; @style b { .c .d { } } }":   "unsupported selector",
	} {
		if w := strings.Join(Parse(css, t.TempDir()).Warnings, " "); !strings.Contains(w, want) {
			t.Errorf("%s: warnings %q", css, w)
		}
	}
}
