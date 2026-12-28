// Package deckfile is the model of a .deck file (docs/deck-file.md): a
// deck of slide files, listed in order by its index, and the media they
// refer to. The types are strict: every value can be checked
// (Deck.Validate), every reference resolves to a file of the deck, and
// what a slide leaves to the deck is said with an explicit "inherit", not
// with an empty string.
package deckfile

import (
	"fmt"
	"strings"
	"time"
)

// Deck is a whole deck: index.md and the files it refers to.
type Deck struct {
	Meta DeckMeta
	// Sections are the slides in order, as index.md lists them, grouped
	// by its headings. The slides before the first heading are in a
	// section with no title. Every slide file is listed exactly once.
	Sections []*Section
	// Slides are the slide files, by path: exactly the ones the sections
	// list. Media are the pictures and other files the slides use.
	Slides map[Path]*Slide
	Media  map[Path]*Media
	// Themes are the themes the deck carries, by name, in themes/<name>/:
	// its own, and those it imports by name. Built-in themes are never
	// carried.
	Themes map[string]*Theme
	// Thumbnail is thumbnail.png: the first slide as a PNG, for file
	// pickers. Writers make it; readers may leave it out (nil).
	Thumbnail []byte
	// Remarks is the text of index.md other than its headings and slide
	// links, kept as Markdown for writing it back.
	Remarks string
}

// IndexPath is where the index is, ThumbnailPath the thumbnail.
var (
	IndexPath     = MustPath("index.md")
	ThumbnailPath = MustPath("thumbnail.png")
)

// ThumbnailWidth is the width writers make the thumbnail, in pixels.
const ThumbnailWidth = 512

// MediaType is the content of the mimetype entry of a .deck file.
const MediaType = "application/vnd.deck4win.deck+zip"

// DeckMeta is the front matter of index.md.
type DeckMeta struct {
	Title  string
	Author string
	Date   string // as it is to be shown; not parsed
	Lang   string // a BCP 47 language tag, such as "nl" or "en-GB"; "" for none
	Theme  ThemeRef
	// Defaults are the slide meta of every slide that does not set its
	// own; Inherit in them means the theme's.
	Defaults SlideMeta
	// Values are the other keys, for the theme's templates ({event}), in
	// the order of the file.
	Values []Value
}

// Value is a key of a front matter that deck4win does not know, and its
// text. Keys are lowercase.
type Value struct {
	Key  string
	Text string
}

// ThemeRef is the theme of a deck, by name: one the deck carries (in
// Deck.Themes), else an installed or a built-in one.
type ThemeRef struct {
	Name string
}

// Section is a heading of index.md and the slides under it.
type Section struct {
	Title  string // "" for the slides before the first heading
	Level  int    // 1 to 6, the level of the heading; 0 without a title
	Slides []SlideRef
}

// SlideRef is a link from index.md to a slide file.
type SlideRef struct {
	File  Path
	Label string // the link text, for people; the file is what counts
}

// Slide is a slide file: its meta and its content.
type Slide struct {
	File  Path
	Meta  SlideMeta
	Title *Heading // nil when the slide has no title
	// Parts are the columns, as Markdown, divided by *** in the file.
	// A slide has at least one part; it may be empty.
	Parts []Part
}

// Heading is the title of a slide.
type Heading struct {
	Level int    // 1 to 6
	Text  string // inline Markdown, without the #s
}

// Part is a column of a slide, as Markdown. Its links to pictures are
// relative to the slide file.
type Part struct {
	Markdown string
}

// SlideMeta are the fields of a slide's front matter (and the defaults
// for them in the deck's). Every field has an Inherit value: the zero
// value of SlideMeta sets nothing.
type SlideMeta struct {
	Layout     string     // a layout of the theme; "" to choose by the content
	Style      string     // styles of the layout, divided by spaces; not inherited
	Transition Transition // how the slide comes in
	Build      Build      // how the points of its lists come in
	Numbering  Numbering  // whether it has a slide number
	Background Background // a picture covering the slide
	Header     Text       // text for the theme's header
	Footer     Text       // text for the theme's footer
	Notes      string     // the speaker notes, in the front matter too; not inherited
	// Values are other keys, for the theme's templates.
	Values []Value
}

// Build is how the points of a slide's lists come in when presenting:
// all at once, or one by one, appearing, fading or sliding in.
type Build int

const (
	BuildInherit Build = iota
	BuildNone          // all at once
	BuildAppear        // one by one, at once
	BuildFade          // one by one, fading in
	BuildSlide         // one by one, sliding in from the left
)

var buildNames = []string{"", "no", "appear", "fade", "slide"}

func (b Build) String() string {
	if int(b) < len(buildNames) {
		return buildNames[b]
	}
	return fmt.Sprintf("Build(%d)", int(b))
}

// ParseBuild reads a build value; yes is fade, as in a single-file deck.
func ParseBuild(s string) (Build, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "no", "false", "off":
		return BuildNone, nil
	case "yes", "true", "on":
		return BuildFade, nil
	}
	for i, n := range buildNames[1:] {
		if strings.EqualFold(s, n) {
			return Build(i + 1), nil
		}
	}
	return BuildInherit, fmt.Errorf("unknown build %q", s)
}

// Numbering says whether a slide has a number.
type Numbering int

const (
	NumberingInherit Numbering = iota
	NumberingShow              // numbered and counted
	NumberingHide              // counted, not shown
	NumberingSkip              // not shown, not counted
)

// TransitionKind is how a slide comes in.
type TransitionKind int

const (
	TransitionInherit TransitionKind = iota
	TransitionNone
	TransitionFade
	TransitionPush
	TransitionWipe
	TransitionZoom
)

var transitionNames = []string{"", "none", "fade", "push", "wipe", "zoom"}

func (k TransitionKind) String() string {
	if int(k) < len(transitionNames) {
		return transitionNames[k]
	}
	return fmt.Sprintf("TransitionKind(%d)", int(k))
}

// ParseTransitionKind reads a transition name.
func ParseTransitionKind(s string) (TransitionKind, error) {
	for i, n := range transitionNames[1:] {
		if strings.EqualFold(s, n) {
			return TransitionKind(i + 1), nil
		}
	}
	return TransitionInherit, fmt.Errorf("unknown transition %q", s)
}

// Transition is a transition and its duration; a zero Duration is the
// default (0.4s).
type Transition struct {
	Kind     TransitionKind
	Duration time.Duration
}

// MaxTransition is the longest a transition may take.
const MaxTransition = 5 * time.Second

// Background is the picture behind a slide: the deck's, none, or a
// picture of the deck.
type Background struct {
	None    bool      // no picture, also when the deck has one
	Picture *MediaRef // nil and not None: the deck's
}

// Text is a text a slide may set, or leave to the deck. Set with an empty
// Text means no text.
type Text struct {
	Set  bool
	Text string
}

// Media is a file of a deck or a theme that has no meaning of its own: a
// picture, a CSS file or a font of a theme, or anything else carried
// along.
type Media struct {
	File Path
	Kind MediaKind
	Type string // the media type, such as "image/png"
	Data []byte
}

// MediaKind is what a file of the deck is for.
type MediaKind int

const (
	MediaOther MediaKind = iota
	MediaPicture
	MediaTheme
	MediaFont
)

func (k MediaKind) String() string {
	return [...]string{"other", "picture", "theme", "font"}[k]
}

// mediaTypes are the files deck4win knows, by extension.
var mediaTypes = map[string]struct {
	kind MediaKind
	typ  string
}{
	".png":   {MediaPicture, "image/png"},
	".jpg":   {MediaPicture, "image/jpeg"},
	".jpeg":  {MediaPicture, "image/jpeg"},
	".gif":   {MediaPicture, "image/gif"},
	".svg":   {MediaPicture, "image/svg+xml"},
	".css":   {MediaTheme, "text/css"},
	".ttf":   {MediaFont, "font/ttf"},
	".otf":   {MediaFont, "font/otf"},
	".ttc":   {MediaFont, "font/collection"},
	".woff":  {MediaFont, "font/woff"},
	".woff2": {MediaFont, "font/woff2"},
}

// NewMedia makes the media of a file, its kind and type from its
// extension.
func NewMedia(file Path, data []byte) *Media {
	m := &Media{File: file, Kind: MediaOther, Type: "application/octet-stream", Data: data}
	if t, ok := mediaTypes[file.Ext()]; ok {
		m.Kind, m.Type = t.kind, t.typ
	}
	return m
}

// MediaRef is a reference to a file of the deck from a slide or the index:
// the file, and the link as it was written (relative to the file it is in).
type MediaRef struct {
	File Path
	Link string
}

// Ref makes a reference from a file of the deck to another, with the
// relative link a writer puts in that file.
func Ref(from, to Path) *MediaRef {
	return &MediaRef{File: to, Link: from.Rel(to)}
}

// Order returns the slides in the order they are shown.
func (d *Deck) Order() []SlideRef {
	var out []SlideRef
	for _, s := range d.Sections {
		out = append(out, s.Slides...)
	}
	return out
}
