//go:build windows

package ui

// A RichEdit control in rich text mode, for a column of a slide in the
// slide editor. Its content goes in and out as RTF; package doc turns that
// into Markdown and back. The formatting commands make only what Markdown
// knows: bold, italic, strikethrough, code, headings and lists.

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"syscall"
	"unsafe"

	"github.com/maussoft/deck4win/internal/doc"
	"github.com/rodrigocfd/windigo/win"
)

const (
	emGetCharFormat = wmUser + 58
	emGetParaFormat = wmUser + 61
	emSetParaFormat = wmUser + 71
	emStreamIn      = wmUser + 73
	emStreamOut     = wmUser + 74

	cfmBold      = 0x00000001
	cfmItalic    = 0x00000002
	cfmStrikeout = 0x00000008
	cfmBackColor = 0x04000000
	cfeBold      = 0x0001
	cfeItalic    = 0x0002
	cfeStrikeout = 0x0008
	cfeAutoColor = 0x40000000
	cfeAutoBack  = 0x04000000
	scfSelection = 0x0001

	pfmStartIndent = 0x00000001
	pfmOffset      = 0x00000004
	pfmNumbering   = 0x00000020
	pfmSpaceBefore = 0x00000040
	pfmSpaceAfter  = 0x00000080
	pfmNumStyle    = 0x00002000
	pfmNumTab      = 0x00004000
	pfmNumStart    = 0x00008000
	pfnBullet      = 1
	pfnArabic      = 2
	pfnsPeriod     = 0x0200

	sfRTF        = 0x0002
	sffSelection = 0x8000
	tmRichText   = 2
)

// paraFormat is PARAFORMAT2.
type paraFormat struct {
	Size           uint32
	Mask           uint32
	Numbering      uint16
	Effects        uint16
	StartIndent    int32
	RightIndent    int32
	Offset         int32
	Alignment      uint16
	TabCount       int16
	Tabs           [32]int32
	SpaceBefore    int32
	SpaceAfter     int32
	LineSpacing    int32
	Style          int16
	LineRule       byte
	OutlineLevel   byte
	ShadingWeight  uint16
	ShadingStyle   uint16
	NumberingStart uint16
	NumberingStyle uint16
	NumberingTab   uint16
	BorderSpace    uint16
	BorderWidth    uint16
	Borders        uint16
}

func newParaFormat() paraFormat {
	var pf paraFormat
	pf.Size = uint32(unsafe.Sizeof(pf))
	return pf
}

func newCharFormat() charFormat {
	var cf charFormat
	cf.Size = uint32(unsafe.Sizeof(cf))
	return cf
}

func (cf *charFormat) face() string { return syscall.UTF16ToString(cf.FaceName[:]) }

func (cf *charFormat) setFace(name string) {
	cf.FaceName = [32]uint16{}
	u, _ := syscall.UTF16FromString(name)
	copy(cf.FaceName[:31], u)
	cf.Mask |= cfmFace
}

type richBox struct {
	hwnd win.HWND
}

// newRichBox creates a rich text box, hidden, with a control id.
func newRichBox(parent win.HWND, id int) *richBox {
	loadMsftedit.Do(func() {
		procLoadLibraryW.Call(uintptr(unsafe.Pointer(utf16Ptr("Msftedit.dll"))))
	})
	hInst, _ := parent.HInstance()
	style := uintptr(0x40000000|0x00200000|0x04000000|0x00010000) | // WS_CHILD | WS_VSCROLL | WS_CLIPSIBLINGS | WS_TABSTOP
		0x0004 | 0x0040 | 0x0100 | 0x1000 | 0x0008 // ES_MULTILINE | ES_AUTOVSCROLL | ES_NOHIDESEL | ES_WANTRETURN | ES_NOOLEDRAGDROP
	h, _, _ := procCreateWindowExW.Call(0x200, uintptr(unsafe.Pointer(utf16Ptr("RICHEDIT50W"))), 0, style, // WS_EX_CLIENTEDGE
		0, 0, 100, 100, uintptr(parent), uintptr(id), uintptr(hInst), 0)
	b := &richBox{hwnd: win.HWND(h)}
	b.send(emSetTextMode, tmRichText|tmMultiLevelUndo|tmMultiCodepage, 0)
	b.send(emExLimitText, 0, 0x7FFFFFFE)
	b.send(emSetUndoLimit, 100, 0)
	b.send(emSetEventMask, 0, enmChange|enmSelChange)
	return b
}

func (b *richBox) send(msg uint32, w, l uintptr) uintptr {
	r, _, _ := procSendMessageW.Call(uintptr(b.hwnd), uintptr(msg), w, l)
	return r
}

// ---- streaming ----

type streamBuf struct {
	data []byte
	pos  int
	out  bytes.Buffer
}

var (
	streams     = map[uintptr]*streamBuf{}
	streamSeq   uintptr
	streamInCb  = syscall.NewCallback(streamIn)
	streamOutCb = syscall.NewCallback(streamOut)
)

// streamIn and streamOut are EDITSTREAMCALLBACK: DWORD (DWORD_PTR cookie,
// LPBYTE buf, LONG cb, LONG *pcb).
func streamIn(cookie, buf, cb, pcb uintptr) uintptr {
	n32 := int32(uint32(cb))
	out := *(**int32)(unsafe.Pointer(&pcb))
	s := streams[cookie]
	if s == nil || n32 < 0 {
		*out = 0
		return 1
	}
	n := copy(unsafe.Slice(*(**byte)(unsafe.Pointer(&buf)), int(n32)), s.data[s.pos:])
	s.pos += n
	*out = int32(n)
	return 0
}

func streamOut(cookie, buf, cb, pcb uintptr) uintptr {
	n32 := int32(uint32(cb))
	out := *(**int32)(unsafe.Pointer(&pcb))
	s := streams[cookie]
	if s == nil || n32 < 0 {
		return 1
	}
	s.out.Write(unsafe.Slice(*(**byte)(unsafe.Pointer(&buf)), int(n32)))
	*out = n32
	return 0
}

// editStream is EDITSTREAM. richedit.h packs its structures to 4 bytes,
// so on 64-bit Windows the callback pointer is at offset 12.
type editStream struct {
	cookie     uintptr
	err        uint32
	cbLo, cbHi uint32
}

func (b *richBox) stream(msg uint32, format uintptr, s *streamBuf, cb uintptr) {
	streamSeq++
	id := streamSeq
	streams[id] = s
	defer delete(streams, id)
	es := &editStream{cookie: id, cbLo: uint32(cb), cbHi: uint32(uint64(cb) >> 32)}
	b.send(msg, format, uintptr(unsafe.Pointer(es)))
}

// SetRTF replaces the content, and forgets the undo steps.
func (b *richBox) SetRTF(rtf []byte) {
	b.stream(emStreamIn, sfRTF, &streamBuf{data: rtf}, streamInCb)
	b.send(emEmptyUndoBuffer, 0, 0)
}

// holdsPictures puts a picture in the empty box and looks if it is given
// back the same, so that its link is known again.
func (b *richBox) holdsPictures() bool {
	var dot bytes.Buffer
	png.Encode(&dot, image.NewGray(image.Rect(0, 0, 2, 2)))
	p := &doc.Part{}
	b.SetRTF(p.RTF("![](data:image/png;base64," + base64.StdEncoding.EncodeToString(dot.Bytes()) + ")"))
	d, err := doc.ReadRTF(b.RTF())
	b.SetRTF(p.RTF(""))
	if err != nil {
		return false
	}
	for _, bl := range d.Blocks {
		if para, ok := bl.(*doc.Paragraph); ok {
			for _, r := range para.Runs {
				if r.Image != nil && bytes.Equal(r.Image.Data, dot.Bytes()) {
					return true
				}
			}
		}
	}
	return false
}

// InsertRTF replaces the selection.
func (b *richBox) InsertRTF(rtf []byte) {
	b.stream(emStreamIn, sfRTF|sffSelection, &streamBuf{data: rtf}, streamInCb)
}

// selection returns the selected characters.
func (b *richBox) selection() charRange {
	var cr charRange
	b.send(emExGetSel, 0, uintptr(unsafe.Pointer(&cr)))
	return cr
}

// leaveMarker moves the caret out of the text that stands for a picture (see
// doc.Part), to the end of it.
func (b *richBox) leaveMarker() {
	text := (&Editor{hwnd: b.hwnd}).raw()
	at := min(int(b.selection().Max), len(text))
	start := at
	for start > 0 && text[start-1] != ']' && text[start-1] != '\r' && text[start-1] != '[' {
		start--
	}
	if start == 0 || text[start-1] != '[' || !strings.HasPrefix(syscall.UTF16ToString(text[start:]), "picture: ") {
		return
	}
	for end := at; end < len(text) && text[end] != '\r'; end++ {
		if text[end] == ']' {
			b.setSelection(charRange{int32(end + 1), int32(end + 1)})
			return
		}
	}
}

func (b *richBox) setSelection(cr charRange) {
	b.send(emExSetSel, 0, uintptr(unsafe.Pointer(&cr)))
}

// RTF returns the content.
func (b *richBox) RTF() []byte {
	s := &streamBuf{}
	b.stream(emStreamOut, sfRTF, s, streamOutCb)
	return bytes.TrimRight(s.out.Bytes(), "\x00")
}

// ---- formatting ----

func (b *richBox) charFormat() charFormat {
	cf := newCharFormat()
	b.send(emGetCharFormat, scfSelection, uintptr(unsafe.Pointer(&cf)))
	return cf
}

func (b *richBox) setCharFormat(cf *charFormat) {
	b.send(emSetCharFormat, scfSelection, uintptr(unsafe.Pointer(cf)))
}

func (b *richBox) paraFormat() paraFormat {
	pf := newParaFormat()
	b.send(emGetParaFormat, 0, uintptr(unsafe.Pointer(&pf)))
	return pf
}

func (b *richBox) setParaFormat(pf *paraFormat) {
	b.send(emSetParaFormat, 0, uintptr(unsafe.Pointer(pf)))
}

// toggleEffect switches bold, italic or strikethrough of the selection.
func (b *richBox) toggleEffect(mask, effect uint32) {
	cf := b.charFormat()
	n := newCharFormat()
	n.Mask = mask
	if !(cf.Mask&mask == mask && cf.Effects&effect != 0) {
		n.Effects = effect
	}
	b.setCharFormat(&n)
}

// toggleCode switches the selection between code (the code font) and
// text.
func (b *richBox) toggleCode() {
	cf := b.charFormat()
	n := newCharFormat()
	if cf.Mask&cfmFace != 0 && doc.IsMonospace(cf.face()) {
		n.setFace(doc.DefaultFont)
	} else {
		n.setFace(doc.CodeFont)
	}
	n.Mask |= cfmCharset
	n.CharSet = 1 // DEFAULT_CHARSET
	b.setCharFormat(&n)
}

// toggleList makes the selected paragraphs bullet (pfnBullet) or numbered
// (pfnArabic) list items, or plain paragraphs again.
func (b *richBox) toggleList(kind uint16) {
	cur := b.paraFormat()
	pf := newParaFormat()
	pf.Mask = pfmNumbering | pfmStartIndent | pfmOffset | pfmNumStyle | pfmNumStart | pfmNumTab
	if !(cur.Mask&pfmNumbering != 0 && cur.Numbering == kind) {
		pf.Numbering = kind
		pf.StartIndent = max(360, cur.StartIndent)
		pf.Offset = 360
		pf.NumberingStart = 1
		pf.NumberingStyle = pfnsPeriod
		pf.NumberingTab = 360
	}
	b.setParaFormat(&pf)
}

// indent moves the selected paragraphs a list level in or out.
func (b *richBox) indent(delta int32) {
	cur := b.paraFormat()
	pf := newParaFormat()
	pf.Mask = pfmStartIndent
	pf.StartIndent = max(0, cur.StartIndent+delta)
	if cur.Numbering != 0 {
		pf.StartIndent = max(360, pf.StartIndent)
	}
	b.setParaFormat(&pf)
}

// toggleHeading makes the selected paragraphs a heading of a level, or
// normal text again. A heading is recognised by its size, bold, as in
// word4win.
func (b *richBox) toggleHeading(level int) {
	cur := b.charFormat()
	heading := cur.Mask&cfmSize != 0 && int(cur.Height) == int(doc.HeadingSize(level)*20) && cur.Effects&cfeBold != 0
	s, e := b.selectParagraphs()
	defer b.send(emExSetSel, 0, uintptr(unsafe.Pointer(&charRange{int32(s), int32(e)})))
	cf := newCharFormat()
	cf.Mask = cfmSize | cfmBold
	pf := newParaFormat()
	pf.Mask = pfmSpaceBefore | pfmSpaceAfter
	if heading {
		cf.Height = int32(doc.DefaultSize * 20)
		pf.SpaceAfter = 120
	} else {
		cf.Effects = cfeBold
		cf.Height = int32(doc.HeadingSize(level) * 20)
		pf.SpaceBefore, pf.SpaceAfter = 240, 60
		pf.Mask |= pfmNumbering | pfmStartIndent | pfmOffset
	}
	b.setCharFormat(&cf)
	b.setParaFormat(&pf)
}

// selectParagraphs widens the selection to whole paragraphs and returns
// the old one.
func (b *richBox) selectParagraphs() (int, int) {
	var cr charRange
	b.send(emExGetSel, 0, uintptr(unsafe.Pointer(&cr)))
	text := (&Editor{hwnd: b.hwnd}).raw() // positions are UTF-16 units, line ends \r
	s, e := int(cr.Min), int(cr.Max)
	ps := min(s, len(text))
	for ps > 0 && text[ps-1] != '\r' && text[ps-1] != '\n' {
		ps--
	}
	pe := min(e, len(text))
	for pe < len(text) && text[pe] != '\r' && text[pe] != '\n' {
		pe++
	}
	b.send(emExSetSel, 0, uintptr(unsafe.Pointer(&charRange{int32(ps), int32(pe)})))
	return s, e
}
