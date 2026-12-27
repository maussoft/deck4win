//go:build windows

package ui

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/maussoft/deck4win/internal/diag"
	"github.com/maussoft/deck4win/internal/html"
	"github.com/maussoft/deck4win/internal/pdf"
	"github.com/maussoft/deck4win/internal/raster"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
	"github.com/rodrigocfd/windigo/x/cosh"
	"github.com/rodrigocfd/windigo/x/winsh"
)

var deckTypes = []winsh.COMDLG_FILTERSPEC{
	{Name: "Markdown decks (*.md)", Spec: "*.md;*.markdown"},
	{Name: "Text files (*.txt)", Spec: "*.txt"},
	{Name: "All files (*.*)", Spec: "*.*"},
}

func startIn(rel *win.OleReleaser, dlg *winsh.IFileDialog, current string) {
	if current == "" {
		return
	}
	var folder *winsh.IShellItem
	if winsh.SHCreateItemFromParsingName(rel, filepath.Dir(current), &folder) == nil {
		dlg.SetFolder(folder)
	}
}

func dialogResult(rel *win.OleReleaser, dlg *winsh.IFileDialog, owner win.HWND) (string, bool) {
	if ok, _ := dlg.Show(owner); !ok {
		return "", false
	}
	item, err := dlg.GetResult(rel)
	if err != nil {
		return "", false
	}
	path, err := item.GetDisplayName(cosh.SIGDN_FILESYSPATH)
	return path, err == nil && path != ""
}

func openFileDialog(owner win.HWND, current string, types []winsh.COMDLG_FILTERSPEC) (string, bool) {
	rel := win.NewOleReleaser()
	defer rel.Release()
	var dlg *winsh.IFileOpenDialog
	if err := win.CoCreateInstance(rel, &cosh.CLSID_FileOpenDialog, nil, co.CLSCTX_INPROC_SERVER, &dlg); err != nil {
		return "", false
	}
	opts, _ := dlg.GetOptions()
	dlg.SetOptions(opts | cosh.FOS_FORCEFILESYSTEM | cosh.FOS_FILEMUSTEXIST)
	dlg.SetFileTypes(types)
	startIn(rel, &dlg.IFileDialog, current)
	return dialogResult(rel, &dlg.IFileDialog, owner)
}

// saveFileDialog asks for a file name for types; it returns the path and
// the index of the chosen type.
func saveFileDialog(owner win.HWND, current, name string, types []winsh.COMDLG_FILTERSPEC, exts []string, index int) (string, int, bool) {
	rel := win.NewOleReleaser()
	defer rel.Release()
	var dlg *winsh.IFileSaveDialog
	if err := win.CoCreateInstance(rel, &cosh.CLSID_FileSaveDialog, nil, co.CLSCTX_INPROC_SERVER, &dlg); err != nil {
		return "", 0, false
	}
	opts, _ := dlg.GetOptions()
	dlg.SetOptions(opts | cosh.FOS_FORCEFILESYSTEM | cosh.FOS_OVERWRITEPROMPT)
	dlg.SetFileTypes(types)
	dlg.SetFileTypeIndex(index + 1)
	dlg.SetDefaultExtension(exts[index])
	dlg.SetFileName(name)
	startIn(rel, &dlg.IFileDialog, current)
	path, ok := dialogResult(rel, &dlg.IFileDialog, owner)
	if !ok {
		return "", 0, false
	}
	chosen := index
	if i, err := dlg.GetFileTypeIndex(); err == nil && i >= 1 && i <= len(types) {
		chosen = i - 1
	}
	// The extension of the name wins over the chosen type.
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	for i, e := range exts {
		if ext == e || ext == "markdown" && e == "md" || ext == "htm" && e == "html" {
			chosen = i
		}
	}
	return path, chosen, true
}

// pickFolder asks for a folder.
func pickFolder(owner win.HWND, current string) (string, bool) {
	rel := win.NewOleReleaser()
	defer rel.Release()
	var dlg *winsh.IFileOpenDialog
	if err := win.CoCreateInstance(rel, &cosh.CLSID_FileOpenDialog, nil, co.CLSCTX_INPROC_SERVER, &dlg); err != nil {
		return "", false
	}
	opts, _ := dlg.GetOptions()
	dlg.SetOptions(opts | cosh.FOS_FORCEFILESYSTEM | cosh.FOS_PICKFOLDERS)
	if current != "" {
		var folder *winsh.IShellItem
		if winsh.SHCreateItemFromParsingName(rel, current, &folder) == nil {
			dlg.SetFolder(folder)
		}
	}
	return dialogResult(rel, &dlg.IFileDialog, owner)
}

// starter is the text of a new deck.
const starter = `---
title: Title of the deck
author: Your name
date:
footer:
theme: default
---

# Title of the deck

What it is about

---

## The first slide

- A point
- Another point

---

## Two columns

The left part

***

The right part
`

// newDocument puts a new deck in the editor.
func (a *App) newDocument() { a.newDeck(starter) }

// newDeck starts a deck without a file, with a text in it.
func (a *App) newDeck(text string) {
	a.ed.SetText(text)
	a.saved = a.ed.Text()
	a.ed.SetSelection(0, 0)
	a.path, a.crlf = "", true
	a.reparse()
	a.updateTitle()
}

// confirmSave asks to save changes; it returns false to cancel.
func (a *App) confirmSave() bool {
	if a.sm != nil {
		a.sm.commit()
	}
	if a.ed == nil || !a.modified() {
		return true
	}
	ret, _ := a.wnd.Hwnd().MessageBox(fmt.Sprintf("Do you want to save changes to %s?", a.name()), appName,
		co.MB_YESNOCANCEL|co.MB_ICONEXCLAMATION)
	switch ret {
	case co.ID_YES:
		return a.save()
	case co.ID_NO:
		return true
	}
	return false
}

func (a *App) openDialog() {
	if !a.confirmSave() {
		return
	}
	if path, ok := openFileDialog(a.wnd.Hwnd(), a.path, deckTypes); ok {
		a.open(path)
	}
}

// open reads a deck into the editor.
func (a *App) open(path string) bool {
	logged := diag.File("open", path)
	restore := waitCursor()
	data, err := os.ReadFile(path)
	restore()
	logged(err)
	if err != nil {
		a.fileError("open", path, err)
		return false
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(data) {
		a.wnd.Hwnd().MessageBox(filepath.Base(path)+" is not UTF-8 text; characters that are not may look wrong.", appName, co.MB_ICONEXCLAMATION)
	}
	text := string(data)
	a.crlf = strings.Contains(text, "\r\n")
	a.path = path
	a.ed.SetText(text)
	a.saved = a.ed.Text()
	a.ed.SetSelection(0, 0)
	a.slide = 0
	a.cfg.AddRecent(path)
	a.reparse()
	a.updateTitle()
	return true
}

// start opens the file of the command line, or a new deck.
func (a *App) start(opts Options) {
	if opts.Demo {
		a.newDeck(demoDeck)
		return
	}
	if opts.Path != "" {
		path := opts.Path
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
		if _, err := os.Stat(path); err == nil {
			if a.open(path) {
				return
			}
		} else {
			a.fileError("open", path, err)
		}
	}
	a.newDocument()
}

func (a *App) save() bool {
	if a.path == "" {
		return a.saveAs()
	}
	return a.write(a.path)
}

func (a *App) saveAs() bool {
	name := "Deck"
	if a.path != "" {
		name = strings.TrimSuffix(filepath.Base(a.path), filepath.Ext(a.path))
	} else if t := a.doc.Deck.Meta["title"]; t != "" {
		name = safeName(t)
	}
	path, _, ok := saveFileDialog(a.wnd.Hwnd(), a.path, name, deckTypes[:1], []string{"md"}, 0)
	if !ok {
		return false
	}
	if !a.write(path) {
		return false
	}
	a.path = path
	a.cfg.AddRecent(path)
	a.reparse() // pictures and themes are relative to the new folder
	a.updateTitle()
	return true
}

// safeName makes a file name of a title.
func safeName(s string) string {
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || r < 32 {
			return -1
		}
		return r
	}, s)
	s = strings.TrimSpace(s)
	if s == "" {
		return "Deck"
	}
	return s
}

func (a *App) write(path string) bool {
	text := a.ed.Text()
	if a.crlf {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	logged := diag.File("save", path)
	err := writeFileAtomic(path, []byte(text))
	logged(err)
	if err != nil {
		a.fileError("save", path, err)
		return false
	}
	a.saved = a.ed.Text()
	a.updateTitle()
	return true
}

// writeFileAtomic writes a new file next to the old one and swaps them.
func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".d4w-tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return os.WriteFile(path, data, 0o644)
	}
	return nil
}

func (a *App) baseName() string {
	if a.path != "" {
		return strings.TrimSuffix(filepath.Base(a.path), filepath.Ext(a.path))
	}
	if t := a.doc.Deck.Meta["title"]; t != "" {
		return safeName(t)
	}
	return "Deck"
}

func (a *App) exportPDF() {
	a.reparse()
	path, _, ok := saveFileDialog(a.wnd.Hwnd(), a.path, a.baseName(),
		[]winsh.COMDLG_FILTERSPEC{{Name: "PDF document (*.pdf)", Spec: "*.pdf"}}, []string{"pdf"}, 0)
	if !ok {
		return
	}
	logged := diag.File("export", path)
	restore := waitCursor()
	pages := a.r.Pages(a.doc)
	data, err := pdf.Write(pages, a.doc.Deck.Meta["title"], a.doc.Deck.Meta["author"])
	if err == nil {
		err = writeFileAtomic(path, data)
	}
	restore()
	logged(err)
	if err != nil {
		a.fileError("export", path, err)
		return
	}
	ret, _ := a.wnd.Hwnd().MessageBox(fmt.Sprintf("%s is saved, %d slides.\n\nOpen it now?", filepath.Base(path), len(pages)),
		appName, co.MB_YESNO|co.MB_ICONINFORMATION)
	if ret == co.ID_YES {
		shellOpen(a.wnd.Hwnd(), path)
	}
}

// exportHTML saves the deck as one HTML file that plays it in a browser.
// The file type picks whether the speaker notes go in.
func (a *App) exportHTML() {
	a.reparse()
	path, kind, ok := saveFileDialog(a.wnd.Hwnd(), a.path, a.baseName(),
		[]winsh.COMDLG_FILTERSPEC{
			{Name: "Web page with speaker notes (*.html)", Spec: "*.html;*.htm"},
			{Name: "Web page without speaker notes (*.html)", Spec: "*.html;*.htm"},
		}, []string{"html", "html"}, 0)
	if !ok {
		return
	}
	logged := diag.File("export", path)
	restore := waitCursor()
	pages := a.r.Pages(a.doc)
	data, err := html.Write(pages, a.doc.Deck.Meta, kind == 0)
	if err == nil {
		err = writeFileAtomic(path, data)
	}
	restore()
	logged(err)
	if err != nil {
		a.fileError("export", path, err)
		return
	}
	ret, _ := a.wnd.Hwnd().MessageBox(fmt.Sprintf("%s is saved, %d slides.\n\nOpen it in the browser now?", filepath.Base(path), len(pages)),
		appName, co.MB_YESNO|co.MB_ICONINFORMATION)
	if ret == co.ID_YES {
		shellOpen(a.wnd.Hwnd(), path)
	}
}

// exportPictures saves every slide as a PNG picture of 1920 by 1080 (for
// a slide of 1280 by 720) in a folder.
func (a *App) exportPictures() {
	a.reparse()
	start := ""
	if a.path != "" {
		start = filepath.Dir(a.path)
	}
	dir, ok := pickFolder(a.wnd.Hwnd(), start)
	if !ok {
		return
	}
	logged := diag.File("export", dir)
	restore := waitCursor()
	pages := a.r.Pages(a.doc)
	base := a.baseName()
	var err error
	for i, p := range pages {
		var b bytes.Buffer
		if err = png.Encode(&b, raster.Draw(p, 1920/p.W)); err != nil {
			break
		}
		if err = writeFileAtomic(filepath.Join(dir, fmt.Sprintf("%s-%02d.png", base, i+1)), b.Bytes()); err != nil {
			break
		}
	}
	restore()
	logged(err)
	if err != nil {
		a.fileError("export to", dir, err)
		return
	}
	a.wnd.Hwnd().MessageBox(fmt.Sprintf("%d pictures are saved in %s, as %s-01.png and on.", len(pages), dir, base),
		appName, co.MB_ICONINFORMATION)
}

func (a *App) fileError(verb, path string, err error) {
	reason := err.Error()
	if pe, ok := err.(*os.PathError); ok {
		reason = pe.Err.Error()
	}
	a.wnd.Hwnd().MessageBox(fmt.Sprintf("Cannot %s %s.\n\n%s", verb, path, reason), appName, co.MB_ICONEXCLAMATION)
}
