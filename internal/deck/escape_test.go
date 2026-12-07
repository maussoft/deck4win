package deck

import "testing"

// Text typed in the slide editor is escaped in the file; a slide shows it
// as it was typed.
func TestEscapesAreResolved(t *testing.T) {
	d := Parse("## A \\*title\\*\n\nSome \\*stars\\*, 2 \\* 3, \\[x\\], a\\\\b, AT&amp;T and `co\\*de`\n\n| a \\| b |\n|---|\n| c \\* d |\n")
	blocks := d.Slides[0].Blocks
	if got := blocks[0].(*Heading).Text[0].Text; got != "A *title*" {
		t.Errorf("heading %q", got)
	}
	p := blocks[1].(*Paragraph).Text
	if got := p[0].Text; got != `Some *stars*, 2 * 3, [x], a\b, AT&T and ` {
		t.Errorf("paragraph %q", got)
	}
	if got := p[1].Text; !p[1].Code || got != `co\*de` {
		t.Errorf("code %q", got)
	}
	tb := blocks[2].(*Table)
	if got := tb.Head[0][0].Text; got != "a | b" {
		t.Errorf("table head %q", got)
	}
	if got := tb.Rows[0][0][0].Text; got != "c * d" {
		t.Errorf("table cell %q", got)
	}
}

func TestPlainAndEscape(t *testing.T) {
	for _, s := range []string{"A*b*", "50% & more", "C# <tags> [x] a_b_c", `back\slash`, "~~not~~ `code`", "1. not a list"} {
		if got := InlineText(EscapeText(s)); got != s {
			t.Errorf("%q: %q", s, got)
		}
	}
	if got := InlineText("**Bold** and `code`"); got != "Bold and code" {
		t.Errorf("plain %q", got)
	}
}
