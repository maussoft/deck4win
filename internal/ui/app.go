//go:build windows

package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"github.com/maussoft/deck4win/internal/config"
	"github.com/maussoft/deck4win/internal/deck"
	"github.com/maussoft/deck4win/internal/fonts"
	"github.com/maussoft/deck4win/internal/render"
	"github.com/maussoft/deck4win/internal/theme"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

const (
	appName  = "deck4win"
	repoURL  = "https://github.com/maussoft/deck4win"
	author   = "Maussoft B.V."
	untitled = "Deck"
	iconId   = 1 // RT_GROUP_ICON "#1" in winres/winres.json

	timerParse = 1

	capLogPxY = 90 // LOGPIXELSY
)

// Commands of the toolbar, the menus and the keyboard.
const (
	cmdNew uint16 = 0x9000 + iota
	cmdNewWindow
	cmdOpen
	cmdSave
	cmdSaveAs
	cmdExportPDF
	cmdExportPictures
	cmdExportHTML
	cmdExit
	cmdUndo
	cmdRedo
	cmdCut
	cmdCopy
	cmdPaste
	cmdSelectAll
	cmdFind
	cmdFindNext
	cmdReplace
	cmdNewSlide
	cmdPrevSlide
	cmdNextSlide
	cmdFirstSlide
	cmdLastSlide
	cmdDuplicateSlide
	cmdDeleteSlide
	cmdMoveSlideUp
	cmdMoveSlideDown
	cmdThemeMenu
	cmdLayoutMenu
	cmdEditTheme
	cmdThemeFolder
	cmdReload
	cmdPresent
	cmdPresentHere
	cmdPresentScreen
	cmdStatusBar
	cmdZoomIn
	cmdZoomOut
	cmdBold
	cmdItalic
	cmdStrike
	cmdCode
	cmdHeading
	cmdBullets
	cmdNumbers
	cmdIndent
	cmdOutdent
	cmdInsertPicture
	cmdRemovePicture
	cmdPictureToBackground
	cmdHelp
	cmdUpdate
	cmdAbout
	cmdMenu0 // cmdMenu0+i opens menu i of the menu row
	cmdMenu1
	cmdMenu2
	cmdMenu3
	cmdMenu4
	cmdMenu5
	cmdRecent // cmdRecent+i opens recent file i
	cmdLast   = cmdRecent + config.MaxRecent
)

// Menu item IDs for the dropdown menus, which return their choice.
const (
	menuBase   = 0xA000
	menuTheme  = menuBase + 0x100 // + index in the theme list
	menuLayout = menuBase + 0x200 // + 1 + index in the layout list; + 0 is automatic
)

// App is the main window with its deck.
type App struct {
	wnd        *ui.Main
	tb         *Toolbar
	ed         *Editor
	pv         *Preview
	sm         *slideMode
	sb         *StatusBar
	cfg        *config.Settings
	cfgDir     string
	layoutBmps []uintptr // the pictures in the last layout menu
	demo       bool      // a made-up deck, and no settings are kept
	version    string

	path  string // empty for a new deck
	crlf  bool   // the file has Windows line ends
	saved string // the text as it is on disk, to tell whether it changed
	title string

	r     *render.Renderer
	doc   *render.Document
	text  string // the text doc was parsed from
	slide int    // the slide the caret is on

	dragging   bool // the splitter
	presenting bool
	themes     []string // the theme menu, as shown

	find findState
}

// Options are the command line arguments.
type Options struct {
	Path string
	Demo bool // open a deck that is made up, and keep no settings
}

// Run shows the main window and returns the exit code.
func Run(version string, opts Options) int {
	a := &App{version: version, demo: opts.Demo, r: render.New()}
	if a.demo {
		a.cfg = config.Default()
	} else {
		a.cfgDir, _ = config.Dir()
		a.cfg = config.Load(a.cfgDir)
	}
	initTheme()

	a.wnd = ui.NewMain(ui.OptsMain().
		Title(untitled + " - " + appName).
		ClassIconId(iconId).
		ClassBrush(win.HBRUSH(0)).
		AccelTable(accelerators()).
		Size(ui.Dpi(1200, 720)).
		Center(true).
		CmdShow(a.showCommand()).
		Style(co.WS_OVERLAPPEDWINDOW | co.WS_CLIPCHILDREN))
	a.tb = newToolbar(a.wnd)
	a.pv = newPreview(a.wnd)
	a.sm = newSlideMode(a)
	a.sb = newStatusBar(a.wnd)
	a.events(opts)
	return a.wnd.RunAsMain()
}

func accelerators() win.HACCEL {
	const ctrl = co.ACCELF_VIRTKEY | co.ACCELF_CONTROL
	const ctrlShift = ctrl | co.ACCELF_SHIFT
	const alt = co.ACCELF_VIRTKEY | co.ACCELF_ALT
	const shift = co.ACCELF_VIRTKEY | co.ACCELF_SHIFT
	key := func(k byte) co.VK { return co.VK(k) }
	h, _ := win.CreateAcceleratorTable(
		win.ACCEL{FVirt: ctrl, Key: key('N'), Cmd: cmdNew},
		win.ACCEL{FVirt: ctrlShift, Key: key('N'), Cmd: cmdNewWindow},
		win.ACCEL{FVirt: ctrl, Key: key('O'), Cmd: cmdOpen},
		win.ACCEL{FVirt: ctrl, Key: key('S'), Cmd: cmdSave},
		win.ACCEL{FVirt: ctrlShift, Key: key('S'), Cmd: cmdSaveAs},
		win.ACCEL{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F12, Cmd: cmdSaveAs},
		win.ACCEL{FVirt: ctrl, Key: key('W'), Cmd: cmdExit},
		win.ACCEL{FVirt: ctrl, Key: co.VK_RETURN, Cmd: cmdNewSlide},
		win.ACCEL{FVirt: ctrl, Key: co.VK_PRIOR, Cmd: cmdPrevSlide},
		win.ACCEL{FVirt: ctrl, Key: co.VK_NEXT, Cmd: cmdNextSlide},
		win.ACCEL{FVirt: ctrl, Key: key('R'), Cmd: cmdReload},
		win.ACCEL{FVirt: ctrlShift, Key: key('D'), Cmd: cmdDuplicateSlide},
		win.ACCEL{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F5, Cmd: cmdPresent},
		win.ACCEL{FVirt: shift, Key: co.VK_F5, Cmd: cmdPresentHere},
		win.ACCEL{FVirt: ctrl, Key: co.VK_OEM_PLUS, Cmd: cmdZoomIn},
		win.ACCEL{FVirt: ctrl, Key: co.VK_OEM_MINUS, Cmd: cmdZoomOut},
		win.ACCEL{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F1, Cmd: cmdHelp},
		win.ACCEL{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F10, Cmd: cmdMenu0},
		win.ACCEL{FVirt: alt, Key: key('F'), Cmd: cmdMenu0},
		win.ACCEL{FVirt: alt, Key: key('E'), Cmd: cmdMenu1},
		win.ACCEL{FVirt: alt, Key: key('S'), Cmd: cmdMenu2},
		win.ACCEL{FVirt: alt, Key: key('T'), Cmd: cmdMenu3},
		win.ACCEL{FVirt: alt, Key: key('V'), Cmd: cmdMenu4},
		win.ACCEL{FVirt: alt, Key: key('H'), Cmd: cmdMenu5},
	)
	return h
}

const wmStart = co.WM(wmUser + 100)

func (a *App) events(opts Options) {
	on := a.wnd.On()
	on.WmCreate(func(_ ui.WmCreate) int {
		a.ed = newEditor(a.wnd.Hwnd())
		a.subclassEditor()
		a.sm.create()
		a.restoreWindow()
		procDragAcceptFiles.Call(uintptr(a.wnd.Hwnd()), 1)
		a.pv.showNotes = false // the notes have a box of their own
		a.pv.OnWheel = func(delta int) {
			if delta < 0 {
				a.command(cmdNextSlide)
			} else {
				a.command(cmdPrevSlide)
			}
		}
		a.pv.OnDblClick = func() { a.present(a.slide) }
		a.tb.OnCommand = a.command
		a.tb.OnDrop = a.dropdown
		a.tb.OnMenu = a.menuBar
		a.applyTheme()
		a.layout()
		a.wnd.Hwnd().PostMessage(wmStart, 0, 0)
		return 0
	})
	on.Wm(wmStart, func(_ ui.Wm) uintptr {
		a.ed.Hwnd().SetFocus()
		a.start(opts)
		a.sm.setOn(true)
		return 0
	})
	on.WmSize(func(p ui.WmSize) {
		if p.Request() != co.SIZE_REQ_MINIMIZED {
			a.layout()
		}
	})
	on.WmEraseBkgnd(func(p ui.WmEraseBkgnd) int {
		// Only the splitter is not covered by the children.
		rc, _ := a.wnd.Hwnd().GetClientRect()
		fillRect(uintptr(p.Hdc()), &rc, colors.bar)
		a.sm.paintLabels(uintptr(p.Hdc()))
		return 1
	})
	on.WmSetFocus(func(_ ui.WmSetFocus) {
		if a.ed != nil {
			a.sm.focus()
		}
	})
	on.WmActivate(func(p ui.WmActivate) {
		if p.Event() != co.WA_INACTIVE && !p.IsMinimized() {
			// A theme or a picture may have been changed in another program.
			if a.doc != nil && !a.presenting {
				a.text = ""
				a.reparse()
				a.sm.redrawPictures()
			}
			a.redraw()
		}
	})
	on.WmClose(func() {
		a.sm.commit()
		if !a.confirmSave() {
			return
		}
		a.saveSettings()
		a.closeFind()
		a.wnd.Hwnd().DestroyWindow()
	})
	on.Wm(co.WM_QUERYENDSESSION, func(_ ui.Wm) uintptr {
		if a.confirmSave() {
			a.saveSettings()
			return 1
		}
		return 0
	})
	on.WmDropFiles(func(p ui.WmDropFiles) {
		files, err := p.HDrop().DragQueryFile()
		p.HDrop().DragFinish()
		if err != nil || len(files) == 0 {
			return
		}
		procSetForegroundWindow.Call(uintptr(a.wnd.Hwnd()))
		if pics := pictureFiles(files); len(pics) > 0 {
			a.sm.dropPictures(-1, pics)
			return
		}
		if a.confirmSave() {
			a.open(files[0])
		}
	})
	on.WmGetMinMaxInfo(func(p ui.WmGetMinMaxInfo) {
		p.Info().PtMinTrackSize = win.POINT{X: int32(ui.DpiX(560)), Y: int32(ui.DpiY(360))}
	})
	on.WmTimer(timerParse, func() {
		a.wnd.Hwnd().KillTimer(timerParse)
		a.reparse()
	})
	for _, msg := range []co.WM{wmSettingChange, co.WM_SYSCOLORCHANGE, co.WM_THEMECHANGED} {
		on.Wm(msg, func(p ui.Wm) uintptr {
			if loadTheme() || p.Msg != wmSettingChange {
				a.applyTheme()
			}
			return a.wnd.Hwnd().DefWindowProc(p.Msg, p.WParam, p.LParam)
		})
	}
	// The editor's notifications.
	on.WmCommand(editorID, co.CMD(enChange), func() {
		a.updateTitle()
		a.wnd.Hwnd().SetTimer(timerParse, 250)
	})
	on.WmNotify(editorID, co.NM(enSelChange), func(_ unsafe.Pointer) uintptr {
		a.followCaret()
		return 0
	})
	on.WmContextMenu(func(p ui.WmContextMenu) {
		if p.RightClickedWindow() == a.ed.Hwnd() {
			a.contextMenu(p.CursorPos())
		}
	})
	// The splitter between the editor and the preview.
	on.WmSetCursor(func(p ui.WmSetCursor) bool {
		if p.Hwnd() == a.wnd.Hwnd() && p.Raw.LParam.LoWord() == 1 { // HTCLIENT
			pt, err := win.GetCursorPos()
			if err == nil {
				a.wnd.Hwnd().ScreenToClientPt(&pt)
				if inRect(a.splitRect(), pt) {
					procSetCursor.Call(loadCursor(32644)) // IDC_SIZEWE
					return true
				}
			}
		}
		return a.wnd.Hwnd().DefWindowProc(co.WM_SETCURSOR, p.Raw.WParam, p.Raw.LParam) != 0
	})
	on.WmLButtonDown(func(p ui.WmMouse) {
		if inRect(a.splitRect(), p.Pos()) {
			a.dragging = true
			procSetCapture.Call(uintptr(a.wnd.Hwnd()))
		}
	})
	on.WmMouseMove(func(p ui.WmMouse) {
		if a.dragging {
			rc, _ := a.wnd.Hwnd().GetClientRect()
			if rc.Right > 0 {
				a.cfg.Split = max(0.2, min(0.8, float64(p.Pos().X)/float64(rc.Right)))
				a.layout()
			}
		}
	})
	on.WmLButtonUp(func(_ ui.WmMouse) {
		if a.dragging {
			a.dragging = false
			procReleaseCapture.Call()
		}
	})
	a.sm.events(on)
	on.Wm(findMsg(), func(p ui.Wm) uintptr {
		a.findMessage(p.LParam)
		return 0
	})

	for id := cmdNew; id < cmdLast; id++ {
		on.WmCommandAccelMenu(id, func() { a.command(id) })
	}
}

// command runs a command of the toolbar, a menu or the keyboard.
func (a *App) command(id uint16) {
	switch {
	case id >= cmdRecent && id < cmdRecent+config.MaxRecent:
		i := int(id - cmdRecent)
		if i < len(a.cfg.Recent) && a.confirmSave() {
			a.open(a.cfg.Recent[i])
		}
		return
	case id >= cmdMenu0 && id <= cmdMenu5:
		a.tb.ShowMenu(int(id - cmdMenu0))
		return
	}
	if a.sm.on {
		switch {
		case id >= cmdBold && id <= cmdOutdent:
			a.sm.format(id)
			return
		case id >= cmdUndo && id <= cmdSelectAll:
			if a.sm.edit(id) {
				return
			}
		}
		// Everything else sees the deck with the slide in the boxes.
		a.sm.commit()
	}
	switch id {
	case cmdNew:
		if a.confirmSave() {
			a.newDocument()
		}
	case cmdNewWindow:
		a.newWindow()
	case cmdOpen:
		a.openDialog()
	case cmdSave:
		a.save()
	case cmdSaveAs:
		a.saveAs()
	case cmdExportPDF:
		a.exportPDF()
	case cmdExportPictures:
		a.exportPictures()
	case cmdExportHTML:
		a.exportHTML()
	case cmdExit:
		a.wnd.Hwnd().PostMessage(co.WM_CLOSE, 0, 0)
	case cmdUndo:
		a.undoDeck(a.ed.Undo)
	case cmdRedo:
		a.undoDeck(a.ed.Redo)
	case cmdCut:
		a.ed.Cut()
	case cmdCopy:
		a.ed.Copy()
	case cmdPaste:
		a.ed.Paste()
	case cmdSelectAll:
		a.ed.SelectAll()
	case cmdFind:
		a.showFind(false)
	case cmdFindNext:
		a.findNext()
	case cmdReplace:
		a.showFind(true)
	case cmdNewSlide:
		a.newSlide()
	case cmdPrevSlide:
		a.reparse()
		a.goToSlide(a.slide - 1)
	case cmdNextSlide:
		a.reparse()
		a.goToSlide(a.slide + 1)
	case cmdDuplicateSlide:
		a.slideOp(func(d *deck.Document, sel []int) []int { return d.CopySlides(sel, sel[len(sel)-1]+1) })
	case cmdDeleteSlide:
		a.slideOp(func(d *deck.Document, sel []int) []int { return d.DeleteSlides(sel) })
	case cmdMoveSlideUp:
		a.slideOp(func(d *deck.Document, sel []int) []int { return d.ShiftSlides(sel, -1) })
	case cmdMoveSlideDown:
		a.slideOp(func(d *deck.Document, sel []int) []int { return d.ShiftSlides(sel, 1) })
	case cmdFirstSlide:
		a.goToSlide(0)
	case cmdLastSlide:
		a.reparse()
		a.goToSlide(len(a.doc.Deck.Slides) - 1)
	case cmdThemeMenu:
		a.tb.ShowDrop(cmdThemeMenu)
	case cmdLayoutMenu:
		a.tb.ShowDrop(cmdLayoutMenu)
	case cmdEditTheme:
		a.editTheme()
	case cmdThemeFolder:
		dir := theme.UserDir()
		os.MkdirAll(dir, 0o755)
		shellOpen(a.wnd.Hwnd(), dir)
	case cmdReload:
		a.text = ""
		a.reparse()
		a.sm.redrawPictures()
	case cmdPresent:
		a.present(0)
	case cmdPresentHere:
		a.reparse()
		a.present(a.slide)
	case cmdPresentScreen:
		a.cfg.PresentHere = !a.cfg.PresentHere
	case cmdStatusBar:
		a.cfg.StatusBar = !a.cfg.StatusBar
		a.layout()
	case cmdZoomIn:
		a.zoom(1)
	case cmdZoomOut:
		a.zoom(-1)
	case cmdInsertPicture:
		a.sm.insertPicture()
	case cmdRemovePicture:
		a.sm.removePicture()
	case cmdPictureToBackground:
		a.sm.pictureToBackground()
	case cmdHelp:
		shellOpen(a.wnd.Hwnd(), repoURL+"#readme")
	case cmdUpdate:
		a.checkForUpdates()
	case cmdAbout:
		showAbout(a)
	}
	if id != cmdExit && a.ed != nil && a.wnd.Hwnd().IsWindow() && !a.presenting {
		if a.sm.on {
			// A layout, an undo or a theme may have changed the slide.
			a.sm.slideShown(a.slide)
		}
		if focus, _, _ := procGetFocus.Call(); focus == 0 || win.HWND(focus) == a.tb.Hwnd() || win.HWND(focus) == a.pv.Hwnd() || win.HWND(focus) == a.ed.Hwnd() && a.sm.on {
			a.sm.focus()
		}
	}
}

// setDeckMeta sets a field of the document meta; "" removes it. A
// transition keeps its duration when only the duration would change.
func (a *App) setDeckMeta(key, value string) {
	a.reparse()
	d := deck.ParseDocument(a.text)
	if key == "transition" && value != "" && firstWord(d.Get(key)) == value {
		return
	}
	d.Set(key, value)
	a.ed.SetSelection(0, a.ed.TextLength())
	a.ed.ReplaceSelection(strings.ReplaceAll(d.Format(), "\n", "\r"))
	a.reparse()
	a.sm.loaded = -1
	a.goToSlide(a.slide)
}

// slideOp changes the selected slides: op changes the deck as a document
// and returns the slides to select, or nil to change nothing. The whole
// change is one undo step.
func (a *App) slideOp(op func(d *deck.Document, sel []int) []int) {
	a.reparse()
	d := deck.ParseDocument(a.text)
	sel := slices.Clone(a.sm.drawer.selected())
	if len(sel) == 0 || sel[len(sel)-1] >= len(d.Slides) {
		return
	}
	k := max(0, slices.Index(sel, a.slide))
	now := op(d, sel)
	if len(now) == 0 {
		return
	}
	a.ed.SetSelection(0, a.ed.TextLength())
	a.ed.ReplaceSelection(strings.ReplaceAll(d.Format(), "\n", "\r"))
	a.reparse()
	a.sm.loaded = -1
	// The slide that was shown stays the one that is shown.
	cur := now[min(k, len(now)-1)]
	a.goToSlide(cur)
	a.sm.drawer.selectSlides(now, cur, cur)
}

// undoDeck undoes or redoes a change of the deck, such as moving slides.
func (a *App) undoDeck(undo func()) {
	i := a.slide
	undo()
	a.reparse()
	a.sm.loaded = -1
	a.sm.drawer.sel = slideSelection{} // other slides may be there now
	a.goToSlide(i)
}

// ---- the deck ----

// reparse reads the editor's text again when it changed, and shows the
// slide the caret is on.
func (a *App) reparse() {
	a.wnd.Hwnd().KillTimer(timerParse)
	text := a.ed.Text()
	if text != a.text || a.doc == nil {
		a.text = text
		a.doc = a.r.Open(text, a.dir())
	}
	a.slide = a.doc.Deck.SlideAt(a.ed.CaretLine())
	a.showSlide()
}

// dir is the deck's folder, which its pictures and themes are relative
// to; a new deck uses the current folder.
func (a *App) dir() string {
	if a.path != "" {
		return filepath.Dir(a.path)
	}
	d, _ := os.Getwd()
	return d
}

// followCaret shows the slide the caret moved to.
func (a *App) followCaret() {
	if a.doc == nil {
		return
	}
	i := a.doc.Deck.SlideAt(a.ed.CaretLine())
	if i != a.slide {
		a.slide = i
		a.showSlide()
	}
}

// showSlide renders the current slide in the preview.
func (a *App) showSlide() {
	slides := a.doc.Deck.Slides
	if len(slides) == 0 {
		a.pv.message = "No slides"
		a.pv.SetPage(nil)
		a.updateStatus(nil)
		return
	}
	a.slide = max(0, min(a.slide, len(slides)-1))
	page := a.r.Slide(a.doc.Deck, a.doc.Theme, a.slide, a.doc.Dir)
	a.pv.SetPage(page)
	a.updateStatus(page)
	a.sm.slideShown(a.slide)
}

func (a *App) updateStatus(page *render.Page) {
	n := len(a.doc.Deck.Slides)
	themeName := a.doc.Theme.Name
	a.tb.SetLabel(cmdThemeMenu, themeName)
	parts := []string{fmt.Sprintf("Slide %d of %d", a.slide+1, n)}
	if page != nil {
		layout := theme.LayoutTitle(page.Layout)
		a.tb.SetLabel(cmdLayoutMenu, layout)
		if a.doc.Deck.Slides[a.slide].Layout == "" {
			layout += " (automatic)"
		}
		parts = append(parts, "Layout: "+layout)
	}
	parts = append(parts, "Theme: "+themeName)
	var warnings []string
	warnings = append(warnings, a.doc.Warnings...)
	if page != nil {
		warnings = append(warnings, page.Warnings...)
	}
	if len(warnings) > 0 {
		parts = append(parts, "⚠ "+warnings[0])
		if len(warnings) > 1 {
			parts[len(parts)-1] += fmt.Sprintf(" (and %d more)", len(warnings)-1)
		}
	}
	a.sb.SetText(strings.Join(parts, "     "))
}

// goToSlide moves the caret to the start of a slide.
func (a *App) goToSlide(i int) {
	if a.doc == nil {
		return
	}
	slides := a.doc.Deck.Slides
	if len(slides) == 0 {
		return
	}
	i = max(0, min(i, len(slides)-1))
	line := slides[i].Line
	// Skip the empty lines at the start of a slide.
	lines := strings.Split(a.text, "\n")
	for line < slides[i].EndLine && line < len(lines) && strings.TrimSpace(lines[line]) == "" {
		line++
	}
	a.ed.GoToLine(line)
	a.slide = i
	a.showSlide()
}

// replaceLines replaces lines [from, to) of the file with text (with \n
// line ends), as one undo step, and puts the caret at the end of it.
func (a *App) replaceLines(from, to int, text string) {
	start := a.ed.LineStart(from)
	end := a.ed.LineStart(to)
	if to > from && end == start {
		end = a.ed.TextLength()
	}
	a.ed.SetSelection(start, end)
	a.ed.ReplaceSelection(strings.ReplaceAll(text, "\n", "\r"))
}

// newSlide adds a slide after the current one.
func (a *App) newSlide() {
	a.reparse()
	insert := "---\n\n## \n\n"
	at := len(a.doc.Deck.Slides)
	line := 0
	if at > 0 {
		s := a.doc.Deck.Slides[a.slide]
		line = s.EndLine + 1
		at = a.slide + 1
	}
	lines := strings.Split(a.text, "\n")
	if line >= len(lines) {
		// At the end of the file: the separator goes after the last line.
		insert = "\n" + strings.TrimSuffix(insert, "\n")
		if a.text == "" || strings.HasSuffix(a.text, "\n") {
			insert = strings.TrimPrefix(insert, "\n")
		}
		n := a.ed.TextLength()
		a.ed.SetSelection(n, n)
		a.ed.ReplaceSelection(strings.ReplaceAll(insert, "\n", "\r"))
	} else {
		a.replaceLines(line, line, insert)
	}
	a.reparse()
	// The caret goes after "## ".
	if at < len(a.doc.Deck.Slides) {
		s := a.doc.Deck.Slides[at]
		for l := s.Line; l <= s.EndLine && l < len(strings.Split(a.text, "\n")); l++ {
			if strings.TrimSpace(strings.Split(a.text, "\n")[l]) == "##" {
				p := a.ed.LineStart(l) + 3
				a.ed.SetSelection(p, p)
				break
			}
		}
	}
	a.ed.ScrollCaret()
	a.followCaret()
}

// setTheme names a theme in the front matter.
func (a *App) setTheme(name string) {
	a.reparse()
	lines := strings.Split(a.text, "\n")
	if len(lines) > 0 && strings.TrimRight(lines[0], " \t") == "---" {
		for i := 1; i < len(lines); i++ {
			l := strings.TrimRight(lines[i], " \t")
			if l == "---" {
				a.replaceLines(i, i, "theme: "+name+"\n")
				break
			}
			if k, _, ok := strings.Cut(l, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "theme") {
				a.replaceLines(i, i+1, "theme: "+name+"\n")
				break
			}
		}
	} else {
		a.replaceLines(0, 0, "---\ntheme: "+name+"\n---\n\n")
	}
	a.reparse()
}

// setLayouts names a layout for all selected slides.
func (a *App) setLayouts(name string) {
	// The picture of a layout with a place for it gets a column when the new
	// layout has none.
	parts := func(s *deck.SlideDoc, i int) []string {
		from, _ := render.ChooseLayout(a.doc.Deck, a.doc.Theme, i)
		old, room := render.LayoutSlots(a.doc.Theme, from, a.doc.Deck.Slides[i].Styles...), render.LayoutSlots(a.doc.Theme, name)
		if name == "" || !old.Pictures || room.Pictures || room.Parts < 2 {
			return s.Parts
		}
		return deck.Columns(deck.Boxes(s.Parts, old, true))
	}
	// Styles that the new layout does not have go.
	style := func(s *deck.SlideDoc, i int) string {
		to := name
		if to == "" {
			to, _ = render.ChooseLayout(&deck.Deck{Meta: a.doc.Deck.Meta, Slides: withoutLayout(a.doc.Deck.Slides, i)}, a.doc.Theme, i)
		}
		have, all := a.doc.Theme.Styles(to), deck.StyleNames(s.Meta.Style)
		keep := slices.DeleteFunc(slices.Clone(all), func(n string) bool { return !slices.Contains(have, n) })
		if len(keep) == len(all) {
			return s.Meta.Style
		}
		return strings.Join(keep, " ")
	}
	if len(a.sm.drawer.selected()) < 2 {
		d := deck.ParseDocument(a.text)
		if a.slide >= len(d.Slides) || style(d.Slides[a.slide], a.slide) == d.Slides[a.slide].Meta.Style && slices.Equal(parts(d.Slides[a.slide], a.slide), d.Slides[a.slide].Parts) {
			a.setLayout(name)
			return
		}
	}
	a.slideOp(func(d *deck.Document, sel []int) []int {
		for _, i := range sel {
			d.Slides[i].Parts = parts(d.Slides[i], i)
			d.Slides[i].Meta.Style = style(d.Slides[i], i)
			d.Slides[i].Meta.Layout = name
		}
		return sel
	})
}

// setLayout names a layout in the front matter of the current slide; ""
// removes the name, for the automatic choice.
func (a *App) setLayout(name string) {
	a.reparse()
	if len(a.doc.Deck.Slides) == 0 {
		return
	}
	s := a.doc.Deck.Slides[a.slide]
	lines := strings.Split(a.text, "\n")
	// Layout comments, as in Marpit, go: the front matter names it now.
	for i := min(s.EndLine, len(lines)-1); i >= s.Line; i-- {
		if _, ok := deck.LayoutDirective(lines[i]); ok {
			a.replaceLines(i, i+1, "")
		}
	}
	isLayout := func(l string) bool {
		k, _, ok := strings.Cut(l, ":")
		return ok && strings.EqualFold(strings.TrimSpace(k), "layout") && !strings.HasPrefix(l, " ")
	}
	switch {
	case s.MetaEnd >= 0:
		for i := s.Sep + 1; i < s.MetaEnd; i++ {
			if !isLayout(lines[i]) {
				continue
			}
			if name != "" {
				a.replaceLines(i, i+1, "layout: "+name+"\n")
			} else if len(s.Meta) == 1 {
				// The front matter had only the layout: it goes.
				a.replaceLines(i, s.MetaEnd+1, "")
			} else {
				a.replaceLines(i, i+1, "")
			}
			a.reparse()
			return
		}
		if name != "" {
			a.replaceLines(s.Sep+1, s.Sep+1, "layout: "+name+"\n")
		}
	case name == "":
	case s.Sep >= 0:
		a.replaceLines(s.Sep+1, s.Sep+1, "layout: "+name+"\n---\n")
	case a.slide > 0:
		// A slide that starts at a heading (split: in the document meta)
		// gets a separator with its front matter.
		a.replaceLines(s.Line, s.Line, "---\nlayout: "+name+"\n---\n")
	default:
		// The first slide of a deck without front matter: an empty one for
		// the document comes first.
		a.replaceLines(0, 0, "---\n---\nlayout: "+name+"\n---\n")
	}
	a.reparse()
}

// themeList is the theme menu: the built-in themes and the .css files in
// the deck's folder, its themes folder and the user's themes folder.
func (a *App) themeList() []string {
	seen := map[string]bool{}
	var out []string
	for _, n := range theme.Builtin() {
		seen[strings.ToLower(n)] = true
		out = append(out, n)
	}
	var local []string
	dirs := []string{theme.UserDir()}
	if a.path != "" {
		dirs = append([]string{filepath.Dir(a.path), filepath.Join(filepath.Dir(a.path), "themes")}, dirs...)
	}
	for _, d := range dirs {
		entries, _ := os.ReadDir(d)
		for _, e := range entries {
			if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".css") {
				continue
			}
			n := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
			if !seen[strings.ToLower(n)] {
				seen[strings.ToLower(n)] = true
				local = append(local, n)
			}
		}
	}
	sort.Strings(local)
	return append(out, local...)
}

// editTheme opens the theme's file in the CSS editor of Windows. A
// built-in theme is copied next to the deck first; the copy then wins
// over the built-in theme of the same name.
func (a *App) editTheme() {
	a.reparse()
	src := a.doc.Theme.Source
	if strings.HasPrefix(src, "builtin:") {
		if a.path == "" {
			ret, _ := a.wnd.Hwnd().MessageBox("Save the deck first: the copy of the theme goes in the deck's folder.", appName, co.MB_OKCANCEL|co.MB_ICONINFORMATION)
			if ret != co.ID_OK || !a.saveAs() {
				return
			}
		}
		name := a.doc.Theme.Name
		css, _ := theme.BuiltinSource(name)
		target := filepath.Join(filepath.Dir(a.path), name+".css")
		if _, err := os.Stat(target); err != nil {
			ret, _ := a.wnd.Hwnd().MessageBox(fmt.Sprintf("Copy the %s theme to %s to change it?\n\nThe deck then uses the copy.", name, target),
				appName, co.MB_OKCANCEL|co.MB_ICONINFORMATION)
			if ret != co.ID_OK {
				return
			}
			if err := writeFileAtomic(target, css); err != nil {
				a.fileError("save", target, err)
				return
			}
		}
		src = target
		a.text = ""
		a.reparse()
	}
	editFile(a.wnd.Hwnd(), src)
}

// editFile opens a file with the "edit" verb of Windows, or Notepad.
func editFile(owner win.HWND, path string) {
	r, _, _ := procShellExecuteW.Call(uintptr(owner), uintptr(unsafe.Pointer(utf16Ptr("edit"))),
		uintptr(unsafe.Pointer(utf16Ptr(path))), 0, 0, 1)
	if r <= 32 {
		exec.Command("notepad.exe", path).Start()
	}
}

func (a *App) zoom(dir int) {
	sizes := []int{8, 9, 10, 11, 12, 14, 16, 18, 20, 24, 28, 32, 36}
	cur := a.cfg.FontSize
	next := cur
	if dir > 0 {
		for _, s := range sizes {
			if s > cur {
				next = s
				break
			}
		}
	} else {
		for i := len(sizes) - 1; i >= 0; i-- {
			if sizes[i] < cur {
				next = sizes[i]
				break
			}
		}
	}
	a.cfg.FontSize = next
	a.applyEditorLook()
}

// ---- window ----

func (a *App) splitRect() win.RECT {
	if a.sm.on {
		return win.RECT{}
	}
	rc, _ := a.wnd.Hwnd().GetClientRect()
	x := int32(float64(rc.Right) * a.cfg.Split)
	top := a.tb.Height()
	bottom := rc.Bottom
	if a.cfg.StatusBar {
		bottom -= a.sb.Height()
	}
	return win.RECT{Left: x, Top: top, Right: x + px(6), Bottom: bottom}
}

func (a *App) layout() {
	if a.ed == nil {
		return
	}
	rc, _ := a.wnd.Hwnd().GetClientRect()
	flags := co.SWP_NOZORDER | co.SWP_NOACTIVATE
	tbH := a.tb.Height()
	a.tb.Hwnd().SetWindowPos(0, win.POINT{}, win.SIZE{Cx: rc.Right, Cy: tbH}, flags)
	bottom := rc.Bottom
	if a.cfg.StatusBar {
		h := a.sb.Height()
		a.sb.Hwnd().SetWindowPos(0, win.POINT{Y: rc.Bottom - h}, win.SIZE{Cx: rc.Right, Cy: h}, flags|co.SWP_SHOWWINDOW)
		bottom -= h
	} else {
		a.sb.Hwnd().ShowWindow(co.SW_HIDE)
	}
	if a.sm.on {
		a.sm.layout(win.RECT{Top: tbH, Right: rc.Right, Bottom: bottom})
		return
	}
	split := a.splitRect()
	h := max(0, bottom-tbH)
	a.ed.Hwnd().SetWindowPos(0, win.POINT{Y: tbH}, win.SIZE{Cx: split.Left, Cy: h}, flags)
	a.pv.Hwnd().SetWindowPos(0, win.POINT{X: split.Right, Y: tbH}, win.SIZE{Cx: max(0, rc.Right-split.Right), Cy: h}, flags)
	procInvalidateRect.Call(uintptr(a.wnd.Hwnd()), uintptr(unsafe.Pointer(&split)), 1)
}

func (a *App) restoreWindow() {
	h := a.wnd.Hwnd()
	wp, err := h.GetWindowPlacement()
	if err == nil {
		rc := wp.RcNormalPosition
		if a.cfg.Width >= 300 && a.cfg.Height >= 200 {
			rc = win.RECT{Left: int32(a.cfg.X), Top: int32(a.cfg.Y), Right: int32(a.cfg.X + a.cfg.Width), Bottom: int32(a.cfg.Y + a.cfg.Height)}
		}
		if pos := strings.Split(os.Getenv("DECK4WIN_POS"), ","); len(pos) == 2 {
			x, errX := strconv.Atoi(pos[0])
			y, errY := strconv.Atoi(pos[1])
			if errX == nil && errY == nil {
				rc.Right, rc.Bottom = int32(x)+rc.Right-rc.Left, int32(y)+rc.Bottom-rc.Top
				rc.Left, rc.Top = int32(x), int32(y)
			}
		}
		wp.RcNormalPosition = rc
		wp.ShowCmd = co.SW_HIDE
		wp.SetLength()
		h.SetWindowPlacement(&wp)
	}
}

func (a *App) showCommand() co.SW {
	show := co.SW_SHOWNORMAL
	if a.cfg.Maximized {
		show = co.SW_SHOWMAXIMIZED
	}
	var si syscall.StartupInfo
	if syscall.GetStartupInfo(&si) == nil && si.Flags&1 != 0 {
		switch co.SW(si.ShowWindow) {
		case co.SW_SHOWMINIMIZED, co.SW_SHOWMAXIMIZED, co.SW_MINIMIZE, co.SW_SHOWMINNOACTIVE:
			show = co.SW(si.ShowWindow)
		}
	}
	return show
}

func (a *App) saveSettings() {
	if a.demo {
		return
	}
	h := a.wnd.Hwnd()
	if wp, err := h.GetWindowPlacement(); err == nil {
		rc := wp.RcNormalPosition
		a.cfg.X, a.cfg.Y = int(rc.Left), int(rc.Top)
		a.cfg.Width, a.cfg.Height = int(rc.Right-rc.Left), int(rc.Bottom-rc.Top)
		a.cfg.Maximized = h.IsZoomed()
	}
	a.cfg.Save(a.cfgDir)
}

var monoFont string

// editorFont is the first installed of the monospaced fonts of Windows
// (Wine has none of them).
func editorFont() string {
	if monoFont == "" {
		monoFont = "Consolas"
		for _, f := range []string{"Consolas", "Cascadia Mono", "Courier New"} {
			if face := fonts.System().Find([]string{f}, false, false); face.Font != nil && strings.EqualFold(face.Font.Family, f) {
				monoFont = f
				return f
			}
		}
		if face := fonts.System().Find([]string{"monospace"}, false, false); face.Font != nil {
			monoFont = face.Font.Family
		}
	}
	return monoFont
}

// applyEditorLook gives the editor its font and the colours of the mode.
func (a *App) applyEditorLook() {
	text, back := uint32(0x1F1F1F), uint32(0xFFFFFF)
	if darkMode {
		text, back = 0xE6E6E6, 0x1E1E1E
	}
	a.ed.SetLook(editorFont(), a.cfg.FontSize, text, back)
	a.ed.SetMargins(int(px(10)), int(px(10)))
	a.ed.SetWrap(a.cfg.WordWrap)
}

func (a *App) applyTheme() {
	themeFrame(a.wnd.Hwnd())
	allowDark(a.ed.Hwnd())
	if darkMode {
		setTheme(a.ed.Hwnd(), "DarkMode_Explorer")
	} else {
		setTheme(a.ed.Hwnd(), "Explorer")
	}
	a.applyEditorLook()
	if a.find.dlg != 0 {
		themeDialog(a.find.dlg)
	}
	a.redraw()
}

// redraw draws the window again, with its children.
func (a *App) redraw() {
	procRedrawWindow.Call(uintptr(a.wnd.Hwnd()), 0, 0, 0x0001|0x0004|0x0080|0x0400) // RDW_INVALIDATE | RDW_ERASE | RDW_ALLCHILDREN | RDW_FRAME
}

// name is the file name for the title bar and the messages.
func (a *App) name() string {
	if a.path == "" {
		return untitled
	}
	return filepath.Base(a.path)
}

// modified tells whether the text differs from the file; undoing all
// changes makes it unmodified again.
func (a *App) modified() bool { return a.ed.Text() != a.saved }

func (a *App) updateTitle() {
	title := a.name() + " - " + appName
	if a.modified() {
		title = "*" + title
	}
	if title != a.title {
		a.title = title
		a.wnd.Hwnd().SetWindowText(title)
	}
	a.tb.SetEnabled(cmdUndo, a.ed.CanUndo())
	a.tb.SetEnabled(cmdRedo, a.ed.CanRedo())
}

// ---- menus ----

// popup shows a menu at a screen point and returns the chosen ID.
func (a *App) popup(m win.HMENU, at win.POINT) uint16 {
	r, _ := m.TrackPopupMenu(co.TPM_RETURNCMD|co.TPM_LEFTALIGN|co.TPM_TOPALIGN, int(at.X), int(at.Y), a.wnd.Hwnd())
	return uint16(r)
}

func items(m win.HMENU, list ...any) {
	for i := 0; i < len(list); i++ {
		switch v := list[i].(type) {
		case nil:
			appendMenu(m, mfSeparator, 0, "")
		case uint16:
			i++
			appendMenu(m, mfString, uintptr(v), list[i].(string))
		case int:
			i++
			appendMenu(m, mfString, uintptr(v), list[i].(string))
		case win.HMENU:
			i++
			appendMenu(m, mfPopup, uintptr(v), list[i].(string))
		}
	}
}

func menuText(s string) string { return strings.ReplaceAll(s, "&", "&&") }

// themeMenu lists the themes, with the current one checked.
func (a *App) themeMenu() win.HMENU {
	m, _ := win.CreatePopupMenu()
	a.themes = a.themeList()
	current := strings.ToLower(a.doc.Theme.Name)
	builtin := len(theme.Builtin())
	for i, n := range a.themes {
		if i == builtin {
			items(m, nil)
		}
		label := menuText(n)
		if i < 9 {
			label = "&" + strconv.Itoa(i+1) + " " + label
		}
		items(m, menuTheme+i, label)
		m.CheckMenuItemByCmd(strings.ToLower(n) == current, uint16(menuTheme+i))
	}
	edit := "&Customize theme..."
	if !strings.HasPrefix(a.doc.Theme.Source, "builtin:") {
		edit = "&Edit theme..."
	}
	items(m, nil, cmdEditTheme, edit, cmdReload, "&Reload theme\tCtrl+R", cmdThemeFolder, "Open the &themes folder")
	return m
}

// layoutMenu lists the theme's layouts, with the slide's checked.
func (a *App) layoutMenu() win.HMENU {
	m, _ := win.CreatePopupMenu()
	if len(a.doc.Deck.Slides) == 0 {
		return m
	}
	auto, _ := render.ChooseLayout(a.doc.Deck, a.doc.Theme, a.slide)
	// The pictures of the menu before this one, which is gone by now.
	for _, b := range a.layoutBmps {
		procDeleteObject.Call(b)
	}
	a.layoutBmps = a.layoutBmps[:0]
	explicit := a.doc.Deck.Slides[a.slide].Layout
	if explicit != "" {
		auto, _ = render.ChooseLayout(&deck.Deck{Meta: a.doc.Deck.Meta, Slides: withoutLayout(a.doc.Deck.Slides, a.slide)}, a.doc.Theme, a.slide)
	}
	items(m, menuLayout, "&Automatic ("+menuText(theme.LayoutTitle(auto))+")", nil)
	m.CheckMenuItemByCmd(explicit == "", menuLayout)
	a.layoutPicture(m, menuLayout, auto, false)
	ids := map[string]int{}
	for i, n := range a.doc.Theme.Layouts() {
		ids[n] = menuLayout + 1 + i
	}
	// Columns, as the pictures make the items high: a group starts a new
	// one when the column is long enough, and a long group is divided.
	const enough, most = 8, 12
	groups := a.doc.Theme.LayoutGroups()
	rows := 1 // the automatic choice
	for g, group := range groups {
		column := rows >= enough
		if column {
			rows = 0
		}
		if len(groups) > 1 || group.Name != "" {
			name := group.Name
			if name == "" {
				name = a.doc.Theme.Name // layouts of a theme of the user
			}
			flags := uintptr(mfString | mfGrayed)
			if column {
				flags |= 0x40 // MF_MENUBREAK
				column = false
			} else if g > 0 {
				items(m, nil)
			}
			appendMenu(m, flags, 0, menuText(name))
		}
		for _, n := range group.Layouts {
			if rows >= most {
				column, rows = true, 0
			}
			id := ids[n]
			items(m, id, menuText(theme.LayoutTitle(n)))
			m.CheckMenuItemByCmd(n == explicit, uint16(id))
			a.layoutPicture(m, id, n, column)
			column = false
			rows++
		}
	}
	return m
}

// layoutPicture puts the picture of a layout in a menu item, which starts
// a new column of the menu when column is set.
func (a *App) layoutPicture(m win.HMENU, id int, name string, column bool) {
	mi := menuItemInfo{mask: 0x80} // MIIM_BITMAP
	mi.size = uint32(unsafe.Sizeof(mi))
	if page := a.r.LayoutPicture(a.doc.Theme, name); page.W > 0 && page.H > 0 {
		w := int(px(64))
		mi.bitmap = pageBitmap(page, w, max(1, min(2*w, int(float64(w)*page.H/page.W+0.5))), colors.barLine)
	}
	if mi.bitmap != 0 {
		a.layoutBmps = append(a.layoutBmps, mi.bitmap)
	}
	if column {
		mi.mask |= 0x100 // MIIM_FTYPE
		mi.kind = 0x40   // MFT_MENUBREAK
	}
	procSetMenuItemInfoW.Call(uintptr(m), uintptr(id), 0, uintptr(unsafe.Pointer(&mi)))
}

// pickLayout shows the layout menu for the property grid.
func (a *App) pickLayout(at win.POINT) {
	a.reparse()
	m := a.layoutMenu()
	defer m.DestroyMenu()
	a.choose(a.popup(m, at))
}

// withoutLayout is slides with slide i's layout name left out.
func withoutLayout(slides []*deck.Slide, i int) []*deck.Slide {
	out := append([]*deck.Slide(nil), slides...)
	c := *out[i]
	c.Layout = ""
	out[i] = &c
	return out
}

// choose runs the choice of a dropdown menu.
func (a *App) choose(r uint16) {
	switch {
	case r == 0:
	case r >= menuTheme && int(r-menuTheme) < len(a.themes):
		a.setTheme(a.themes[r-menuTheme])
	case r == menuLayout:
		a.setLayouts("")
	case r > menuLayout && r < menuLayout+0x100:
		layouts := a.doc.Theme.Layouts()
		if i := int(r - menuLayout - 1); i < len(layouts) {
			a.setLayouts(layouts[i])
		}
	default:
		a.command(r)
	}
}

// dropdown opens the menu of a toolbar button.
func (a *App) dropdown(id uint16, at win.POINT) {
	a.reparse()
	var m win.HMENU
	switch id {
	case cmdThemeMenu:
		m = a.themeMenu()
	case cmdLayoutMenu:
		m = a.layoutMenu()
	default:
		return
	}
	defer m.DestroyMenu()
	a.choose(a.popup(m, at))
	a.sm.focus()
}

func (a *App) menuBar(index int, at win.POINT) {
	defer a.sm.focus()
	a.reparse()
	m, _ := win.CreatePopupMenu()
	defer m.DestroyMenu() // destroys the submenus too
	switch index {
	case 0: // File
		items(m, cmdNew, "&New\tCtrl+N", cmdNewWindow, "New &window\tCtrl+Shift+N", cmdOpen, "&Open...\tCtrl+O",
			cmdSave, "&Save\tCtrl+S", cmdSaveAs, "Save &as...\tCtrl+Shift+S", nil,
			cmdExportPDF, "&Export to PDF...", cmdExportPictures, "Export as &pictures...", cmdExportHTML, "Export to &HTML...")
		if len(a.cfg.Recent) > 0 {
			recent, _ := win.CreatePopupMenu()
			for i, p := range a.cfg.Recent {
				appendMenu(recent, mfString, uintptr(cmdRecent+uint16(i)), fmt.Sprintf("&%d %s", i+1, menuText(p)))
			}
			items(m, nil, recent, "&Recent decks")
		}
		items(m, nil, cmdExit, "E&xit")
	case 1: // Edit
		items(m, cmdUndo, "&Undo\tCtrl+Z", cmdRedo, "&Redo\tCtrl+Y", nil, cmdCut, "Cu&t\tCtrl+X", cmdCopy, "&Copy\tCtrl+C",
			cmdPaste, "&Paste\tCtrl+V", nil, cmdSelectAll, "Select &all\tCtrl+A", nil,
			cmdInsertPicture, "&Insert picture...")
	case 2: // Slide
		a.slideItems(m)
		items(m, nil, cmdPrevSlide, "&Previous slide\tCtrl+PgUp",
			cmdNextSlide, "Ne&xt slide\tCtrl+PgDn", cmdFirstSlide, "&First slide", cmdLastSlide, "&Last slide", nil,
			a.layoutMenu(), "L&ayout")
	case 3: // Theme
		m.DestroyMenu()
		m = a.themeMenu()
	case 4: // View
		items(m, cmdPresent, "&Present\tF5", cmdPresentHere, "Present from this &slide\tShift+F5",
			cmdPresentScreen, "Present on this scr&een", nil,
			cmdStatusBar, "S&tatus bar", nil,
			cmdZoomIn, "&Bigger text\tCtrl+=", cmdZoomOut, "S&maller text\tCtrl+-")
		m.CheckMenuItemByCmd(a.cfg.PresentHere, cmdPresentScreen)
		m.CheckMenuItemByCmd(a.cfg.StatusBar, cmdStatusBar)
	case 5: // Help
		items(m, cmdHelp, "&Help\tF1", cmdUpdate, "Check for up&dates...", nil, cmdAbout, "&About "+appName)
	}
	a.choose(a.popup(m, at))
}

func (a *App) contextMenu(pt win.POINT) {
	if pt.X == -1 && pt.Y == -1 { // from the keyboard: at the caret
		s, _ := a.ed.Selection()
		var p win.POINT
		a.ed.send(emPosFromChar, uintptr(unsafe.Pointer(&p)), uintptr(s))
		a.ed.Hwnd().ClientToScreenPt(&p)
		pt = p
	}
	m, _ := win.CreatePopupMenu()
	defer m.DestroyMenu()
	items(m, cmdUndo, "&Undo", nil, cmdCut, "Cu&t", cmdCopy, "&Copy", cmdPaste, "&Paste", nil,
		cmdSelectAll, "Select &all", nil, cmdNewSlide, "&New slide", a.layoutMenu(), "L&ayout")
	enableItems(m, a.ed.CanUndo(), cmdUndo)
	enableItems(m, a.ed.HasSelection(), cmdCut, cmdCopy)
	enableItems(m, a.ed.CanPaste(), cmdPaste)
	a.choose(a.popup(m, pt))
}

// slideItems adds the commands on the current slide to a menu.
func (a *App) slideItems(m win.HMENU) {
	n := len(a.doc.Deck.Slides)
	sel := a.sm.drawer.selected()
	slide := "slide"
	if len(sel) > 1 {
		slide = "slides"
	}
	items(m, cmdNewSlide, "&New slide\tCtrl+Enter", cmdDuplicateSlide, "&Duplicate "+slide+"\tCtrl+Shift+D",
		cmdDeleteSlide, "Dele&te "+slide+"\tDel", nil,
		cmdMoveSlideUp, "Move &up\tCtrl+Up", cmdMoveSlideDown, "Move do&wn\tCtrl+Down")
	enableItems(m, n > len(sel), cmdDeleteSlide)
	// There is room when the selection is not all at that end already.
	enableItems(m, len(sel) > 0 && sel[len(sel)-1] >= len(sel), cmdMoveSlideUp)
	enableItems(m, len(sel) > 0 && sel[0] < n-len(sel), cmdMoveSlideDown)
	enableItems(m, n > 0, cmdDuplicateSlide)
}

func enableItems(m win.HMENU, enable bool, ids ...uint16) {
	flags := uintptr(0)
	if !enable {
		flags = mfGrayed
	}
	for _, id := range ids {
		procEnableMenuItem.Call(uintptr(m), uintptr(id), flags)
	}
}

// ---- the editor's keys ----

var (
	editorApp      *App
	editorSubclass = syscall.NewCallback(editorProc)
)

func (a *App) subclassEditor() {
	editorApp = a
	procSetWindowSubclass.Call(uintptr(a.ed.Hwnd()), editorSubclass, 0x5357, 0)
}

func editorProc(hwnd, msg, wParam, lParam, id, ref uintptr) uintptr {
	a := editorApp
	switch co.WM(msg) {
	case co.WM_GETDLGCODE:
		// All keys stay in the editor.
		return 0x0004 | 0x0080 | 0x0001 | 0x0002 | 0x0008 // DLGC_WANTALLKEYS | DLGC_WANTCHARS | DLGC_WANTARROWS | DLGC_WANTTAB | DLGC_HASSETSEL
	case wmMouseWheel:
		if keyDown(co.VK_CONTROL) {
			if a != nil {
				if int16(wParam>>16) > 0 {
					a.zoom(1)
				} else {
					a.zoom(-1)
				}
			}
			return 0 // instead of RichEdit's own zoom
		}
	}
	r, _, _ := procDefSubclassProc.Call(hwnd, msg, wParam, lParam)
	return r
}

func (a *App) newWindow() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(exe)
	if rc, err := a.wnd.Hwnd().GetWindowRect(); err == nil && !a.wnd.Hwnd().IsZoomed() {
		step := int32(ui.DpiX(26))
		cmd.Env = append(os.Environ(), fmt.Sprintf("DECK4WIN_POS=%d,%d", rc.Left+step, rc.Top+step))
	}
	a.saveSettings()
	if err := cmd.Start(); err != nil {
		a.wnd.Hwnd().MessageBox("Cannot open a new window.\n\n"+err.Error(), appName, co.MB_ICONERROR)
	}
}
