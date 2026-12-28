package deckfile

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/maussoft/deck4win/internal/deck"
)

// References returns the media a slide refers to: the pictures and the
// links to files of the deck in its parts, and its background. Links to
// the web are not references.
func (s *Slide) References() []MediaRef {
	var out []MediaRef
	add := func(link string) {
		if f, err := s.File.Resolve(link); err == nil {
			out = append(out, MediaRef{File: f, Link: link})
		}
	}
	for _, p := range s.Parts {
		for _, sl := range deck.Parse(p.Markdown).Slides {
			walk(sl.Blocks, func(b deck.Block) {
				switch v := b.(type) {
				case *deck.Image:
					add(v.Src)
				case *deck.Heading:
					links(v.Text, add)
				case *deck.Paragraph:
					links(v.Text, add)
				case *deck.Table:
					for _, c := range v.Head {
						links(c, add)
					}
					for _, r := range v.Rows {
						for _, c := range r {
							links(c, add)
						}
					}
				}
			})
		}
	}
	if s.Meta.Background.Picture != nil {
		out = append(out, *s.Meta.Background.Picture)
	}
	return out
}

func walk(blocks []deck.Block, f func(deck.Block)) {
	for _, b := range blocks {
		f(b)
		switch v := b.(type) {
		case *deck.Quote:
			walk(v.Blocks, f)
		case *deck.List:
			for _, it := range v.Items {
				walk(it.Blocks, f)
			}
		}
	}
}

func links(in []deck.Inline, add func(string)) {
	for _, r := range in {
		if r.Image != nil {
			add(r.Image.Src)
		}
		if r.Link != "" && !strings.HasPrefix(r.Link, "mailto:") {
			add(r.Link)
		}
	}
}

// Unused returns the media nothing refers to, sorted. Writers keep them; the app may offer to
// remove them.
func (d *Deck) Unused() []Path {
	used := map[Path]bool{}
	for _, r := range d.Order() {
		used[r.File] = true
	}
	if p := d.Meta.Defaults.Background.Picture; p != nil {
		used[p.File] = true
	}
	for _, s := range d.Slides {
		if used[s.File] {
			for _, r := range s.References() {
				used[r.File] = true
			}
		}
	}
	var out []Path
	for p := range d.Media {
		if !used[p] {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].p < out[j].p })
	return out
}

var (
	keyName    = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	layoutName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	styleNames = regexp.MustCompile(`^[a-z_][a-z0-9_-]*( [a-z_][a-z0-9_-]*)*$`)
	langTag    = regexp.MustCompile(`^[A-Za-z]{2,8}(-[A-Za-z0-9]{1,8})*$`)
	// knownKeys are the keys with a field of their own; Values may not
	// use them.
	knownKeys = map[string]bool{"title": true, "author": true, "date": true, "lang": true, "theme": true,
		"layout": true, "style": true, "transition": true, "build": true, "numbering": true, "background": true,
		"header": true, "footer": true, "notes": true, "split": true}
)

// Validate checks everything a deck must be, and returns all problems it
// finds, nil for a valid deck.
func (d *Deck) Validate() []error {
	v := &validator{d: d}
	v.files()
	v.themes()
	v.meta()
	v.index()
	for _, p := range sortedPaths(d.Slides) {
		v.slide(d.Slides[p])
	}
	return v.errs
}

type validator struct {
	d    *Deck
	errs []error
}

func (v *validator) fail(format string, args ...any) {
	v.errs = append(v.errs, fmt.Errorf(format, args...))
}

func sortedPaths[T any](m map[Path]T) []Path {
	out := make([]Path, 0, len(m))
	for p := range m {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].p < out[j].p })
	return out
}

// files checks the names: each in its map under its own name, no two that
// differ only in case, and none in the place of index.md or mimetype.
func (v *validator) files() {
	seen := map[string]Path{IndexPath.Key(): IndexPath, ThumbnailPath.Key(): ThumbnailPath, "mimetype": MustPath("mimetype")}
	if t := v.d.Thumbnail; t != nil && !strings.HasPrefix(string(t), "\x89PNG\r\n\x1a\n") {
		v.fail("thumbnail.png: not a PNG")
	}
	claim := func(key, file Path) {
		switch {
		case file.IsZero():
			v.fail("%s: no file name", key)
			return
		case key != file:
			v.fail("%s: listed as %s", file, key)
		}
		if other, ok := seen[file.Key()]; ok {
			v.fail("%s: the same name as %s", file, other)
			return
		}
		seen[file.Key()] = file
	}
	for _, p := range sortedPaths(v.d.Slides) {
		s := v.d.Slides[p]
		if s == nil {
			v.fail("%s: no slide", p)
			continue
		}
		claim(p, s.File)
		if s.File.Ext() != ".md" {
			v.fail("%s: a slide file must end in .md", s.File)
		}
	}
	for _, p := range sortedPaths(v.d.Media) {
		m := v.d.Media[p]
		if m == nil {
			v.fail("%s: no media", p)
			continue
		}
		claim(p, m.File)
		if want := NewMedia(m.File, nil); m.Kind != want.Kind || m.Type != want.Type {
			v.fail("%s: is %s (%s), its name says %s (%s)", m.File, m.Kind, m.Type, want.Kind, want.Type)
		}
		switch {
		case strings.HasPrefix(p.Key(), "themes/"):
			v.fail("%s: themes/ holds the themes the deck carries, not media", p)
		case m.Kind == MediaTheme || m.Kind == MediaFont:
			v.fail("%s: a %s belongs in a theme of the deck", p, m.Kind)
		}
	}
	for _, n := range sortedNames(v.d.Themes) {
		if t := v.d.Themes[n]; t != nil {
			for _, p := range sortedPaths(t.Files) {
				if dp, err := ThemePath(n, p); err != nil {
					v.fail("%v", err)
				} else {
					claim(dp, dp)
				}
			}
		}
	}
}

// ref checks that a reference names media of a kind.
func (v *validator) ref(where string, r *MediaRef, kind MediaKind) {
	if r == nil {
		return
	}
	m, ok := v.d.Media[r.File]
	switch {
	case r.File.IsZero():
		v.fail("%s: a reference without a file", where)
	case !ok:
		v.fail("%s: %s is not in the deck", where, r.File)
	case m.Kind != kind:
		v.fail("%s: %s is %s, not %s", where, r.File, m.Kind, kind)
	}
}

func (v *validator) meta() {
	m := &v.d.Meta
	if m.Lang != "" && !langTag.MatchString(m.Lang) {
		v.fail("index.md: lang %q is not a language tag", m.Lang)
	}
	if m.Defaults.Layout != "" {
		v.fail("index.md: a layout is for one slide, not the deck")
	}
	if m.Defaults.Style != "" {
		v.fail("index.md: a style is for one slide, not the deck")
	}
	if m.Defaults.Notes != "" {
		v.fail("index.md: notes are for one slide, not the deck")
	}
	v.slideMeta("index.md", &m.Defaults)
	v.values("index.md", m.Values)
}

func (v *validator) values(where string, values []Value) {
	seen := map[string]bool{}
	for _, val := range values {
		switch {
		case !keyName.MatchString(val.Key):
			v.fail("%s: key %q is not lowercase a-z, 0-9, - and _", where, val.Key)
		case knownKeys[val.Key]:
			v.fail("%s: %s has a field of its own", where, val.Key)
		case seen[val.Key]:
			v.fail("%s: %s twice", where, val.Key)
		}
		seen[val.Key] = true
	}
}

func (v *validator) slideMeta(where string, m *SlideMeta) {
	if m.Layout != "" && !layoutName.MatchString(m.Layout) {
		v.fail("%s: layout %q is not lowercase a-z, 0-9, - and _", where, m.Layout)
	}
	if m.Style != "" && !styleNames.MatchString(m.Style) {
		v.fail("%s: style %q is not class names of lowercase a-z, 0-9, - and _", where, m.Style)
	}
	t := m.Transition
	switch {
	case t.Kind < TransitionInherit || t.Kind > TransitionZoom:
		v.fail("%s: unknown transition %d", where, t.Kind)
	case t.Duration < 0 || t.Duration > MaxTransition:
		v.fail("%s: a transition takes 0 to %s, not %s", where, MaxTransition, t.Duration)
	case t.Duration != 0 && (t.Kind == TransitionInherit || t.Kind == TransitionNone):
		v.fail("%s: a duration without a transition", where)
	}
	if m.Build < BuildInherit || m.Build > BuildSlide {
		v.fail("%s: unknown build %d", where, m.Build)
	}
	if m.Numbering < NumberingInherit || m.Numbering > NumberingSkip {
		v.fail("%s: unknown numbering %d", where, m.Numbering)
	}
	if m.Background.None && m.Background.Picture != nil {
		v.fail("%s: a background that is both none and a picture", where)
	}
	v.ref(where+" background", m.Background.Picture, MediaPicture)
	for name, t := range map[string]Text{"header": m.Header, "footer": m.Footer} {
		switch {
		case !t.Set && t.Text != "":
			v.fail("%s: a %s that is not set has text", where, name)
		case strings.ContainsAny(t.Text, "\r\n"):
			v.fail("%s: the %s is more than one line", where, name)
		}
	}
	v.values(where, m.Values)
}

func (v *validator) index() {
	listed := map[Path]bool{}
	defer func() {
		for _, p := range sortedPaths(v.d.Slides) {
			if !listed[p] {
				v.fail("%s: not listed in index.md; a file that is no slide is media", p)
			}
		}
	}()
	for i, s := range v.d.Sections {
		switch {
		case s == nil:
			v.fail("index.md: section %d is missing", i+1)
			continue
		case s.Title == "" && i > 0:
			v.fail("index.md: section %d has no title; only the slides before the first heading have none", i+1)
		case s.Title == "" && s.Level != 0:
			v.fail("index.md: the slides before the first heading have level %d, not 0", s.Level)
		case s.Title != "" && (s.Level < 1 || s.Level > 6):
			v.fail("index.md: section %q has level %d, not 1 to 6", s.Title, s.Level)
		case strings.ContainsAny(s.Title, "\r\n"):
			v.fail("index.md: section %q is more than one line", s.Title)
		}
		for _, r := range s.Slides {
			if _, ok := v.d.Slides[r.File]; !ok {
				v.fail("index.md: %s is not a slide of the deck", r.File)
			}
			if listed[r.File] {
				v.fail("index.md: %s is listed twice; a slide file is one slide", r.File)
			}
			listed[r.File] = true
			if strings.ContainsAny(r.Label, "\r\n") {
				v.fail("index.md: the label of %s is more than one line", r.File)
			}
		}
	}
}

func (v *validator) slide(s *Slide) {
	if s == nil {
		return
	}
	where := s.File.String()
	if s.Title != nil {
		switch {
		case s.Title.Level < 1 || s.Title.Level > 6:
			v.fail("%s: a title of level %d, not 1 to 6", where, s.Title.Level)
		case strings.TrimSpace(s.Title.Text) == "":
			v.fail("%s: an empty title; leave it out instead", where)
		case strings.ContainsAny(s.Title.Text, "\r\n"):
			v.fail("%s: the title is more than one line", where)
		}
	}
	if len(s.Parts) == 0 {
		v.fail("%s: no parts; a slide has at least one, which may be empty", where)
	}
	for i, p := range s.Parts {
		v.part(where, i, s.Title == nil, p)
	}
	v.slideMeta(where, &s.Meta)
	for _, r := range s.References() {
		m, ok := v.d.Media[r.File]
		switch {
		case !ok:
			if _, slide := v.d.Slides[r.File]; !slide {
				v.fail("%s: %s is not in the deck", where, r.Link)
			}
			// A link to another slide is allowed: it jumps there.
		case m.Kind == MediaTheme || m.Kind == MediaFont:
			v.fail("%s: refers to %s, which is %s", where, r.Link, m.Kind)
		}
	}
}

// part checks that a part reads back as one part: no part breaks or
// slide separators in it, and, on a slide without a title, no heading at
// its start, which would become the title.
func (v *validator) part(where string, i int, untitled bool, p Part) {
	parsed := deck.Parse(p.Markdown)
	switch {
	case len(parsed.Slides) > 1 || len(parsed.Meta) > 0:
		v.fail("%s: part %d has a line of --- in it", where, i+1)
	case len(parsed.Slides) == 1 && len(deck.Parts(parsed.Slides[0].Blocks)) > 1:
		v.fail("%s: part %d has a part break (*** or ___) in it", where, i+1)
	case i == 0 && untitled && len(parsed.Slides) == 1 && len(parsed.Slides[0].Blocks) > 0:
		if _, ok := parsed.Slides[0].Blocks[0].(*deck.Heading); ok {
			v.fail("%s: part 1 starts with a heading, which would be read as the title", where)
		}
	}
}

// Err joins the problems of Validate into one error, or nil.
func Err(errs []error) error { return errors.Join(errs...) }
