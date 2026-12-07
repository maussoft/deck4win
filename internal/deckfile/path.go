package deckfile

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
	"unicode/utf8"
)

// Path is the name of a file in a deck: relative to the root of the deck,
// with / between folders, such as "slides/intro.md". Only valid paths can
// be made (ParsePath, Path.Resolve); the zero Path is the root and names
// no file.
type Path struct{ p string }

// ParsePath checks a name as it is in the archive.
func ParsePath(s string) (Path, error) {
	switch {
	case s == "":
		return Path{}, errors.New("empty path")
	case !utf8.ValidString(s):
		return Path{}, fmt.Errorf("path %q is not UTF-8", s)
	case strings.ContainsAny(s, "\\\x00:"):
		return Path{}, fmt.Errorf("path %q has \\, : or NUL", s)
	case strings.HasPrefix(s, "/"):
		return Path{}, fmt.Errorf("path %q is absolute", s)
	case strings.HasSuffix(s, "/"):
		return Path{}, fmt.Errorf("path %q is a folder", s)
	}
	for _, seg := range strings.Split(s, "/") {
		switch seg {
		case "", ".", "..":
			return Path{}, fmt.Errorf("path %q has an empty, . or .. part", s)
		}
	}
	return Path{s}, nil
}

// MustPath is ParsePath for paths known to be valid; it panics otherwise.
func MustPath(s string) Path {
	p, err := ParsePath(s)
	if err != nil {
		panic(err)
	}
	return p
}

func (p Path) String() string { return p.p }

// IsZero tells whether the path is the zero Path.
func (p Path) IsZero() bool { return p.p == "" }

// Dir is the folder of the file, "" at the root.
func (p Path) Dir() string {
	if d := path.Dir(p.p); d != "." {
		return d
	}
	return ""
}

// Ext is the extension, lowercase, with its dot: ".md".
func (p Path) Ext() string { return strings.ToLower(path.Ext(p.p)) }

// Key is the path for comparing names the way Windows does: two paths
// with the same Key may not both be in a deck.
func (p Path) Key() string { return strings.ToLower(p.p) }

// ErrNotInDeck is returned for a link to something that is not a file of
// the deck: a web address, an absolute path, or a path out of the deck.
var ErrNotInDeck = errors.New("not a file in the deck")

// Resolve returns the file a link in this file points to: link is relative
// to the folder of p, as written in Markdown or CSS (%20 for a space). A
// fragment or query is left out.
func (p Path) Resolve(link string) (Path, error) {
	link = strings.TrimSpace(link)
	if i := strings.IndexAny(link, "#?"); i >= 0 {
		link = link[:i]
	}
	if link == "" {
		return Path{}, ErrNotInDeck
	}
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "" || u.Host != "" || strings.HasPrefix(u.Path, "/") {
		return Path{}, ErrNotInDeck
	}
	joined := path.Join(p.Dir(), u.Path)
	if joined == ".." || strings.HasPrefix(joined, "../") {
		return Path{}, ErrNotInDeck
	}
	return ParsePath(joined)
}

// Rel returns the link from this file to another, as a writer puts it in
// Markdown: relative, with %20 for a space.
func (p Path) Rel(to Path) string {
	from := strings.Split(p.Dir(), "/")
	if p.Dir() == "" {
		from = nil
	}
	parts := strings.Split(to.p, "/")
	i := 0
	for i < len(from) && i < len(parts)-1 && from[i] == parts[i] {
		i++
	}
	var out []string
	for range from[i:] {
		out = append(out, "..")
	}
	out = append(out, parts[i:]...)
	return strings.ReplaceAll(strings.Join(out, "/"), " ", "%20")
}

// MarshalText and UnmarshalText make a Path a string in JSON.
func (p Path) MarshalText() ([]byte, error) { return []byte(p.p), nil }

func (p *Path) UnmarshalText(b []byte) error {
	q, err := ParsePath(string(b))
	if err != nil {
		return err
	}
	*p = q
	return nil
}
