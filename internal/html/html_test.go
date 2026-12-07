package html

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/maussoft/deck4win/internal/render"
)

func TestDemo(t *testing.T) {
	src, err := os.ReadFile("../../examples/demo.md")
	if err != nil {
		t.Fatal(err)
	}
	r := render.New()
	doc := r.Open(string(src), "../../examples")
	pages := r.Pages(doc)
	data, err := Write(pages, map[string]string{"title": "A <deck>", "lang": "nl"}, true)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if n := strings.Count(s, `<svg class="slide"`); n != len(pages) {
		t.Errorf("%d slides, want %d", n, len(pages))
	}
	if !strings.Contains(s, "<title>A &lt;deck&gt;</title>") {
		t.Error("the title is not escaped")
	}
	// Everything is in the file: no references to other files.
	for _, m := range regexp.MustCompile(`(?:href|src)="([^"#][^"]*)"`).FindAllStringSubmatch(s, -1) {
		if !strings.HasPrefix(m[1], "data:") && !strings.HasPrefix(m[1], "http") {
			t.Errorf("refers to %s", m[1])
		}
	}
	// Every glyph and picture used is defined.
	for _, m := range regexp.MustCompile(`<use href="#([a-z0-9]+)"`).FindAllStringSubmatch(s, -1) {
		if !strings.Contains(s, `id="`+m[1]+`"`) {
			t.Errorf("%s is not defined", m[1])
		}
	}
	// The notes are there for the speaker view.
	m := regexp.MustCompile(`id="notes-data">([^<]*)</script>`).FindStringSubmatch(s)
	if m == nil {
		t.Fatal("no notes")
	}
	var notes []string
	if err := json.Unmarshal([]byte(m[1]), &notes); err != nil || len(notes) != len(pages) {
		t.Fatalf("notes %q: %v", m[1], err)
	}
	if !strings.Contains(notes[1], "front matter") {
		t.Errorf("slide 2 notes: %q", notes[1])
	}
}

func TestNotesCannotEndTheScript(t *testing.T) {
	p := &render.Page{W: 100, H: 100, Notes: []string{"</script><b>x</b>"}}
	data, err := Write([]*render.Page{p}, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "</script>") != 2 {
		t.Error("a note ends a script element")
	}
}

func TestWithoutNotes(t *testing.T) {
	p := &render.Page{W: 100, H: 100, Notes: []string{"a secret"}}
	data, err := Write([]*render.Page{p}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "secret") {
		t.Error("the notes are in the file")
	}
}

func TestSteps(t *testing.T) {
	r := render.New()
	doc := r.Open("# T\n\n---\ntransition: wipe\n---\n\n## S\n\n* a\n* b\n", "")
	data, err := Write(r.Pages(doc), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, want := range []string{`data-transition="wipe"`, `data-steps="2"`, `<g data-step="1">`, `<g data-step="2">`} {
		if !strings.Contains(s, want) {
			t.Errorf("no %s", want)
		}
	}
}
