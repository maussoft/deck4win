package theme

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBuiltin(t *testing.T) {
	for _, name := range Builtin() {
		th := Load(name, "")
		if len(th.Warnings) > 0 {
			t.Errorf("%s: %v", name, th.Warnings)
		}
		for _, l := range []string{"title-and-content", "title-slide", "section-header", "two-content", "image-right", "image", "quote", "blank"} {
			if !th.Has(l) {
				t.Errorf("%s has no layout %s", name, l)
			}
		}
	}
}

func TestLayoutGroups(t *testing.T) {
	th := Parse(`@import "default";
@layout big extends quote { .body { left: 0; } }
@layout title-slide { color: red; }`, "")
	want := []LayoutGroup{
		{"PowerPoint", []string{"title-slide", "title-and-content", "section-header", "two-content", "comparison", "title-only", "blank", "content-with-caption", "picture-with-caption"}},
		{"Marp", []string{"image", "image-left", "image-right", "lead"}},
		{"More", []string{"three-content", "quote"}},
		{"", []string{"big"}},
	}
	if got := th.LayoutGroups(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestResolve(t *testing.T) {
	th := Parse(`
@slide { --c: #102030; color: var(--c); width: 1000px; }
h1 { font-size: 40px; }
.footer { content: "{footer}"; left: 0; }
@layout base {
  for: any;
  .body { content: body; left: 10%; }
  .title h1 { color: red; }
}
@layout child extends base {
  .body { left: 20%; }
  .footer { display: none; }
  h1 { font-size: 50px; }
}`, "")
	if len(th.Warnings) > 0 {
		t.Fatal(th.Warnings)
	}
	l := th.Resolve("child")
	if len(l.Regions) != 1 || l.Regions[0].Name != "body" || l.Regions[0].Decls["left"] != "20%" {
		t.Errorf("regions %+v", l.Regions)
	}
	if l.Value(l.Slide, "color") != "#102030" {
		t.Errorf("var: %q", l.Value(l.Slide, "color"))
	}
	if d := l.Element("title", "h1"); d["font-size"] != "50px" || d["color"] != "red" {
		t.Errorf("h1 in title: %v", d)
	}
}

func TestLocalThemeWins(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "dark.css"), []byte(`@import "dark"; @slide { --accent: #ff0000; }`), 0o644)
	th := Load("dark", dir)
	if th.Source != filepath.Join(dir, "dark.css") || len(th.Warnings) > 0 || !th.Has("title-slide") {
		t.Errorf("source %s, warnings %v", th.Source, th.Warnings)
	}
	if v := th.Resolve("title-and-content").Vars["--accent"]; v != "#ff0000" {
		t.Errorf("accent %q", v)
	}
}

func TestValues(t *testing.T) {
	if c, ok := Color("rgba(0, 0, 0, 0.5)"); !ok || c.A != 128 {
		t.Errorf("rgba %v", c)
	}
	if x, ok := Length("50%", LengthBase{Pct: 300}); !ok || x != 150 {
		t.Errorf("%% %v", x)
	}
}
