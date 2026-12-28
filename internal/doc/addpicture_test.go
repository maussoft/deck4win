package doc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddPicture(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "deck")
	os.MkdirAll(filepath.Join(dir, "media"), 0o755)
	write := func(path, text string) string {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	add := func(path string) string {
		rel, err := AddPicture(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		return rel
	}
	if got := add(write(filepath.Join(dir, "media", "a.png"), "a")); got != filepath.Join("media", "a.png") {
		t.Errorf("in the folder: %q", got)
	}
	out := write(filepath.Join(root, "b.png"), "one")
	if got := add(out); got != "b.png" {
		t.Errorf("copied: %q", got)
	}
	if got := add(out); got != "b.png" {
		t.Errorf("copied again: %q", got)
	}
	write(out, "two")
	got := add(out)
	if got == "b.png" || !strings.HasPrefix(got, "b-") {
		t.Errorf("another picture by the same name: %q", got)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "b.png")); string(b) != "one" {
		t.Errorf("overwritten: %q", b)
	}
}

// Pictures in a line get a paragraph of their own, where a slide shows
// them, and links with odd characters are found.
func TestPartInlinePictures(t *testing.T) {
	dir := t.TempDir()
	jpg, err := os.ReadFile("../../examples/landscape.jpg")
	if err != nil {
		t.Fatal(err)
	}
	name := "100% (new).jpg"
	os.WriteFile(filepath.Join(dir, name), jpg, 0o644)
	link := "![A view](" + PictureLink(name) + ")"
	const chart, gone = "![Chart](chart.svg \"5 lines\")", "![Gone](https://example.com/a,b.png \"1.5 lines, top\")"
	p := &Part{Dir: dir}
	src := link + "\n\n" + chart + "\n\n- item\n\n" + gone
	if md, err := p.Markdown(p.RTF(src)); err != nil || md != src {
		t.Errorf("%v, got\n%s\nwant\n%s", err, md, src)
	}
	if got := p.Markers(link + " " + chart); len(got) != 2 || got[0] != "[picture: "+name+", height: 1 line, align: bottom]" || got[1] != "[picture: chart.svg, height: 5 lines, align: bottom]" {
		t.Errorf("markers %q", got)
	}
	if files, _ := os.ReadDir(dir); len(files) != 1 {
		t.Errorf("pictures were saved again: %v", files)
	}
	// Markers that were typed or changed. chart.svg keeps its description.
	for text, want := range map[string]string{
		"[picture: chart.svg]":                                   "![Chart](chart.svg)",
		"[picture: chart.svg, 3 lines]":                          "![Chart](chart.svg \"3 lines\")",
		"[Picture:chart.svg,height:1]":                           "![Chart](chart.svg)",
		"[picture: chart.svg, height: 2,5 lines]":                "![Chart](chart.svg \"2.5 lines\")",
		"[picture: chart.svg, height: 2,5 lines, align: middle]": "![Chart](chart.svg \"2.5 lines, middle\")",
		"[picture: chart.svg, align: Top]":                       "![Chart](chart.svg \"top\")",
		"[picture: chart.svg, 2, bottom]":                        "![Chart](chart.svg \"2 lines\")",
		"[picture: chart.svg, height: big]":                      "![Chart](chart.svg)",
		"[picture: sub/my view.png, height: 4]":                  "![my view](sub/my%20view.png \"4 lines\")",
		"a [picture: chart.svg, height: auto] b":                 "a ![Chart](chart.svg) b",
		"[pic{\\b ture: chart.svg, hei}ght: 6]":                  "![Chart](chart.svg \"6 lines\")",
	} {
		if md, err := p.Markdown([]byte(`{\rtf1\ansi ` + text + `\par}`)); err != nil || md != want {
			t.Errorf("%s: %v, got %q, want %q", text, err, md, want)
		}
	}
	// Pictures stay in their line, also in lists, headings and tables.
	for _, md := range []string{"- one\n- ![Chart](chart.svg)\n- see ![Chart](chart.svg \"2 lines\"), **there**", "### A ![Chart](chart.svg) chart"} {
		if got, err := p.Markdown(p.RTF(md)); err != nil || got != md {
			t.Errorf("%v, got %q, want %q", err, got, md)
		}
	}
}
