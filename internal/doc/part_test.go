package doc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPartRoundTrip(t *testing.T) {
	dir := t.TempDir()
	png, err := os.ReadFile("../../examples/landscape.jpg")
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "my photo.jpg"), png, 0o644)
	p := &Part{Dir: dir}
	src := "Some **bold** and *italic* and `code` and ~~gone~~.\n\n- one\n- two\n  - nested\n\n1. first\n2. second\n\n![A photo](my%20photo.jpg)\n\n> quoted"
	md, err := p.Markdown(p.RTF(src))
	if err != nil {
		t.Fatal(err)
	}
	again, _ := p.Markdown(p.RTF(md))
	if again != md {
		t.Errorf("not stable:\n%s\n---\n%s", md, again)
	}
	for _, want := range []string{"**bold**", "*italic*", "`code`", "~~gone~~", "- one", "  - nested", "1. first", "](my%20photo.jpg)", "> quoted"} {
		if !strings.Contains(md, want) {
			t.Errorf("no %q in\n%s", want, md)
		}
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 1 {
		t.Errorf("pictures were saved again: %v", files)
	}
}

// Nothing typed in a column box divides the slide: the columns are a
// setting of the slide, not something in its text.
func TestPartHasNoBreaks(t *testing.T) {
	p := &Part{}
	d := &Document{}
	for _, s := range []string{"before", "---", "***", "* * *", "___", "- - -", "  ***", "after"} {
		d.Blocks = append(d.Blocks, &Paragraph{Runs: []Run{{Text: s}}})
	}
	d.Blocks = append(d.Blocks, &Paragraph{Rule: true})
	md, err := p.Markdown(WriteRTF(d))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(md, "\n") {
		if thematicBreak.MatchString(line) {
			t.Errorf("a break: %q in\n%s", line, md)
		}
	}
	if !strings.Contains(md, "before") || !strings.Contains(md, "after") {
		t.Errorf("text lost:\n%s", md)
	}
}
