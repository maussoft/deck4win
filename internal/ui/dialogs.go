//go:build windows

package ui

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/maussoft/deck4win/internal/update"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

func send(h win.HWND, msg co.WM, w, l uintptr) uintptr {
	r, _ := h.SendMessage(msg, win.WPARAM(w), win.LPARAM(l))
	return r
}

// ---- Find and Replace (the common dialogs) ----

type findReplace struct {
	size        uint32
	owner       uintptr
	instance    uintptr
	flags       uint32
	findWhat    *uint16
	replaceWith *uint16
	findLen     uint16
	replaceLen  uint16
	custData    uintptr
	hook        uintptr
	template    *uint16
}

type findState struct {
	dlg     win.HWND
	fr      findReplace
	what    [256]uint16
	with    [256]uint16
	replace bool
}

const (
	frFindNext   = 0x0008
	frReplace    = 0x0010
	frReplaceAll = 0x0020
	frTerm       = 0x0040
	frNoUpDown   = 0x0400
)

var findMsgID co.WM

func findMsg() co.WM {
	if findMsgID == 0 {
		r, _, _ := procRegisterWindowMessage.Call(uintptr(unsafe.Pointer(utf16Ptr("commdlg_FindReplace"))))
		findMsgID = co.WM(r)
	}
	return findMsgID
}

func (a *App) showFind(replace bool) {
	f := &a.find
	if f.dlg != 0 {
		if f.replace == replace {
			f.dlg.SetFocus()
			return
		}
		a.closeFind()
	}
	// Start with the selected word.
	if s, e := a.ed.Selection(); e > s && e-s < 200 {
		sel := a.ed.TextRange(s, e)
		if !strings.ContainsAny(sel, "\r\n") {
			u, _ := syscall.UTF16FromString(sel)
			copy(f.what[:len(f.what)-1], u)
		}
	}
	f.replace = replace
	f.fr = findReplace{owner: uintptr(a.wnd.Hwnd()), flags: frDown, findWhat: &f.what[0], replaceWith: &f.with[0],
		findLen: uint16(len(f.what)), replaceLen: uint16(len(f.with))}
	if a.cfg.MatchCase {
		f.fr.flags |= frMatchCase
	}
	if a.cfg.WholeWord {
		f.fr.flags |= frWholeWord
	}
	f.fr.size = uint32(unsafe.Sizeof(f.fr))
	proc := procFindTextW
	if replace {
		proc = procReplaceTextW
	}
	h, _, _ := proc.Call(uintptr(unsafe.Pointer(&f.fr)))
	f.dlg = win.HWND(h)
	if f.dlg != 0 {
		themeDialog(f.dlg)
	}
}

func (a *App) closeFind() {
	if a.find.dlg != 0 {
		a.find.dlg.DestroyWindow()
		a.find.dlg = 0
	}
}

func (a *App) findMessage(lParam win.LPARAM) {
	fr := *(**findReplace)(unsafe.Pointer(&lParam))
	f := &a.find
	if fr.flags&frTerm != 0 {
		f.dlg = 0
		return
	}
	a.cfg.MatchCase = fr.flags&frMatchCase != 0
	a.cfg.WholeWord = fr.flags&frWholeWord != 0
	what := syscall.UTF16ToString(f.what[:])
	with := syscall.UTF16ToString(f.with[:])
	if what == "" {
		return
	}
	flags := fr.flags & (frDown | frMatchCase | frWholeWord)
	switch {
	case fr.flags&frReplaceAll != 0:
		a.replaceAll(what, with, flags|frDown)
	case fr.flags&frReplace != 0:
		s, e := a.ed.Selection()
		if e > s && a.matches(a.ed.TextRange(s, e), what, flags) {
			a.ed.ReplaceSelection(with)
		}
		a.findText(what, flags|frDown, true)
	case fr.flags&frFindNext != 0:
		a.findText(what, flags, true)
	}
}

func (a *App) matches(text, what string, flags uint32) bool {
	if flags&frMatchCase != 0 {
		return text == what
	}
	return strings.EqualFold(text, what)
}

// findText selects the next match; it wraps around once.
func (a *App) findText(what string, flags uint32, report bool) bool {
	s, e := a.ed.Selection()
	var ms, me int
	if flags&frDown != 0 {
		ms, me = a.ed.Find(what, e, -1, flags)
		if ms < 0 {
			ms, me = a.ed.Find(what, 0, -1, flags)
		}
	} else {
		ms, me = a.ed.Find(what, s, 0, flags)
		if ms < 0 {
			ms, me = a.ed.Find(what, a.ed.TextLength(), 0, flags)
		}
	}
	if ms < 0 {
		if report {
			owner := a.wnd.Hwnd()
			if a.find.dlg != 0 {
				owner = a.find.dlg
			}
			owner.MessageBox(fmt.Sprintf("Cannot find \"%s\".", what), appName, co.MB_ICONINFORMATION)
		}
		return false
	}
	a.ed.SetSelection(ms, me)
	a.ed.ScrollCaret()
	return true
}

func (a *App) findNext() {
	what := syscall.UTF16ToString(a.find.what[:])
	if what == "" {
		a.showFind(false)
		return
	}
	flags := uint32(frDown)
	if a.cfg.MatchCase {
		flags |= frMatchCase
	}
	if a.cfg.WholeWord {
		flags |= frWholeWord
	}
	a.findText(what, flags, true)
}

func (a *App) replaceAll(what, with string, flags uint32) {
	count := 0
	pos := 0
	a.ed.send(uint32(co.WM_SETREDRAW), 0, 0)
	for {
		ms, me := a.ed.Find(what, pos, -1, flags)
		if ms < 0 {
			break
		}
		a.ed.SetSelection(ms, me)
		a.ed.ReplaceSelection(with)
		u, _ := syscall.UTF16FromString(with)
		pos = ms + len(u) - 1
		count++
		if count > 1000000 {
			break
		}
	}
	a.ed.send(uint32(co.WM_SETREDRAW), 1, 0)
	invalidate(a.ed.Hwnd())
	owner := a.wnd.Hwnd()
	if a.find.dlg != 0 {
		owner = a.find.dlg
	}
	owner.MessageBox(fmt.Sprintf("%d replacements made.", count), appName, co.MB_ICONINFORMATION)
}

// ---- Font ----
// ---- About and updates ----

func showAbout(a *App) {
	wnd := newModal(a.wnd, ui.OptsModal().Title("About "+appName).Size(ui.Dpi(460, 190)))
	x, w := 124, 320
	text := func(t string, y, h int) *ui.Static {
		return ui.NewStatic(wnd, ui.OptsStatic().Text(t).Position(ui.Dpi(x, y)).Size(ui.Dpi(w, h)).
			CtrlStyle(co.SS_LEFT|co.SS_NOPREFIX))
	}
	ver := "Version " + a.version
	if !update.IsRelease(a.version) {
		ver = "Development build (" + a.version + ")"
	}
	title := text(appName, 20, 34)
	text(ver, 58, 20)
	text("Slide decks in Markdown, laid out by themes.", 86, 20)
	text(fmt.Sprintf("© %d %s (author: Maurits van der Schee)", max(time.Now().Year(), 2026), author), 114, 20)
	text("Released under the MIT License.", 136, 20)

	wnd.On().WmCommandAccelMenu(uint16(co.ID_OK), func() { closeModal(wnd) })
	wnd.On().WmCommandAccelMenu(uint16(co.ID_CANCEL), func() { closeModal(wnd) })

	normal := uiFont(0, 0)
	titleFont := uiFont(100, 600)
	iconSize := ui.DpiX(72)
	hInst, _ := a.wnd.Hwnd().HInstance()
	icon := loadIconScaledDown(uintptr(hInst), iconId, iconSize)

	wnd.On().WmCreate(func(_ ui.WmCreate) int {
		for _, c := range wnd.Hwnd().EnumChildWindows() {
			c.SendMessage(co.WM_SETFONT, win.WPARAM(normal), 1)
		}
		title.Hwnd().SendMessage(co.WM_SETFONT, win.WPARAM(titleFont), 1)
		return 0
	})
	var linkRect win.RECT
	wnd.On().WmPaint(func() {
		var ps win.PAINTSTRUCT
		hdcW, err := wnd.Hwnd().BeginPaint(&ps)
		if err != nil {
			return
		}
		defer wnd.Hwnd().EndPaint(&ps)
		hdc := uintptr(hdcW)
		if icon != 0 {
			procDrawIconEx.Call(hdc, uintptr(ui.DpiX(26)), uintptr(ui.DpiY(24)), icon, uintptr(iconSize), uintptr(iconSize), 0, 0, 3)
		}
		old, _, _ := procSelectObject.Call(hdc, normal)
		left, top := int32(ui.DpiX(x)), int32(ui.DpiY(158))
		linkRect = win.RECT{Left: left, Top: top, Right: left + textWidth(hdc, repoURL), Bottom: top + int32(ui.DpiY(20))}
		drawText(hdc, repoURL, linkRect, dtSingleLine, colors.accent)
		procSelectObject.Call(hdc, old)
	})
	wnd.On().WmSetCursor(func(p ui.WmSetCursor) bool {
		if p.Hwnd() != wnd.Hwnd() || p.Raw.LParam.LoWord() != 1 {
			return wnd.Hwnd().DefWindowProc(co.WM_SETCURSOR, p.Raw.WParam, p.Raw.LParam) != 0
		}
		pt, err := win.GetCursorPos()
		if err == nil {
			wnd.Hwnd().ScreenToClientPt(&pt)
		}
		if err == nil && inRect(linkRect, pt) {
			procSetCursor.Call(loadCursor(32649))
		} else {
			procSetCursor.Call(loadCursor(idcArrow))
		}
		return true
	})
	wnd.On().WmLButtonUp(func(p ui.WmMouse) {
		if inRect(linkRect, p.Pos()) {
			shellOpen(wnd.Hwnd(), repoURL)
		}
	})
	wnd.ShowModal()
	if icon != 0 {
		procDestroyIcon.Call(icon)
	}
}

// installed reports whether this is the copy the MSI installed, in
// %LOCALAPPDATA%\Programs\deck4win, and not the portable exe. A portable copy
// cannot update itself: the MSI would install a second copy next to it.
func installed() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", appName)
	return strings.EqualFold(filepath.Clean(filepath.Dir(exe)), filepath.Clean(dir))
}

func (a *App) checkForUpdates() {
	h := a.wnd.Hwnd()
	if !update.IsRelease(a.version) {
		h.MessageBox("This is a development build ("+a.version+"). Updates are only for installed releases.", appName, co.MB_ICONINFORMATION)
		return
	}
	restore := waitCursor()
	r, ok, err := update.Latest(context.Background(), a.version)
	slog.Info("update check", "latest", r.Version, "err", err)
	restore()
	switch {
	case err != nil:
		h.MessageBox("Could not check for updates.\n\n"+err.Error(), appName, co.MB_ICONEXCLAMATION)
		return
	case !ok || !update.Newer(r.Version, a.version):
		h.MessageBox(appName+" is up to date. You have the latest version ("+a.version+").", appName, co.MB_ICONINFORMATION)
		return
	case !installed():
		ret, _ := h.MessageBox(fmt.Sprintf("%s %s is available (you have %s).\n\nThis copy is not installed, so it cannot update itself. Open the download page?",
			appName, r.Version, a.version), appName, co.MB_YESNO|co.MB_ICONINFORMATION)
		if ret == co.ID_YES {
			shellOpen(h, repoURL+"/releases/latest")
		}
		return
	}
	ret, _ := h.MessageBox(fmt.Sprintf("%s %s is available (you have %s).\n\nDownload and install it now? %s closes during the installation.",
		appName, r.Version, a.version, appName), appName, co.MB_YESNO|co.MB_ICONINFORMATION)
	if ret != co.ID_YES || !a.confirmSave() {
		return
	}
	restore = waitCursor()
	path, err := update.Download(context.Background(), r, os.TempDir(), nil)
	slog.Info("update download", "file", r.MsiName, "err", err)
	restore()
	if err == nil {
		log := filepath.Join(os.TempDir(), appName+"-update.log")
		err = exec.Command("msiexec", "/i", path, "/l*v", log).Start()
	}
	if err != nil {
		h.MessageBox("Could not install the update.\n\n"+err.Error(), appName, co.MB_ICONEXCLAMATION)
		return
	}
	a.saved = a.ed.Text()
	h.PostMessage(co.WM_CLOSE, 0, 0)
}
