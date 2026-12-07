package deckfile

import (
	"strings"
	"testing"
	"time"
)

func TestParsePath(t *testing.T) {
	for _, bad := range []string{"", "/abs.md", "a/../b.md", "../x.md", "a//b.md", "a\\b.md", "c:x.md", "dir/", "./a.md"} {
		if _, err := ParsePath(bad); err == nil {
			t.Errorf("%q is accepted", bad)
		}
	}
	for _, good := range []string{"index.md", "slides/a b.md", "media/ü.png"} {
		if _, err := ParsePath(good); err != nil {
			t.Errorf("%q: %v", good, err)
		}
	}
}

func TestResolveAndRel(t *testing.T) {
	s := MustPath("slides/intro.md")
	for link, want := range map[string]string{
		"../media/a%20b.png":  "media/a b.png",
		"pic.png#frag":        "slides/pic.png",
		"./other.md":          "slides/other.md",
		"../index.md?x=1":     "index.md",
		"../../out.png":       "",
		"/abs.png":            "",
		"https://example.com": "",
		"mailto:a@b.c":        "",
	} {
		got, err := s.Resolve(link)
		if want == "" {
			if err == nil {
				t.Errorf("%s resolves to %s", link, got)
			}
			continue
		}
		if err != nil || got.String() != want {
			t.Errorf("%s: %s, %v; want %s", link, got, err, want)
		}
	}
	if r := s.Rel(MustPath("media/a b.png")); r != "../media/a%20b.png" {
		t.Errorf("rel %s", r)
	}
	if r := IndexPath.Rel(s); r != "slides/intro.md" {
		t.Errorf("rel %s", r)
	}
	if r := s.Rel(MustPath("slides/x.md")); r != "x.md" {
		t.Errorf("rel %s", r)
	}
}

func valid() *Deck {
	title, options := MustPath("slides/title.md"), MustPath("slides/options.md")
	chart := MustPath("media/chart.svg")
	return &Deck{
		Meta: DeckMeta{
			Title:    "Quarterly review",
			Lang:     "en-GB",
			Theme:    ThemeRef{Name: "brand"},
			Defaults: SlideMeta{Transition: Transition{Kind: TransitionFade, Duration: 300 * time.Millisecond}},
			Values:   []Value{{"event", "All hands"}},
		},
		Sections: []*Section{
			{Slides: []SlideRef{{File: title, Label: "Quarterly review"}}},
			{Title: "Results", Level: 2, Slides: []SlideRef{{File: options, Label: "Two options"}}},
		},
		Slides: map[Path]*Slide{
			title: {File: title, Title: &Heading{1, "Quarterly review"}, Parts: []Part{{"Where we are"}}},
			options: {
				File:  options,
				Meta:  SlideMeta{Layout: "two-content", Build: BuildSlide, Footer: Text{Set: true}, Notes: "Left first."},
				Title: &Heading{2, "Two options"},
				Parts: []Part{{"- Keep it"}, {"![Chart](../media/chart.svg)\n\nSee [the title](title.md)."}},
			},
		},
		Media: map[Path]*Media{
			chart: NewMedia(chart, []byte("<svg/>")),
		},
		Themes:    map[string]*Theme{"brand": brandTheme()},
		Thumbnail: []byte("\x89PNG\r\n\x1a\n..."),
	}
}

func TestValid(t *testing.T) {
	d := valid()
	if errs := d.Validate(); errs != nil {
		t.Fatal(Err(errs))
	}
	if u := d.Unused(); len(u) != 0 {
		t.Errorf("unused %v", u)
	}
	refs := d.Slides[MustPath("slides/options.md")].References()
	if len(refs) != 2 || refs[0].File.String() != "media/chart.svg" || refs[1].File.String() != "slides/title.md" {
		t.Errorf("references %v", refs)
	}
}

func TestInvalid(t *testing.T) {
	options := MustPath("slides/options.md")
	for name, c := range map[string]struct {
		change func(d *Deck)
		want   string
	}{
		"missing picture": {func(d *Deck) { delete(d.Media, MustPath("media/chart.svg")) }, "not in the deck"},
		"listed twice": {func(d *Deck) {
			d.Sections[1].Slides = append(d.Sections[1].Slides, SlideRef{File: options})
		}, "listed twice"},
		"not listed": {func(d *Deck) { d.Sections[1].Slides = nil }, "not listed"},
		"no theme":   {func(d *Deck) { d.Meta.Theme = ThemeRef{} }, "no theme"},
		"css as media": {func(d *Deck) {
			p := MustPath("media/x.css")
			d.Media[p] = NewMedia(p, nil)
		}, "belongs in a theme"},
		"theme imports a theme not carried": {func(d *Deck) {
			css := d.Themes["brand"].Files[ThemeStylePath]
			css.Data = append([]byte(`@import "base";`), css.Data...)
		}, `imports "base"`},
		"theme in the wrong folder": {func(d *Deck) { d.Themes["other"] = d.Themes["brand"] }, "in the folder of"},
		"builtin carried": {func(d *Deck) {
			t := brandTheme()
			t.Meta.Name = "default"
			d.Themes["default"] = t
		}, "built-in"},
		"part break": {func(d *Deck) {
			d.Slides[options].Parts[0].Markdown = "a\n\n***\n\nb"
		}, "part break"},
		"heading as title": {func(d *Deck) {
			s := d.Slides[options]
			s.Title = nil
			s.Parts[0].Markdown = "## Looks like a title"
		}, "read as the title"},
		"duration without transition": {func(d *Deck) {
			d.Slides[options].Meta.Transition = Transition{Duration: time.Second}
		}, "duration without"},
		"layout for deck": {func(d *Deck) { d.Meta.Defaults.Layout = "lead" }, "for one slide"},
		"case clash": {func(d *Deck) {
			p := MustPath("Media/Chart.svg")
			d.Media[p] = NewMedia(p, nil)
		}, "the same name"},
		"known key as value": {func(d *Deck) { d.Meta.Values = append(d.Meta.Values, Value{"footer", "x"}) }, "field of its own"},
		"unset text":         {func(d *Deck) { d.Slides[options].Meta.Header = Text{Text: "x"} }, "not set has text"},
		"bad thumbnail":      {func(d *Deck) { d.Thumbnail = []byte("GIF89a") }, "not a PNG"},
		"wrong kind": {func(d *Deck) {
			m := d.Media[MustPath("media/chart.svg")]
			m.Kind = MediaFont
		}, "its name says"},
	} {
		d := valid()
		c.change(d)
		err := Err(d.Validate())
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

func TestParseBuild(t *testing.T) {
	for in, want := range map[string]Build{"yes": BuildFade, "no": BuildNone, "Slide": BuildSlide, "appear": BuildAppear} {
		if got, err := ParseBuild(in); err != nil || got != want {
			t.Errorf("%s: %v, %v", in, got, err)
		}
	}
	if _, err := ParseBuild("wobble"); err == nil {
		t.Error("wobble is accepted")
	}
}

func TestUnused(t *testing.T) {
	d := valid()
	extra := MustPath("media/old.png")
	d.Media[extra] = NewMedia(extra, nil)
	if u := d.Unused(); len(u) != 1 || u[0] != extra {
		t.Errorf("unused %v", u)
	}
}

func brandTheme() *Theme {
	css := MustPath("theme.css")
	layouts, logo, font := MustPath("layouts.css"), MustPath("media/logo.svg"), MustPath("fonts/Inter.ttf")
	return &Theme{
		Meta: ThemeMeta{Name: "brand", Version: "1.2.0", License: "CC-BY-4.0"},
		Files: map[Path]*Media{
			css: NewMedia(css, []byte(`@import "default";
@import "layouts.css";
/* url(not-there.png) in a comment */
@font-face { font-family: "Inter"; src: url(fonts/Inter.ttf); }
.logo { content: url("media/logo.svg"); }
.dot { background: url(data:image/png;base64,AAAA); }`)),
			layouts: NewMedia(layouts, []byte(`@layout big { .body { content: body; } }`)),
			logo:    NewMedia(logo, []byte("<svg/>")),
			font:    NewMedia(font, []byte("ttf")),
		},
	}
}

func TestTheme(t *testing.T) {
	th := brandTheme()
	if errs := th.Validate(); errs != nil {
		t.Fatal(Err(errs))
	}
	if imp := th.Imports(); len(imp) != 1 || imp[0] != "default" {
		t.Errorf("imports %v", imp)
	}
	if refs := th.References(); len(refs) != 3 {
		t.Errorf("references %v", refs)
	}
	lic := MustPath("fonts/OFL.txt")
	th.Files[lic] = NewMedia(lic, nil)
	if u := th.Unused(); len(u) != 1 || u[0] != lic {
		t.Errorf("unused %v", u)
	}
	for name, c := range map[string]struct {
		change func(*Theme)
		want   string
	}{
		"bad version":  {func(t *Theme) { t.Meta.Version = "1.2" }, "major.minor.patch"},
		"no theme.css": {func(t *Theme) { delete(t.Files, ThemeStylePath) }, "theme.css: missing"},
		"missing picture": {func(t *Theme) {
			delete(t.Files, MustPath("media/logo.svg"))
		}, "media/logo.svg is not in the theme"},
		"otf font": {func(t *Theme) {
			p := MustPath("fonts/x.otf")
			t.Files[p] = NewMedia(p, nil)
		}, "TrueType"},
		"out of the package": {func(t *Theme) {
			css := t.Files[ThemeStylePath]
			css.Data = append(css.Data, []byte(".x { background: url(../outside.png); }")...)
		}, "not a file of the theme"},
		"web url": {func(t *Theme) {
			css := t.Files[ThemeStylePath]
			css.Data = append(css.Data, []byte(".x { background: url(https://example.com/a.png); }")...)
		}, "not a file of the theme"},
		"reserved name": {func(t *Theme) { t.Files[ThemeIndexPath] = NewMedia(ThemeIndexPath, nil) }, "a file of its own"},
		"import a picture": {func(t *Theme) {
			css := t.Files[ThemeStylePath]
			css.Data = append([]byte(`@import "media/logo.svg";`), css.Data...)
		}, "is picture"},
	} {
		th := brandTheme()
		c.change(th)
		err := Err(th.Validate())
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}
