package theme

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Which layout a slide gets is up to the theme: a layout says what slides
// it is for (for: quote).

// The kinds of slides a layout can be for. Slides of n parts are of kind
// parts-n, and of parts when no layout is for that number.
const (
	ForFirst      = "first"           // the first slide of the deck
	ForHeading    = "heading"         // only a heading
	ForParts      = "parts"           // parts divided by ***
	ForImages     = "images"          // pictures, perhaps with a heading
	ForImagesText = "images-and-text" // pictures and other content
	ForQuote      = "quote"           // a quote, perhaps with a heading
	ForAny        = "any"             // slides no other layout is for
)

var forKind = regexp.MustCompile(`^(first|heading|parts|parts-[1-9][0-9]*|images|images-and-text|quote|any|none)$`)

// words reads a list of names, divided by commas or spaces.
func words(v string) []string {
	return strings.FieldsFunc(strings.ToLower(v), func(r rune) bool { return strings.ContainsRune(", \t\n\"'", r) })
}

// LayoutFor returns the layout for a slide that is of the given kinds, the
// first one that a layout is for. Otherwise it is the layout for any slide,
// or else the first layout of the theme. When more layouts are for a kind,
// the last one gets it, so that a theme wins from the one it imports.
func (t *Theme) LayoutFor(kinds ...string) string {
	for _, k := range append(slices.Clone(kinds), ForAny) {
		for _, n := range slices.Backward(t.order) {
			if slices.Contains(words(t.layouts[n].slide["for"]), k) {
				return n
			}
		}
	}
	if len(t.order) > 0 {
		return t.order[0]
	}
	return ""
}

// check warns about layouts that do not work as they seem to.
func (t *Theme) check() {
	any := false
	for _, n := range t.order {
		l := t.layouts[n]
		any = any || slices.Contains(words(l.slide["for"]), ForAny)
		if l.extends != "" && !t.Has(l.extends) {
			t.Warnings = append(t.Warnings, fmt.Sprintf("@layout %s extends %s, which the theme does not have", n, l.extends))
		}
	}
	if len(t.order) > 0 && !any {
		t.Warnings = append(t.Warnings, fmt.Sprintf("no @layout has for: any, so %s is used", t.order[0]))
	}
}

// LayoutTitle is how the name of a layout is shown to people:
// title-and-content is Title and content.
func LayoutTitle(name string) string {
	r := []rune(strings.TrimSpace(strings.NewReplacer("-", " ", "_", " ").Replace(name)))
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}
