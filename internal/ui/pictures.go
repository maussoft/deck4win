//go:build windows

package ui

// Adding pictures to a slide: from a file, the clipboard, or dropped on
// the window. They are kept next to the deck.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/png"
	"path/filepath"
	"strings"

	"github.com/maussoft/deck4win/internal/deck"
	"github.com/maussoft/deck4win/internal/doc"
	"github.com/maussoft/deck4win/internal/render"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
	"github.com/rodrigocfd/windigo/x/winsh"
)

var pictureTypes = []winsh.COMDLG_FILTERSPEC{
	{Name: "Pictures (*.png, *.jpg, *.gif, *.svg)", Spec: "*.png;*.jpg;*.jpeg;*.gif;*.svg"},
}

func init() {
	// The text boxes show an SVG as a bitmap.
	doc.ConvertImage = func(data []byte) []byte {
		im, err := render.DecodeImage("picture", data)
		if err != nil || im.Format != "svg" {
			return nil
		}
		w, h := im.W, im.H
		if most := max(w, h); most > 1600 {
			w, h = max(1, w*1600/most), max(1, h*1600/most)
		}
		var b bytes.Buffer
		img := im.Rasterize(w, h)
		if img == nil || png.Encode(&b, img) != nil {
			return nil
		}
		return b.Bytes()
	}
}

// hasFolder makes sure that the deck has a folder for its pictures.
func (a *App) hasFolder() bool {
	if a.path != "" {
		return true
	}
	ret, _ := a.wnd.Hwnd().MessageBox("Pictures are kept in the folder of the deck. Save the deck first?", appName, co.MB_OKCANCEL|co.MB_ICONINFORMATION)
	if ret != co.ID_OK {
		return false
	}
	return a.saveAs()
}

// addPictures puts picture files in the folder of the deck and returns
// their links.
func (a *App) addPictures(paths []string) []string {
	var links []string
	for _, p := range paths {
		_, err := a.r.Images.Load(p)
		if err == nil {
			var rel string
			if rel, err = doc.AddPicture(a.dir(), p); err == nil {
				links = append(links, doc.PictureLink(rel))
				continue
			}
		}
		a.fileError("add", p, err)
	}
	return links
}

// choosePicture asks for a picture and returns the link to it.
func (a *App) choosePicture() (string, bool) {
	if !a.hasFolder() {
		return "", false
	}
	path, ok := openFileDialog(a.wnd.Hwnd(), a.path, pictureTypes)
	if !ok {
		return "", false
	}
	links := a.addPictures([]string{path})
	return strings.Join(links, ""), len(links) == 1
}

func pictureMarkdown(links []string) []string {
	var out []string
	for _, l := range links {
		out = append(out, deck.PictureMarkdown(altOf(l), l))
	}
	return out
}

// altOf makes a description of the name of a picture.
func altOf(link string) string {
	if strings.HasPrefix(link, "data:") {
		return ""
	}
	name := strings.NewReplacer("%20", " ", "%28", "(", "%29", ")", "%3C", "<", "%3E", ">", "%25", "%").Replace(link[strings.LastIndex(link, "/")+1:])
	return strings.TrimSuffix(name, filepath.Ext(name))
}

// ---- in the slide ----

// insertPicture asks for a picture for the box with the keyboard.
func (sm *slideMode) insertPicture() {
	if sm.loaded < 0 {
		return
	}
	at := sm.focused()
	if link, ok := sm.a.choosePicture(); ok {
		sm.putPictures(at, []string{link})
	}
}

// dropPictures adds picture files to box at, -1 for one with room.
func (sm *slideMode) dropPictures(at int, paths []string) {
	if sm.loaded < 0 || !sm.a.hasFolder() {
		return
	}
	if links := sm.a.addPictures(paths); len(links) > 0 {
		sm.putPictures(at, links)
	}
}

func (sm *slideMode) putPictures(at int, links []string) {
	sm.commit()
	pictures := pictureMarkdown(links)
	boxes := sm.current()
	if at >= len(boxes) {
		at = -1
	}
	boxes, in := deck.PlacePictures(boxes, at, pictures, sm.room)
	if in >= 0 {
		sm.setBoxes(boxes, in)
		return
	}
	// In the text, at the caret.
	markdown := strings.Join(pictures, " ")
	var rtf [][]byte
	for _, l := range links {
		rtf = append(rtf, sm.part.PictureRTF(doc.Picture{Image: *deck.NewImage(l, altOf(l), "")}))
	}
	sm.parts[at].InsertPictures(rtf)
	sm.notePictures(at)
	sm.touched[at], sm.typed[at], sm.dirty = true, true, true
	now := sm.current()
	for _, l := range links {
		if !strings.Contains(now[at].Text, "]("+l) {
			// The text box did not take it: it goes below the text.
			boxes[at].Text += "\n\n" + markdown
			sm.setBoxes(boxes, at)
			return
		}
	}
	sm.lastFocus = sm.box(at)
	sm.commit()
	sm.focus()
}

// ---- the picture that is selected in the text ----

// selectedPicture is a picture in the text, alone in the selection of the box
// that has the keyboard or had it last. Its height and place are in the
// property grid.
type selectedPicture struct {
	box int
	at  int32
	doc.Picture
}

// selectionChanged shows the properties of the picture that is selected.
func (sm *slideMode) selectionChanged() {
	if sm.filling || !sm.on || sm.part == nil {
		return
	}
	var now *selectedPicture
	if i := sm.focused(); i >= 0 && !sm.boxes[i].Picture {
		if rtf := sm.parts[i].pictureRTF(); rtf != nil {
			if pic := sm.part.Picture(rtf); pic != nil {
				now = &selectedPicture{i, sm.parts[i].selection().Min, *pic}
			}
		}
	}
	if inWine && len(sm.parts) > 0 {
		for i := range sm.boxes {
			invalidate(sm.parts[i].hwnd) // the frame around it
		}
	}
	if now == nil && sm.selected == nil || now != nil && sm.selected != nil && *now == *sm.selected {
		return
	}
	sm.selected = now
	sm.showProps()
}

// imageChanged takes a change of the selected picture in the property grid.
func (sm *slideMode) imageChanged(key, value string) {
	was := sm.selected
	if was == nil {
		return
	}
	pic := was.Picture
	switch key {
	case "image.height":
		var im deck.Image
		im.Style(value)
		if value == "" || strings.ContainsAny(value, "0123456789") {
			pic.Lines = im.Lines
		}
	case "image.align":
		pic.Align = value
	}
	b := sm.parts[was.box]
	one := charRange{was.at, was.at + 1}
	sm.filling = true
	b.setSelection(one)
	if rtf := b.pictureRTF(); pic != was.Picture && rtf != nil {
		if there := sm.part.Picture(rtf); there != nil && *there == was.Picture {
			b.ReplaceSelection(sm.part.PictureRTF(pic))
			b.setSelection(one)
			sm.touched[was.box], sm.typed[was.box], sm.dirty = true, true, true
		}
	}
	sm.filling = false
	sm.commit()
	sm.selectionChanged()
	sm.showProps() // the height as it is written
}

// removePicture empties the picture box with the keyboard.
func (sm *slideMode) removePicture() {
	at := sm.focused()
	if boxes := sm.current(); at >= 0 && at < len(boxes) && boxes[at].Picture && !boxes[at].Empty() {
		sm.setBoxes(deck.RemovePicture(boxes, at), at)
	}
}

// pictureToBackground makes the picture of a box the background of the
// slide.
func (sm *slideMode) pictureToBackground() {
	at := sm.focused()
	boxes := sm.current()
	if at < 0 || at >= len(boxes) {
		return
	}
	if pics := boxes[at].Pictures(); len(pics) == 1 {
		sm.meta.Background = pics[0].Src
		sm.setBoxes(deck.RemovePicture(boxes, at), at)
	}
}

// backgroundToPicture moves the background of the slide to a column.
func (sm *slideMode) backgroundToPicture() {
	link := sm.meta.Background
	if link == "" || strings.EqualFold(link, "none") {
		return
	}
	link = strings.NewReplacer(" ", "%20", "(", "%28", ")", "%29").Replace(filepath.ToSlash(link))
	boxes, in := deck.PlacePictures(sm.current(), -1, pictureMarkdown([]string{link}), sm.room)
	sm.meta.Background = ""
	sm.setBoxes(boxes, in)
}

// Choices of the menu of a background in the property grid.
const (
	menuChoose = menuBase + 1 + iota
	menuToColumn
	menuNoPicture
	menuDefault
)

// pickBackground shows the menu for the background of the slide or the
// deck.
func (sm *slideMode) pickBackground(key string, at win.POINT) {
	a := sm.a
	sm.commit()
	if a.doc == nil || sm.loaded < 0 {
		return
	}
	value := sm.meta.Background
	if key != "background" {
		value = a.doc.Deck.Meta["background"]
	}
	m, _ := win.CreatePopupMenu()
	defer m.DestroyMenu()
	items(m, int(menuChoose), "&Choose picture...")
	if key == "background" {
		items(m, int(menuToColumn), "&Move to a column")
		enableItems(m, value != "" && !strings.EqualFold(value, "none"), menuToColumn)
		items(m, int(menuNoPicture), "&No picture") // also when the deck has one
	}
	items(m, nil, int(menuDefault), "&Default")
	enableItems(m, value != "", menuDefault)
	switch a.popup(m, at) {
	case menuChoose:
		if link, ok := a.choosePicture(); ok {
			sm.propChanged(key, link)
			sm.showProps()
		}
	case menuToColumn:
		sm.backgroundToPicture()
	case menuNoPicture:
		sm.propChanged(key, "none")
		sm.showProps()
	case menuDefault:
		sm.propChanged(key, "")
		sm.showProps()
	}
}

// ---- the clipboard ----

const (
	cfDIB   = 8
	cfHDrop = 15
)

// clipboardHasPicture tells whether pasting gives a picture. Text wins:
// programs such as Excel copy a picture of the text with it.
func clipboardHasPicture() bool {
	has := func(format uintptr) bool {
		r, _, _ := procIsClipboardFormatAvailable.Call(format)
		return r != 0
	}
	if has(cfHDrop) {
		return len(clipboardPictureFiles()) > 0
	}
	return has(cfDIB) && !has(cfUnicodeText)
}

func clipboardPictureFiles() []string {
	c, err := win.OpenClipboard(0)
	if err != nil {
		return nil
	}
	defer c.CloseClipboard()
	h, _, _ := procGetClipboardData.Call(cfHDrop)
	if h == 0 {
		return nil
	}
	files, _ := win.HDROP(h).DragQueryFile()
	return pictureFiles(files)
}

func pictureFiles(files []string) []string {
	var out []string
	for _, f := range files {
		if doc.IsPictureFile(f) {
			out = append(out, f)
		}
	}
	return out
}

// pastePicture puts the picture on the clipboard in box at.
func (sm *slideMode) pastePicture(at int) {
	if files := clipboardPictureFiles(); len(files) > 0 {
		sm.dropPictures(at, files)
		return
	}
	c, err := win.OpenClipboard(sm.a.wnd.Hwnd())
	if err != nil {
		return
	}
	dib, err := c.GetClipboardData(co.CF(cfDIB))
	c.CloseClipboard()
	if err != nil {
		return
	}
	data := doc.DIBToPNG(dib)
	if data == nil {
		sm.a.fileError("paste", "the picture", errors.New("The picture on the clipboard cannot be read."))
		return
	}
	if sm.loaded < 0 || !sm.a.hasFolder() {
		return
	}
	sum := sha256.Sum256(data)
	name, err := doc.SavePicture(sm.a.dir(), "picture-"+hex.EncodeToString(sum[:4])+".png", data)
	if err != nil {
		sm.a.fileError("save", "the picture", err)
		return
	}
	sm.putPictures(at, []string{doc.PictureLink(name)})
}

// renderOn draws a page at w by h pixels on a colour.
func renderOn(p *render.Page, w, h int, c uint32) *dib {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = byte(c), byte(c>>8), byte(c>>16), 0xFF
	}
	return drawDIB(img, p)
}
