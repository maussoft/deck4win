package deckfile

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Theme is a theme package (docs/theme-file.md): a .decktheme file, or the
// folder of one, also inside a deck at themes/<name>/.
type Theme struct {
	Meta ThemeMeta
	// Files are the CSS, pictures, fonts and other files of the theme, by
	// their path in the package; theme.css is one of them.
	Files map[Path]*Media
	// Thumbnail is thumbnail.png, the title slide as a PNG; nil for none.
	Thumbnail []byte
	// Sample is sample.md, a deck that shows the theme; "" for none.
	Sample string
}

// ThemeMeta is theme.md: its front matter and the description below it.
type ThemeMeta struct {
	Name        string // the name decks use, lowercase a-z, 0-9, - and _
	Title       string // the name people see; "" for Name
	Version     string // major.minor.patch
	Author      string
	License     string // an SPDX expression
	Requires    string // the oldest deck4win version it works with; "" for any
	Description string // Markdown
	Values      []Value
}

// The files of a theme package with a meaning of their own.
var (
	ThemeIndexPath  = MustPath("theme.md")
	ThemeStylePath  = MustPath("theme.css")
	ThemeSamplePath = MustPath("sample.md")
)

// ThemeMediaType is the content of the mimetype entry of a .decktheme
// file.
const ThemeMediaType = "application/vnd.deck4win.theme+zip"

// BuiltinThemes are the themes in the app, which a deck never carries.
var BuiltinThemes = []string{"default", "dark", "paper"}

// IsBuiltin tells whether a theme name is one of the built-in themes.
func IsBuiltin(name string) bool {
	for _, b := range BuiltinThemes {
		if name == b {
			return true
		}
	}
	return false
}

var (
	cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssImport  = regexp.MustCompile(`@import\s+(?:url\(\s*)?["']?([^"')\s;]+)["']?\s*\)?`)
	cssURL     = regexp.MustCompile(`url\(\s*["']?([^"')]+?)["']?\s*\)`)
	version    = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
)

// isImportName tells whether an @import names a theme rather than a file.
func isImportName(s string) bool {
	return !strings.Contains(s, "/") && !strings.HasSuffix(strings.ToLower(s), ".css")
}

// cssRefs returns what a CSS file of the theme refers to: the themes it
// imports by name, and the links of its @import paths and url()s.
func cssRefs(css string) (names, imports, urls []string) {
	css = cssComment.ReplaceAllString(css, "")
	for _, m := range cssImport.FindAllStringSubmatch(css, -1) {
		if isImportName(m[1]) {
			names = append(names, m[1])
		} else {
			imports = append(imports, m[1])
		}
	}
	// url()s that are @imports are counted once, as imports.
	css = cssImport.ReplaceAllString(css, "")
	for _, m := range cssURL.FindAllStringSubmatch(css, -1) {
		urls = append(urls, m[1])
	}
	return names, imports, urls
}

// Imports returns the themes the theme builds on by name, sorted, without
// duplicates: built-in ones and others.
func (t *Theme) Imports() []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range sortedPaths(t.Files) {
		if m := t.Files[p]; m.Kind == MediaTheme {
			names, _, _ := cssRefs(string(m.Data))
			for _, n := range names {
				if !seen[n] {
					seen[n] = true
					out = append(out, n)
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

// References returns the files the CSS of the theme refers to, in the
// package: @import paths and url()s, other than data: URLs.
func (t *Theme) References() []MediaRef {
	var out []MediaRef
	for _, p := range sortedPaths(t.Files) {
		m := t.Files[p]
		if m.Kind != MediaTheme {
			continue
		}
		_, imports, urls := cssRefs(string(m.Data))
		for _, link := range append(imports, urls...) {
			if strings.HasPrefix(link, "data:") {
				continue
			}
			if f, err := p.Resolve(link); err == nil {
				out = append(out, MediaRef{File: f, Link: link})
			}
		}
	}
	return out
}

// Unused returns the files of the theme nothing refers to, sorted.
func (t *Theme) Unused() []Path {
	used := map[Path]bool{ThemeStylePath: true}
	for _, r := range t.References() {
		used[r.File] = true
	}
	var out []Path
	for _, p := range sortedPaths(t.Files) {
		if !used[p] {
			out = append(out, p)
		}
	}
	return out
}

// Validate checks the theme on its own, and returns all problems it finds.
func (t *Theme) Validate() []error {
	v := &validator{}
	v.theme("", t)
	return v.errs
}

// theme checks a theme; where is put before the paths in the messages
// ("themes/brand/" in a deck).
func (v *validator) theme(where string, t *Theme) {
	m := &t.Meta
	at := where + "theme.md"
	if !layoutName.MatchString(m.Name) {
		v.fail("%s: name %q is not lowercase a-z, 0-9, - and _", at, m.Name)
	}
	if !version.MatchString(m.Version) {
		v.fail("%s: version %q is not major.minor.patch", at, m.Version)
	}
	if m.Requires != "" && !version.MatchString(m.Requires) {
		v.fail("%s: requires %q is not major.minor.patch", at, m.Requires)
	}
	for _, s := range []string{m.Name, m.Title, m.Author, m.License, m.Requires} {
		if strings.ContainsAny(s, "\r\n") {
			v.fail("%s: a value of more than one line", at)
			break
		}
	}
	themeKeys := map[string]bool{"name": true, "title": true, "version": true, "author": true, "license": true, "requires": true}
	seen := map[string]bool{}
	for _, val := range m.Values {
		switch {
		case !keyName.MatchString(val.Key):
			v.fail("%s: key %q is not lowercase a-z, 0-9, - and _", at, val.Key)
		case themeKeys[val.Key]:
			v.fail("%s: %s has a field of its own", at, val.Key)
		case seen[val.Key]:
			v.fail("%s: %s twice", at, val.Key)
		}
		seen[val.Key] = true
	}
	if t.Thumbnail != nil && !strings.HasPrefix(string(t.Thumbnail), "\x89PNG\r\n\x1a\n") {
		v.fail("%sthumbnail.png: not a PNG", where)
	}

	reserved := map[string]bool{ThemeIndexPath.Key(): true, "thumbnail.png": true, ThemeSamplePath.Key(): true, "mimetype": true}
	names := map[string]Path{}
	for _, p := range sortedPaths(t.Files) {
		f := t.Files[p]
		if f == nil {
			v.fail("%s%s: no file", where, p)
			continue
		}
		switch {
		case f.File != p:
			v.fail("%s%s: listed as %s", where, f.File, p)
		case reserved[p.Key()]:
			v.fail("%s%s: a file of its own in the package, not media", where, p)
		}
		if other, ok := names[p.Key()]; ok {
			v.fail("%s%s: the same name as %s", where, p, other)
		}
		names[p.Key()] = p
		if want := NewMedia(f.File, nil); f.Kind != want.Kind || f.Type != want.Type {
			v.fail("%s%s: is %s (%s), its name says %s (%s)", where, p, f.Kind, f.Type, want.Kind, want.Type)
		}
		if f.Kind == MediaFont && f.File.Ext() != ".ttf" && f.File.Ext() != ".ttc" {
			v.fail("%s%s: a font must be TrueType (.ttf or .ttc)", where, p)
		}
	}
	if s, ok := t.Files[ThemeStylePath]; !ok || s == nil || s.Kind != MediaTheme {
		v.fail("%stheme.css: missing", where)
	}

	// Every @import path and url() points to a file of the package of the
	// right kind.
	for _, p := range sortedPaths(t.Files) {
		f := t.Files[p]
		if f == nil || f.Kind != MediaTheme {
			continue
		}
		_, imports, urls := cssRefs(string(f.Data))
		check := func(link string, kinds ...MediaKind) {
			if strings.HasPrefix(link, "data:") {
				return
			}
			target, err := p.Resolve(link)
			if err != nil {
				v.fail("%s%s: %s is not a file of the theme", where, p, link)
				return
			}
			m, ok := t.Files[target]
			if !ok {
				v.fail("%s%s: %s is not in the theme", where, p, link)
				return
			}
			for _, k := range kinds {
				if m.Kind == k {
					return
				}
			}
			v.fail("%s%s: %s is %s", where, p, link, m.Kind)
		}
		for _, link := range imports {
			check(link, MediaTheme)
		}
		for _, link := range urls {
			check(link, MediaPicture, MediaFont)
		}
	}
}

// themes checks the themes a deck carries, and its theme: reference.
func (v *validator) themes() {
	d := v.d
	name := d.Meta.Theme.Name
	switch {
	case name == "":
		v.fail("index.md: no theme")
	case !layoutName.MatchString(name):
		v.fail("index.md: theme name %q is not lowercase a-z, 0-9, - and _", name)
	}
	for _, n := range sortedNames(d.Themes) {
		t := d.Themes[n]
		where := "themes/" + n + "/"
		if t == nil {
			v.fail("%s: no theme", where)
			continue
		}
		if t.Meta.Name != n {
			v.fail("%stheme.md: name %q, in the folder of %q", where, t.Meta.Name, n)
		}
		if IsBuiltin(n) {
			v.fail("%s: %s is a built-in theme, which a deck does not carry", where, n)
		}
		v.theme(where, t)
		for _, imp := range t.Imports() {
			if !IsBuiltin(imp) && d.Themes[imp] == nil {
				v.fail("%stheme.css: imports %q, which the deck does not carry", where, imp)
			}
		}
	}
}

func sortedNames[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for n := range m {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// ThemePath is where a file of a theme a deck carries is in the deck.
func ThemePath(name string, file Path) (Path, error) {
	p, err := ParsePath("themes/" + name + "/" + file.String())
	if err != nil {
		return Path{}, fmt.Errorf("theme %q: %w", name, err)
	}
	return p, nil
}
