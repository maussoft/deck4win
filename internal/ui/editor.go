//go:build windows

package ui

// The editor: a RichEdit control (RICHEDIT50W from Msftedit.dll) in plain
// text mode, with many levels of undo, in a monospaced font. In dark mode
// it is dark: unlike a page, Markdown is not paper.

import (
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
)

const (
	emGetSel          = 0x00B0
	emScrollCaret     = 0x00B7
	emGetModify       = 0x00B8
	emSetModify       = 0x00B9
	emLineFromChar    = 0x00C9
	emLineIndex       = 0x00BB
	emReplaceSel      = 0x00C2
	emCanUndo         = 0x00C6
	emUndo            = 0x00C7
	emSetMargins      = 0x00D3
	emEmptyUndoBuffer = 0x00CD
	emPosFromChar     = 0x00D6
	emCanPaste        = wmUser + 50
	emExGetSel        = wmUser + 52
	emExLimitText     = wmUser + 53
	emExLineFromChar  = wmUser + 54
	emExSetSel        = wmUser + 55
	emSetBkgndColor   = wmUser + 67
	emSetCharFormat   = wmUser + 68
	emSetEventMask    = wmUser + 69
	emSetTargetDevice = wmUser + 72
	emPasteSpecial    = wmUser + 64
	emFindTextExW     = wmUser + 124
	emSetUndoLimit    = wmUser + 82
	emRedo            = wmUser + 84
	emCanRedo         = wmUser + 85
	emSetTextMode     = wmUser + 89
	emGetTextEx       = wmUser + 94
	emGetTextLengthEx = wmUser + 95
	emSetTextEx       = wmUser + 97

	enChange    = 0x0300
	enSelChange = 0x0702

	enmChange    = 0x00000001
	enmSelChange = 0x00080000

	cfmFace    = 0x20000000
	cfmSize    = 0x80000000
	cfmColor   = 0x40000000
	cfmCharset = 0x08000000

	tmPlainText      = 1
	tmMultiLevelUndo = 8
	tmMultiCodepage  = 32

	frDown      = 1
	frWholeWord = 2
	frMatchCase = 4
)

// charFormat is CHARFORMAT2W.
type charFormat struct {
	Size        uint32
	Mask        uint32
	Effects     uint32
	Height      int32 // twips
	Offset      int32
	TextColor   uint32
	CharSet     byte
	Pitch       byte
	FaceName    [32]uint16
	Weight      uint16
	Spacing     int16
	BackColor   uint32
	Lcid        uint32
	Reserved    uint32
	Style       int16
	Kerning     uint16
	Underline   byte
	Animation   byte
	RevAuthor   byte
	UnderlineCl byte
}

type charRange struct{ Min, Max int32 }

// Editor wraps the control.
type Editor struct {
	hwnd win.HWND
}

var loadMsftedit sync.Once

const editorID = 1001

func newEditor(parent win.HWND) *Editor {
	loadMsftedit.Do(func() {
		procLoadLibraryW.Call(uintptr(unsafe.Pointer(utf16Ptr("Msftedit.dll"))))
	})
	hInst, _ := parent.HInstance()
	style := uintptr(co.WS_CHILD|co.WS_VISIBLE|co.WS_VSCROLL|co.WS_HSCROLL|co.WS_CLIPSIBLINGS) |
		0x0004 | 0x0040 | 0x0100 | 0x1000 // ES_MULTILINE | ES_AUTOVSCROLL | ES_NOHIDESEL | ES_WANTRETURN
	h, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(utf16Ptr("RICHEDIT50W"))), 0, style,
		0, 0, 100, 100, uintptr(parent), editorID, uintptr(hInst), 0)
	e := &Editor{hwnd: win.HWND(h)}
	e.send(emSetTextMode, tmPlainText|tmMultiLevelUndo|tmMultiCodepage, 0)
	e.send(emExLimitText, 0, 0x7FFFFFFE)
	e.send(emSetUndoLimit, 1000, 0)
	e.send(emSetEventMask, 0, enmChange|enmSelChange)
	return e
}

func (e *Editor) Hwnd() win.HWND { return e.hwnd }

func (e *Editor) send(msg uint32, w, l uintptr) uintptr {
	r, _, _ := procSendMessageW.Call(uintptr(e.hwnd), uintptr(msg), w, l)
	return r
}

// SetLook sets the font and the colours.
func (e *Editor) SetLook(face string, points int, text, back uint32) {
	// Not bold and not italic (CFM_BOLD | CFM_ITALIC without the effects).
	cf := charFormat{Mask: cfmFace | cfmSize | cfmColor | cfmCharset | 0x0001 | 0x0002, Height: int32(points * 20), TextColor: text, CharSet: 1}
	cf.Size = uint32(unsafe.Sizeof(cf))
	u, _ := syscall.UTF16FromString(face)
	copy(cf.FaceName[:31], u)
	e.send(emSetCharFormat, 0x0004, uintptr(unsafe.Pointer(&cf))) // SCF_ALL
	e.send(emSetCharFormat, 0, uintptr(unsafe.Pointer(&cf)))      // SCF_DEFAULT
	e.send(emSetBkgndColor, 0, uintptr(back))
}

// Text returns the text, with \n line ends.
func (e *Editor) Text() string {
	n := e.TextLength()
	buf := make([]uint16, n+1)
	gt := struct {
		cb       uint32
		flags    uint32
		codepage uint32
		defChar  uintptr
		usedDef  uintptr
	}{cb: uint32(len(buf) * 2), codepage: 1200}
	e.send(emGetTextEx, uintptr(unsafe.Pointer(&gt)), uintptr(unsafe.Pointer(&buf[0])))
	s := syscall.UTF16ToString(buf)
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

// SetText replaces the text; it empties the undo list.
func (e *Editor) SetText(s string) {
	st := struct {
		flags    uint32
		codepage uint32
	}{flags: 0, codepage: 1200} // ST_DEFAULT
	e.send(emSetTextEx, uintptr(unsafe.Pointer(&st)), uintptr(unsafe.Pointer(utf16Ptr(strings.ReplaceAll(s, "\r\n", "\n")))))
	e.send(emEmptyUndoBuffer, 0, 0)
}

// TextLength is the number of characters (UTF-16 units).
func (e *Editor) TextLength() int {
	gtl := struct{ flags, codepage uint32 }{flags: 0x0008, codepage: 1200} // GTL_NUMCHARS, Unicode
	return int(e.send(emGetTextLengthEx, uintptr(unsafe.Pointer(&gtl)), 0))
}

func (e *Editor) Selection() (int, int) {
	var cr charRange
	e.send(emExGetSel, 0, uintptr(unsafe.Pointer(&cr)))
	return int(cr.Min), int(cr.Max)
}

func (e *Editor) SetSelection(a, b int) {
	cr := charRange{int32(a), int32(b)}
	e.send(emExSetSel, 0, uintptr(unsafe.Pointer(&cr)))
}

func (e *Editor) HasSelection() bool {
	a, b := e.Selection()
	return a != b
}

// ReplaceSelection replaces the selection with text, as one undo step.
func (e *Editor) ReplaceSelection(text string) {
	e.send(emReplaceSel, 1, uintptr(unsafe.Pointer(utf16Ptr(text))))
}

// Line is the paragraph (line of the file) a character is on, counted
// from 0: plain text RichEdit ends paragraphs with one \r.
func lineOf(text []uint16, pos int) int {
	n := 0
	for i := 0; i < pos && i < len(text); i++ {
		if text[i] == '\r' {
			n++
		}
	}
	return n
}

// CaretLine returns the line of the file the caret is on.
func (e *Editor) CaretLine() int {
	_, b := e.Selection()
	return lineOf(e.raw(), b)
}

// raw returns the text as the control has it, with \r line ends.
func (e *Editor) raw() []uint16 {
	n := e.TextLength()
	buf := make([]uint16, n+1)
	gt := struct {
		cb       uint32
		flags    uint32
		codepage uint32
		defChar  uintptr
		usedDef  uintptr
	}{cb: uint32(len(buf) * 2), codepage: 1200}
	e.send(emGetTextEx, uintptr(unsafe.Pointer(&gt)), uintptr(unsafe.Pointer(&buf[0])))
	for i, c := range buf {
		if c == 0 {
			return buf[:i]
		}
	}
	return buf
}

// LineStart returns the position of the start of a line of the file.
func (e *Editor) LineStart(line int) int {
	text := e.raw()
	if line <= 0 {
		return 0
	}
	n := 0
	for i, c := range text {
		if c == '\r' {
			n++
			if n == line {
				return i + 1
			}
		}
	}
	return len(text)
}

// GoToLine puts the caret at the start of a line, scrolled to the top of
// the editor.
func (e *Editor) GoToLine(line int) {
	pos := e.LineStart(line)
	// Scroll to the end first, so the line ends up at the top.
	n := e.TextLength()
	e.SetSelection(n, n)
	e.send(emScrollCaret, 0, 0)
	e.SetSelection(pos, pos)
	e.send(emScrollCaret, 0, 0)
}

func (e *Editor) Modified() bool     { return e.send(emGetModify, 0, 0) != 0 }
func (e *Editor) SetModified(m bool) { e.send(emSetModify, boolArg(m), 0) }
func (e *Editor) CanUndo() bool      { return e.send(emCanUndo, 0, 0) != 0 }
func (e *Editor) CanRedo() bool      { return e.send(emCanRedo, 0, 0) != 0 }
func (e *Editor) Undo()              { e.send(emUndo, 0, 0) }
func (e *Editor) Redo()              { e.send(emRedo, 0, 0) }
func (e *Editor) Cut()               { e.send(uint32(co.WM_CUT), 0, 0) }
func (e *Editor) Copy()              { e.send(uint32(co.WM_COPY), 0, 0) }
func (e *Editor) Paste()             { e.send(emPasteSpecial, cfUnicodeText, 0) }
func (e *Editor) CanPaste() bool     { return e.send(emCanPaste, cfUnicodeText, 0) != 0 }
func (e *Editor) SelectAll()         { e.SetSelection(0, -1) }

// SetMargins sets the left and right padding in pixels.
func (e *Editor) SetMargins(left, right int) {
	e.send(emSetMargins, 0x0001|0x0002, uintptr(uint32(left)|uint32(right)<<16)) // EC_LEFTMARGIN | EC_RIGHTMARGIN
}

// SetWrap wraps lines at the window, or nowhere.
func (e *Editor) SetWrap(wrap bool) {
	if wrap {
		e.send(emSetTargetDevice, 0, 0)
	} else {
		e.send(emSetTargetDevice, 0, 1)
	}
}

// Find searches text from a position; it returns the match or -1.
func (e *Editor) Find(what string, from, to int, flags uint32) (int, int) {
	ft := struct {
		cr    charRange
		text  *uint16
		found charRange
	}{cr: charRange{int32(from), int32(to)}, text: utf16Ptr(what)}
	r := int32(e.send(emFindTextExW, uintptr(flags), uintptr(unsafe.Pointer(&ft))))
	if r < 0 {
		return -1, -1
	}
	return int(ft.found.Min), int(ft.found.Max)
}

func boolArg(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

// TextRange returns the text between two positions.
func (e *Editor) TextRange(a, b int) string {
	if b <= a {
		return ""
	}
	buf := make([]uint16, b-a+1)
	tr := struct {
		cr   charRange
		text *uint16
	}{charRange{int32(a), int32(b)}, &buf[0]}
	e.send(wmUser+75, 0, uintptr(unsafe.Pointer(&tr))) // EM_GETTEXTRANGE
	return syscall.UTF16ToString(buf)
}

// ScrollCaret scrolls the caret into view.
func (e *Editor) ScrollCaret() { e.send(emScrollCaret, 0, 0) }
