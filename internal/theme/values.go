package theme

import (
	"image/color"
	"math"
	"strconv"
	"strings"
)

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && (s[0] == '"' && s[len(s)-1] == '"' || s[0] == '\'' && s[len(s)-1] == '\'') {
		return s[1 : len(s)-1]
	}
	return s
}

// urlArg returns the reference of url(...).
func urlArg(v string) (string, bool) {
	v = strings.TrimSpace(v)
	if !strings.HasPrefix(v, "url(") || !strings.HasSuffix(v, ")") {
		return "", false
	}
	return unquote(v[4 : len(v)-1]), true
}

// URL returns the resource of a url(...) value.
func URL(v string) (string, bool) { return urlArg(v) }

// Families splits a font-family list.
func Families(v string) []string {
	var out []string
	for _, f := range strings.Split(v, ",") {
		if f = unquote(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

func firstFamily(v string) string {
	if f := Families(v); len(f) > 0 {
		return f[0]
	}
	return ""
}

// Unquote removes the quotes of a CSS string.
func Unquote(v string) string { return unquote(v) }

// Color reads a CSS colour (not premultiplied): #rgb, #rgba, #rrggbb, #rrggbbaa, rgb(), rgba(),
// a name or transparent.
func Color(v string) (color.NRGBA, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	switch {
	case v == "transparent" || v == "none":
		return color.NRGBA{}, true
	case strings.HasPrefix(v, "#"):
		h := v[1:]
		if len(h) == 3 || len(h) == 4 {
			var e strings.Builder
			for _, c := range h {
				e.WriteRune(c)
				e.WriteRune(c)
			}
			h = e.String()
		}
		if len(h) == 6 {
			h += "ff"
		}
		if len(h) != 8 {
			return color.NRGBA{}, false
		}
		n, err := strconv.ParseUint(h, 16, 32)
		if err != nil {
			return color.NRGBA{}, false
		}
		return nrgba(uint8(n>>24), uint8(n>>16), uint8(n>>8), uint8(n)), true
	case strings.HasPrefix(v, "rgb(") || strings.HasPrefix(v, "rgba("):
		in := v[strings.Index(v, "(")+1:]
		in = strings.TrimSuffix(in, ")")
		in = strings.ReplaceAll(in, "/", ",")
		f := strings.FieldsFunc(in, func(r rune) bool { return r == ',' || r == ' ' })
		if len(f) < 3 {
			return color.NRGBA{}, false
		}
		var c [4]float64
		c[3] = 1
		for i := 0; i < len(f) && i < 4; i++ {
			s := f[i]
			pct := strings.HasSuffix(s, "%")
			x, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
			if err != nil {
				return color.NRGBA{}, false
			}
			switch {
			case i == 3 && pct:
				x /= 100
			case pct:
				x *= 2.55
			}
			c[i] = x
		}
		cl := func(x, m float64) uint8 { return uint8(math.Round(math.Max(0, math.Min(m, x)) * 255 / m)) }
		return nrgba(cl(c[0], 255), cl(c[1], 255), cl(c[2], 255), cl(c[3], 1)), true
	}
	if n, ok := namedColors[v]; ok {
		return color.NRGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 0xFF}, true
	}
	return color.NRGBA{}, false
}

func nrgba(r, g, b, a uint8) color.NRGBA { return color.NRGBA{r, g, b, a} }

// LengthBase is what relative lengths are relative to: percentages to
// Pct, em to Em, rem to Rem, and vw and vh to the slide size W and H.
type LengthBase struct {
	Pct, Em, Rem, W, H float64
}

// Length reads a length: px, pt, %, em, rem, vw, vh or a number (px).
func Length(v string, base LengthBase) (float64, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" {
		return 0, false
	}
	if v == "0" {
		return 0, true
	}
	units := []struct {
		suffix string
		scale  float64
	}{
		{"px", 1}, {"pt", 4.0 / 3}, {"rem", base.Rem}, {"em", base.Em}, {"%", base.Pct / 100},
		{"vw", base.W / 100}, {"vh", base.H / 100},
	}
	for _, u := range units {
		if strings.HasSuffix(v, u.suffix) {
			x, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(v, u.suffix)), 64)
			if err != nil {
				return 0, false
			}
			return x * u.scale, true
		}
	}
	x, err := strconv.ParseFloat(v, 64)
	return x, err == nil
}

// Box reads one to four lengths, as for padding: top, right, bottom, left.
func Box(v string, base LengthBase) ([4]float64, bool) {
	f := strings.Fields(v)
	var vals []float64
	for _, s := range f {
		x, ok := Length(s, base)
		if !ok {
			return [4]float64{}, false
		}
		vals = append(vals, x)
	}
	switch len(vals) {
	case 1:
		return [4]float64{vals[0], vals[0], vals[0], vals[0]}, true
	case 2:
		return [4]float64{vals[0], vals[1], vals[0], vals[1]}, true
	case 3:
		return [4]float64{vals[0], vals[1], vals[2], vals[1]}, true
	case 4:
		return [4]float64{vals[0], vals[1], vals[2], vals[3]}, true
	}
	return [4]float64{}, false
}

// Border reads "width [style] color", as for border-left.
func Border(v string, base LengthBase) (float64, color.NRGBA, bool) {
	var w float64
	var c color.NRGBA
	okW, okC := false, false
	for _, f := range splitTop(v) {
		if x, ok := Length(f, base); ok && !okW {
			w, okW = x, true
			continue
		}
		if col, ok := Color(f); ok {
			c, okC = col, true
		}
	}
	if strings.TrimSpace(v) == "none" {
		return 0, c, true
	}
	return w, c, okW && okC
}

// splitTop splits at spaces outside parentheses.
func splitTop(v string) []string {
	var out []string
	depth, start := 0, -1
	for i, r := range v {
		switch {
		case r == '(':
			depth++
		case r == ')':
			depth--
		case r == ' ' && depth == 0:
			if start >= 0 {
				out = append(out, v[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, v[start:])
	}
	return out
}

// Fields splits a value at spaces outside parentheses and quotes.
func Fields(v string) []string { return splitTop(v) }
