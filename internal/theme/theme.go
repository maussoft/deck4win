// Package theme reads themes: the look and the layouts of slides, in a
// small subset of CSS. A deck has content only; everything about how a
// slide looks, from the size of the slide to where the title goes, is in
// its theme.
//
// A theme has:
//
//   - @slide { ... }: the size of the slides (width, height) and the
//     defaults (background, font-family, font-size, color, line-height).
//     Custom properties (--name: value) can be used anywhere as var(--name).
//   - element rules: h1 ... h6, p, ul, ol, li, li::marker, blockquote, pre,
//     code, a, strong, em, del, table, th, td, img.
//   - regions: .name { left; top; width; height; ... } are boxes on the
//     slide. A region shows a part of the slide's content (content: title,
//     body, part 1, images), a text with values of the front matter
//     (content: "{footer}  {page}/{pages}"), a picture (content:
//     url(logo.png)) or nothing (a box with a background).
//   - .region element rules, such as .title h1, for text in one region.
//   - @layout name [extends other] { ... }: a layout, with its own slide
//     declarations, regions and rules. Regions and rules outside layouts are
//     in every layout.
//   - @import "name"; builds on another theme; @font-face { font-family;
//     src: url(file.ttf) } adds a font.
package theme

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed builtin
var builtin embed.FS

// Decls are declarations, property to value.
type Decls map[string]string

func (d Decls) merge(o Decls) {
	for k, v := range o {
		d[k] = v
	}
}

func (d Decls) clone() Decls {
	c := Decls{}
	c.merge(d)
	return c
}

// Rule styles an element, in a region or anywhere ("").
type Rule struct {
	Region, Element string
	Decls           Decls
}

// Region is a box on the slide.
type Region struct {
	Name  string
	Decls Decls
}

type layoutDef struct {
	name, extends string
	slide         Decls
	rules         []Rule
	regions       []*Region
}

// FontFace is a font that comes with a theme.
type FontFace struct {
	Family string
	Src    string // a resource reference, see Theme.Open
}

// Theme is a parsed theme.
type Theme struct {
	Name     string
	Source   string // the file, or builtin:name
	Warnings []string

	slide   Decls
	rules   []Rule
	regions []*Region
	layouts map[string]*layoutDef
	order   []string
	Fonts   []FontFace
	loading map[string]bool
}

// Builtin lists the themes that come with deck4win.
func Builtin() []string {
	entries, _ := builtin.ReadDir("builtin")
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".css") {
			names = append(names, strings.TrimSuffix(e.Name(), ".css"))
		}
	}
	sort.Strings(names)
	return names
}

// BuiltinSource returns the CSS of a built-in theme.
func BuiltinSource(name string) ([]byte, bool) {
	b, err := builtin.ReadFile("builtin/" + name + ".css")
	return b, err == nil
}

// UserDir is where themes can be installed for all decks
// (%APPDATA%\deck4win\themes).
func UserDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "deck4win", "themes")
}

// Load finds and reads the theme a deck names: a .css file relative to the
// deck's folder, a theme of that name in the deck's folder, its themes
// folder or the user's themes folder, or a built-in theme. An empty name
// is the default theme. A theme that cannot be found is replaced by the
// default theme, with a warning.
func Load(name, deckDir string) *Theme {
	t := &Theme{Name: name, layouts: map[string]*layoutDef{}, slide: Decls{}, loading: map[string]bool{}}
	if name == "" {
		t.Name = "default"
	}
	ref, ok := find(t.Name, deckDir)
	if !ok {
		t.Warnings = append(t.Warnings, fmt.Sprintf("theme %q not found, using the default theme", name))
		t.Name = "default"
		ref = "builtin:default.css"
	}
	t.Source = ref
	t.include(ref)
	t.check()
	return t
}

// Parse reads a theme from CSS; references are relative to dir.
func Parse(css, dir string) *Theme {
	t := &Theme{Name: "theme", layouts: map[string]*layoutDef{}, slide: Decls{}, loading: map[string]bool{}}
	t.build(css, filepath.Join(dir, "theme.css"))
	t.check()
	return t
}

func find(name, deckDir string) (string, bool) {
	exists := func(p string) bool {
		st, err := os.Stat(p)
		return err == nil && !st.IsDir()
	}
	if strings.HasSuffix(strings.ToLower(name), ".css") || strings.ContainsAny(name, `/\`) {
		p := name
		if !filepath.IsAbs(p) {
			p = filepath.Join(deckDir, p)
		}
		return p, exists(p)
	}
	var dirs []string
	if deckDir != "" {
		dirs = append(dirs, deckDir, filepath.Join(deckDir, "themes"))
	}
	if u := UserDir(); u != "" {
		dirs = append(dirs, u)
	}
	for _, d := range dirs {
		if p := filepath.Join(d, name+".css"); exists(p) {
			return p, true
		}
	}
	if _, ok := BuiltinSource(name); ok {
		return "builtin:" + name + ".css", true
	}
	return "", false
}

// Open reads a resource of the theme: a file, or builtin:path for the
// files of the built-in themes.
func Open(ref string) ([]byte, error) {
	if p, ok := strings.CutPrefix(ref, "builtin:"); ok {
		return fs.ReadFile(builtin, "builtin/"+p)
	}
	return os.ReadFile(ref)
}

// resolveRef makes a reference in a theme file absolute.
func resolveRef(from, rel string) string {
	if strings.HasPrefix(rel, "data:") || strings.HasPrefix(rel, "builtin:") {
		return rel
	}
	if p, ok := strings.CutPrefix(from, "builtin:"); ok {
		return "builtin:" + path.Clean(path.Join(path.Dir(p), rel))
	}
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Join(filepath.Dir(from), filepath.FromSlash(rel))
}

func (t *Theme) warn(src string, line int, msg string) {
	t.Warnings = append(t.Warnings, fmt.Sprintf("%s:%d: %s", displayName(src), line, msg))
}

func displayName(ref string) string {
	if p, ok := strings.CutPrefix(ref, "builtin:"); ok {
		return p
	}
	return filepath.Base(ref)
}

func lineErr(line int, msg string) string { return fmt.Sprintf("line %d: %s", line, msg) }

func (t *Theme) include(ref string) {
	if t.loading[ref] {
		return
	}
	t.loading[ref] = true
	data, err := Open(ref)
	if err != nil {
		t.Warnings = append(t.Warnings, fmt.Sprintf("cannot read theme %s: %v", displayName(ref), err))
		return
	}
	t.build(string(data), ref)
}

func (t *Theme) build(css, src string) {
	nodes, errs := parseCSS(css)
	for _, e := range errs {
		t.Warnings = append(t.Warnings, displayName(src)+": "+e)
	}
	for _, n := range nodes {
		t.topNode(n, src)
	}
}

func (t *Theme) topNode(n node, src string) {
	switch {
	case n.name != "":
		t.warn(src, n.line, "declaration outside a rule: "+n.name)
	case strings.HasPrefix(n.prelude, "@import"):
		arg := unquote(strings.TrimSpace(strings.TrimPrefix(n.prelude, "@import")))
		if u, ok := urlArg(arg); ok {
			arg = u
		}
		if arg == "" {
			return
		}
		if strings.HasSuffix(strings.ToLower(arg), ".css") {
			t.include(resolveRef(src, arg))
			return
		}
		dir := ""
		if !strings.HasPrefix(src, "builtin:") {
			dir = filepath.Dir(src)
		}
		if ref, ok := find(arg, dir); ok && ref != src {
			t.include(ref)
		} else if _, ok := BuiltinSource(arg); ok {
			t.include("builtin:" + arg + ".css")
		} else {
			t.warn(src, n.line, "theme "+quote(arg)+" not found")
		}
	case !n.rule && n.prelude != "":
		t.warn(src, n.line, "unknown statement "+quote(n.prelude))
	case n.prelude == "@slide" || n.prelude == ":root" || n.prelude == "section":
		t.slide.merge(t.decls(n.block, src))
	case strings.HasPrefix(n.prelude, "@font-face"):
		d := t.decls(n.block, src)
		fam := firstFamily(d["font-family"])
		if u, ok := urlArg(d["src"]); ok && fam != "" {
			t.Fonts = append(t.Fonts, FontFace{Family: fam, Src: u})
		} else {
			t.warn(src, n.line, "@font-face needs font-family and src: url(...)")
		}
	case strings.HasPrefix(n.prelude, "@layout"):
		t.layoutNode(n, src)
	case strings.HasPrefix(n.prelude, "@"):
		t.warn(src, n.line, "unknown at-rule "+quote(n.prelude))
	default:
		t.ruleNode(n, src, &t.rules, &t.regions)
	}
}

func (t *Theme) layoutNode(n node, src string) {
	fields := strings.Fields(strings.TrimPrefix(n.prelude, "@layout"))
	if len(fields) == 0 {
		t.warn(src, n.line, "@layout without a name")
		return
	}
	name := strings.ToLower(fields[0])
	l := t.layouts[name]
	if l == nil {
		l = &layoutDef{name: name, slide: Decls{}}
		t.layouts[name] = l
		t.order = append(t.order, name)
	}
	if len(fields) == 3 && fields[1] == "extends" {
		l.extends = strings.ToLower(fields[2])
	} else if len(fields) != 1 {
		t.warn(src, n.line, "expected @layout name or @layout name extends other")
	}
	var decls []node
	for _, c := range n.block {
		if c.rule {
			t.ruleNode(c, src, &l.rules, &l.regions)
		} else {
			decls = append(decls, c)
		}
	}
	d := t.decls(decls, src)
	for _, k := range words(d["for"]) {
		if !forKind.MatchString(k) {
			t.warn(src, n.line, "@layout "+name+": unknown slides in for: "+k)
		}
	}
	l.slide.merge(d)
}

// ruleNode reads a rule: a region, an element or a region and an element.
func (t *Theme) ruleNode(n node, src string, rules *[]Rule, regions *[]*Region) {
	d := t.decls(n.block, src)
	for _, c := range n.block {
		if c.rule {
			t.warn(src, c.line, "nested rules are only allowed in @layout")
		}
	}
	for _, sel := range strings.Split(n.prelude, ",") {
		parts := strings.Fields(strings.ToLower(sel))
		switch {
		case len(parts) == 1 && strings.HasPrefix(parts[0], "."):
			name := parts[0][1:]
			found := false
			for _, r := range *regions {
				if r.Name == name {
					r.Decls.merge(d)
					found = true
				}
			}
			if !found {
				*regions = append(*regions, &Region{Name: name, Decls: d.clone()})
			}
		case len(parts) == 1:
			*rules = append(*rules, Rule{Element: parts[0], Decls: d})
		case len(parts) == 2 && strings.HasPrefix(parts[0], ".") && !strings.HasPrefix(parts[1], "."):
			*rules = append(*rules, Rule{Region: parts[0][1:], Element: parts[1], Decls: d})
		default:
			t.warn(src, n.line, "unsupported selector "+quote(strings.TrimSpace(sel)))
		}
	}
}

// decls collects declarations, with url() made absolute.
func (t *Theme) decls(nodes []node, src string) Decls {
	d := Decls{}
	for _, n := range nodes {
		if n.rule || n.name == "" {
			continue
		}
		d[n.name] = absURLs(n.value, src)
	}
	return d
}

func absURLs(v, src string) string {
	var b strings.Builder
	for {
		i := strings.Index(v, "url(")
		if i < 0 {
			b.WriteString(v)
			return b.String()
		}
		end := strings.Index(v[i:], ")")
		if end < 0 {
			b.WriteString(v)
			return b.String()
		}
		b.WriteString(v[:i])
		arg := unquote(strings.TrimSpace(v[i+4 : i+end]))
		b.WriteString(`url("` + resolveRef(src, arg) + `")`)
		v = v[i+end+1:]
	}
}

// Layouts lists the names of the theme's layouts, in the theme's order.
func (t *Theme) Layouts() []string { return append([]string(nil), t.order...) }

// LayoutGroup is layouts that belong together in a menu.
type LayoutGroup struct {
	Name    string // "" for layouts without a group
	Layouts []string
}

// LayoutGroups returns the layouts by their group property, which a layout
// does not get from the one it extends. The groups and the layouts in them
// are in the theme's order.
func (t *Theme) LayoutGroups() []LayoutGroup {
	var out []LayoutGroup
	at := map[string]int{}
	for _, n := range t.order {
		g := strings.TrimSpace(unquote(strings.TrimSpace(t.layouts[n].slide["group"])))
		i, ok := at[g]
		if !ok {
			i = len(out)
			at[g] = i
			out = append(out, LayoutGroup{Name: g})
		}
		out[i].Layouts = append(out[i].Layouts, n)
	}
	return out
}

// Has tells whether the theme has a layout.
func (t *Theme) Has(name string) bool { return t.layouts[name] != nil }

// Layout is a layout with everything it gets from the theme and the
// layouts it extends.
type Layout struct {
	Name    string
	Slide   Decls
	Regions []*Region
	Vars    map[string]string
	rules   []Rule
}

// Resolve returns a layout; an unknown name gives the regions and rules
// outside layouts only.
func (t *Theme) Resolve(name string) *Layout {
	var chain []*layoutDef
	seen := map[string]bool{}
	for n := name; n != "" && !seen[n]; {
		seen[n] = true
		l := t.layouts[n]
		if l == nil {
			break
		}
		chain = append([]*layoutDef{l}, chain...)
		n = l.extends
	}
	out := &Layout{Name: name, Slide: t.slide.clone(), Vars: map[string]string{}}
	addRegions := func(rs []*Region) {
		for _, r := range rs {
			merged := false
			for _, have := range out.Regions {
				if have.Name == r.Name {
					have.Decls.merge(r.Decls)
					merged = true
				}
			}
			if !merged {
				out.Regions = append(out.Regions, &Region{Name: r.Name, Decls: r.Decls.clone()})
			}
		}
	}
	addRegions(t.regions)
	out.rules = append(out.rules, t.rules...)
	for _, l := range chain {
		out.Slide.merge(l.slide)
		addRegions(l.regions)
		out.rules = append(out.rules, l.rules...)
	}
	for k, v := range out.Slide {
		if strings.HasPrefix(k, "--") {
			out.Vars[k] = v
		}
	}
	// Regions that are switched off (content: none and no background) are
	// left out.
	var regions []*Region
	for _, r := range out.Regions {
		if strings.TrimSpace(r.Decls["display"]) == "none" {
			continue
		}
		regions = append(regions, r)
	}
	out.Regions = regions
	return out
}

// Rules lists the rules for elements in the layout, the later ones winning.
func (l *Layout) Rules() []Rule { return l.rules }

// Element returns the declarations for an element in a region: the rules
// for the element anywhere, then those for the element in the region, the
// later ones winning.
func (l *Layout) Element(region, element string) Decls {
	d := Decls{}
	for _, r := range l.rules {
		if r.Element == element && r.Region == "" {
			d.merge(r.Decls)
		}
	}
	for _, r := range l.rules {
		if r.Element == element && r.Region == region && region != "" {
			d.merge(r.Decls)
		}
	}
	return d
}

// Value returns a declaration with var() replaced.
func (l *Layout) Value(d Decls, prop string) string {
	v, ok := d[prop]
	if !ok {
		return ""
	}
	return l.expand(v, 0)
}

func (l *Layout) expand(v string, depth int) string {
	if depth > 8 || !strings.Contains(v, "var(") {
		return v
	}
	var b strings.Builder
	for {
		i := strings.Index(v, "var(")
		if i < 0 {
			b.WriteString(v)
			break
		}
		end := matchParen(v, i+3)
		if end < 0 {
			b.WriteString(v)
			break
		}
		b.WriteString(v[:i])
		name, fallback, _ := strings.Cut(v[i+4:end], ",")
		val, ok := l.Vars[strings.TrimSpace(name)]
		if !ok {
			val = strings.TrimSpace(fallback)
		}
		b.WriteString(val)
		v = v[end+1:]
	}
	return l.expand(b.String(), depth+1)
}

func matchParen(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}
