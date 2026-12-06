package theme

import (
	"strings"
)

// The theme language is a small subset of CSS: rules with a selector and
// declarations, nested rules (in @layout), at-rules with or without a
// block, comments and quoted strings. It is not a CSS engine: selectors are
// only an element, a region (.name) or a region and an element.

type node struct {
	rule    bool   // a rule or at-rule with a block
	prelude string // the selector or at-rule, for rules and at-statements
	name    string // the property, for declarations
	value   string
	block   []node
	line    int
}

type parser struct {
	src  string
	pos  int
	line int
	errs []string
}

func parseCSS(src string) ([]node, []string) {
	p := &parser{src: src, line: 1}
	nodes := p.block(true)
	return nodes, p.errs
}

func (p *parser) skipSpace() {
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch {
		case c == '\n':
			p.line++
			p.pos++
		case c == ' ' || c == '\t' || c == '\r' || c == '\f':
			p.pos++
		case strings.HasPrefix(p.src[p.pos:], "/*"):
			end := strings.Index(p.src[p.pos+2:], "*/")
			if end < 0 {
				p.line += strings.Count(p.src[p.pos:], "\n")
				p.pos = len(p.src)
				return
			}
			p.line += strings.Count(p.src[p.pos:p.pos+2+end+2], "\n")
			p.pos += 2 + end + 2
		default:
			return
		}
	}
}

// chunk reads up to the next ';', '{' or '}' outside strings, parentheses
// and comments; it returns the text and the character that ended it (0 at
// the end).
func (p *parser) chunk() (string, byte) {
	var b strings.Builder
	depth := 0
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch {
		case c == '"' || c == '\'':
			end := p.pos + 1
			for end < len(p.src) && p.src[end] != c && p.src[end] != '\n' {
				if p.src[end] == '\\' {
					end++
				}
				end++
			}
			end = min(end+1, len(p.src))
			b.WriteString(p.src[p.pos:end])
			p.pos = end
			continue
		case strings.HasPrefix(p.src[p.pos:], "/*"):
			p.skipSpace()
			b.WriteByte(' ')
			continue
		case c == '(':
			depth++
		case c == ')':
			depth = max(0, depth-1)
		case c == '\n':
			p.line++
		case depth == 0 && (c == ';' || c == '{' || c == '}'):
			p.pos++
			return b.String(), c
		}
		b.WriteByte(c)
		p.pos++
	}
	return b.String(), 0
}

func (p *parser) block(top bool) []node {
	var out []node
	for {
		p.skipSpace()
		if p.pos >= len(p.src) {
			if !top {
				p.errs = append(p.errs, "missing } at the end")
			}
			return out
		}
		line := p.line
		text, end := p.chunk()
		text = strings.TrimSpace(text)
		switch end {
		case '{':
			out = append(out, node{rule: true, prelude: text, block: p.block(false), line: line})
		case ';', 0, '}':
			if text != "" {
				out = append(out, p.declaration(text, line))
			}
			if end == '}' {
				if top {
					p.errs = append(p.errs, lineErr(line, "unexpected }"))
					continue
				}
				return out
			}
			if end == 0 {
				return out
			}
		}
	}
}

func (p *parser) declaration(text string, line int) node {
	if strings.HasPrefix(text, "@") {
		return node{prelude: text, line: line}
	}
	name, value, ok := strings.Cut(text, ":")
	if !ok {
		p.errs = append(p.errs, lineErr(line, "expected property: value, found "+quote(text)))
		return node{line: line}
	}
	name = strings.TrimSpace(name)
	if !strings.HasPrefix(name, "--") {
		name = strings.ToLower(name)
	}
	value = strings.TrimSpace(value)
	value = strings.TrimSpace(strings.TrimSuffix(value, "!important"))
	return node{name: name, value: value, line: line}
}

func quote(s string) string {
	if len(s) > 40 {
		s = s[:40] + "..."
	}
	return `"` + s + `"`
}
