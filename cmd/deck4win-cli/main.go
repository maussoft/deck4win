// Command deck4win-cli renders a deck without the window, on any system:
//
//	deck4win-cli deck.md deck.pdf        all slides as PDF
//	deck4win-cli deck.md deck.html       all slides as one HTML file to play in a browser
//	deck4win-cli -no-notes deck.md deck.html   the same, without the speaker notes
//	deck4win-cli deck.md slide.png       the first slide (or -slide n) as PNG
//	deck4win-cli deck.md folder/         every slide as folder/slide-01.png ...
//	deck4win-cli -theme dark deck.md out.pdf   with another theme
//	deck4win-cli -themes                 the built-in themes
//	deck4win-cli -print-theme default    the CSS of a built-in theme
package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/maussoft/deck4win/internal/html"
	"github.com/maussoft/deck4win/internal/pdf"
	"github.com/maussoft/deck4win/internal/raster"
	"github.com/maussoft/deck4win/internal/render"
	"github.com/maussoft/deck4win/internal/theme"
)

func main() {
	scale := flag.Float64("scale", 1, "the size of PNG images, times the slide size")
	slide := flag.Int("slide", 1, "the slide of a single PNG")
	themeName := flag.String("theme", "", "use this theme instead of the deck's")
	noNotes := flag.Bool("no-notes", false, "leave the speaker notes out of an HTML file")
	themes := flag.Bool("themes", false, "list the built-in themes")
	printTheme := flag.String("print-theme", "", "print the CSS of a built-in theme")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: deck4win-cli [-theme name] [-scale n] [-slide n] [-no-notes] deck.md out.pdf|out.html|out.png|folder/")
		flag.PrintDefaults()
	}
	flag.Parse()
	switch {
	case *themes:
		for _, t := range theme.Builtin() {
			fmt.Println(t)
		}
		return
	case *printTheme != "":
		css, ok := theme.BuiltinSource(*printTheme)
		if !ok {
			fail(fmt.Errorf("no built-in theme %q", *printTheme))
		}
		os.Stdout.Write(css)
		return
	}
	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(2)
	}
	in, out := flag.Arg(0), flag.Arg(1)
	src, err := os.ReadFile(in)
	if err != nil {
		fail(err)
	}
	r := render.New()
	dir := filepath.Dir(in)
	if *themeName != "" {
		src = []byte(setTheme(string(src), *themeName))
	}
	doc := r.Open(string(src), dir)
	pages := r.Pages(doc)
	warnings := doc.Warnings
	for _, p := range pages {
		warnings = append(warnings, p.Warnings...)
	}
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "warning:", w)
	}

	switch {
	case strings.EqualFold(filepath.Ext(out), ".pdf"):
		data, err := pdf.Write(pages, doc.Deck.Meta["title"], doc.Deck.Meta["author"])
		if err == nil {
			err = os.WriteFile(out, data, 0o644)
		}
		if err != nil {
			fail(err)
		}
	case strings.EqualFold(filepath.Ext(out), ".html") || strings.EqualFold(filepath.Ext(out), ".htm"):
		data, err := html.Write(pages, doc.Deck.Meta["title"], doc.Deck.Meta["author"], !*noNotes)
		if err == nil {
			err = os.WriteFile(out, data, 0o644)
		}
		if err != nil {
			fail(err)
		}
	case strings.EqualFold(filepath.Ext(out), ".png"):
		if *slide < 1 || *slide > len(pages) {
			fail(fmt.Errorf("the deck has %d slides", len(pages)))
		}
		if err := writePNG(out, pages[*slide-1], *scale); err != nil {
			fail(err)
		}
	default:
		if err := os.MkdirAll(out, 0o755); err != nil {
			fail(err)
		}
		for i, p := range pages {
			if err := writePNG(filepath.Join(out, fmt.Sprintf("slide-%02d.png", i+1)), p, *scale); err != nil {
				fail(err)
			}
		}
	}
}

// setTheme puts a theme in the front matter.
func setTheme(src, name string) string {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				break
			}
			if k, _, ok := strings.Cut(lines[i], ":"); ok && strings.TrimSpace(strings.ToLower(k)) == "theme" {
				lines[i] = "theme: " + name
				return strings.Join(lines, "\n")
			}
		}
		lines = append([]string{"---", "theme: " + name}, lines[1:]...)
		return strings.Join(lines, "\n")
	}
	return "---\ntheme: " + name + "\n---\n" + src
}

func writePNG(path string, p *render.Page, scale float64) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, raster.Draw(p, scale)); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "deck4win-cli:", err)
	os.Exit(1)
}
