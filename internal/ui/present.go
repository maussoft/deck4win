//go:build windows

package ui

// The presentation: the slides on the whole screen, on black. With more
// than one screen it goes to a screen without the main window (the
// projector), unless View, Present on this screen is on.

import (
	"syscall"

	"github.com/maussoft/deck4win/internal/render"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

const (
	timerCursor  = 2
	presentBlack = 1
	presentWhite = 2
)

type presenter struct {
	a       *App
	wnd     *ui.Modal
	pages   []*render.Page
	index   int
	cache   map[int]*dib
	screen  int // 0, presentBlack or presentWhite
	typed   int // a slide number being typed
	hidden  bool
	lastPos win.POINT
}

var (
	procEnumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")
	procMonitorFromWindow   = user32.NewProc("MonitorFromWindow")
	procShowCursor          = user32.NewProc("ShowCursor")
)

var (
	monitorList []win.RECT
	monitorCb   = syscall.NewCallback(func(hmon, hdc uintptr, rc *win.RECT, data uintptr) uintptr {
		monitorList = append(monitorList, *rc)
		return 1
	})
)

// monitors lists the screens, as rectangles.
func monitors() []win.RECT {
	monitorList = nil
	procEnumDisplayMonitors.Call(0, 0, monitorCb, 0)
	return monitorList
}

// presentRect is the screen to present on.
func (a *App) presentRect() win.RECT {
	h := a.wnd.Hwnd()
	mi, err := h.MonitorFromWindow(co.MONITOR_DEFAULTTONEAREST).GetMonitorInfo()
	here := win.RECT{Right: 1280, Bottom: 720}
	if err == nil {
		here = mi.RcMonitor
	}
	if !a.cfg.PresentHere {
		for _, rc := range monitors() {
			if rc != here {
				return rc
			}
		}
	}
	return here
}

// present shows the slides from slide index.
func (a *App) present(index int) {
	if a.presenting {
		return
	}
	a.reparse()
	if len(a.doc.Deck.Slides) == 0 {
		return
	}
	restore := waitCursor()
	pages := a.r.Pages(a.doc)
	restore()
	p := &presenter{a: a, pages: pages, index: max(0, min(index, len(pages)-1)), cache: map[int]*dib{}}
	rc := a.presentRect()
	p.wnd = ui.NewModal(a.wnd, ui.OptsModal().
		ClassName("Deck4WinPresent").
		ClassBrush(win.HBRUSH(solidBrush(0))).
		ClassCursor(win.HCURSOR(loadCursor(idcArrow))).
		ClassStyle(co.CS_DBLCLKS).
		Title(a.doc.Deck.Meta["title"]).
		Style(co.WS_POPUP|co.WS_VISIBLE).
		ExStyle(0).
		ProcessDlgMsgs(false). // the arrows, Enter and Esc are for the slides
		Size(int(rc.Right-rc.Left), int(rc.Bottom-rc.Top)))
	p.events(rc)
	a.presenting = true
	p.wnd.ShowModal()
	a.presenting = false
	if p.hidden {
		procShowCursor.Call(1)
	}
	a.goToSlide(p.index)
}

func (p *presenter) events(rc win.RECT) {
	on := p.wnd.On()
	on.WmCreate(func(_ ui.WmCreate) int {
		p.wnd.Hwnd().SetWindowPos(win.HWND(^uintptr(0)), win.POINT{X: rc.Left, Y: rc.Top}, // HWND_TOPMOST
			win.SIZE{Cx: rc.Right - rc.Left, Cy: rc.Bottom - rc.Top}, co.SWP_SHOWWINDOW)
		procSetForegroundWindow.Call(uintptr(p.wnd.Hwnd()))
		// Without a child to take the focus, the window takes it itself;
		// without focus the keys would come as WM_SYSKEYDOWN.
		p.wnd.Hwnd().SetFocus()
		p.wnd.Hwnd().SetTimer(timerCursor, 2500)
		return 0
	})
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 })
	on.WmPaint(p.paint)
	on.WmKeyDown(func(k ui.WmKey) { p.key(k.VirtualKeyCode()) })
	on.WmLButtonDown(func(_ ui.WmMouse) { p.go_(p.index + 1) })
	on.WmRButtonDown(func(_ ui.WmMouse) { p.go_(p.index - 1) })
	on.Wm(wmMouseWheel, func(m ui.Wm) uintptr {
		if int16(m.WParam>>16) < 0 {
			p.go_(p.index + 1)
		} else {
			p.go_(p.index - 1)
		}
		return 0
	})
	on.WmMouseMove(func(m ui.WmMouse) {
		pos := m.Pos()
		if pos == p.lastPos {
			return
		}
		p.lastPos = pos
		if p.hidden {
			p.hidden = false
			procShowCursor.Call(1)
		}
		p.wnd.Hwnd().SetTimer(timerCursor, 2500)
	})
	on.WmTimer(timerCursor, func() {
		p.wnd.Hwnd().KillTimer(timerCursor)
		if !p.hidden {
			p.hidden = true
			procShowCursor.Call(0)
		}
	})
	on.Wm(co.WM_ACTIVATE, func(m ui.Wm) uintptr {
		if m.WParam&0xFFFF == 0 && p.hidden { // inactive: the cursor is for the other windows
			p.hidden = false
			procShowCursor.Call(1)
		}
		if m.WParam&0xFFFF != 0 {
			p.wnd.Hwnd().SetFocus()
		}
		return p.wnd.Hwnd().DefWindowProc(m.Msg, m.WParam, m.LParam)
	})
}

func (p *presenter) close() { p.wnd.Hwnd().SendMessage(co.WM_CLOSE, 0, 0) }

func (p *presenter) key(vk co.VK) {
	switch {
	case vk >= '0' && vk <= '9':
		p.typed = p.typed*10 + int(vk-'0')
		return
	case vk >= co.VK_NUMPAD0 && vk <= co.VK_NUMPAD9:
		p.typed = p.typed*10 + int(vk-co.VK_NUMPAD0)
		return
	}
	typed := p.typed
	p.typed = 0
	switch vk {
	case co.VK_ESCAPE:
		if p.screen != 0 {
			p.screen = 0
			invalidate(p.wnd.Hwnd())
			return
		}
		p.close()
	case co.VK_RETURN:
		if typed > 0 {
			p.go_(typed - 1)
		} else {
			p.go_(p.index + 1)
		}
	case co.VK_RIGHT, co.VK_DOWN, co.VK_SPACE, co.VK_NEXT, 'N':
		p.go_(p.index + 1)
	case co.VK_LEFT, co.VK_UP, co.VK_BACK, co.VK_PRIOR, 'P':
		p.go_(p.index - 1)
	case co.VK_HOME:
		p.go_(0)
	case co.VK_END:
		p.go_(len(p.pages) - 1)
	case 'B', co.VK_OEM_PERIOD:
		p.toggle(presentBlack)
	case 'W', co.VK_OEM_COMMA:
		p.toggle(presentWhite)
	}
}

func (p *presenter) toggle(screen int) {
	if p.screen == screen {
		p.screen = 0
	} else {
		p.screen = screen
	}
	invalidate(p.wnd.Hwnd())
}

// go_ shows slide i; past the last slide the presentation ends.
func (p *presenter) go_(i int) {
	p.screen = 0
	switch {
	case i >= len(p.pages):
		p.close()
		return
	case i < 0:
		i = 0
	}
	if i != p.index {
		p.index = i
		invalidate(p.wnd.Hwnd())
	}
}

func (p *presenter) slideRect(rc win.RECT, pg *render.Page) win.RECT {
	s := min(float64(rc.Right)/pg.W, float64(rc.Bottom)/pg.H)
	w, h := int32(pg.W*s+0.5), int32(pg.H*s+0.5)
	x, y := (rc.Right-w)/2, (rc.Bottom-h)/2
	return win.RECT{Left: x, Top: y, Right: x + w, Bottom: y + h}
}

func (p *presenter) bitmap(i int, w, h int) *dib {
	if d := p.cache[i]; d != nil && d.w == w && d.h == h {
		return d
	}
	d := renderDIB(p.pages[i], w, h)
	p.cache[i] = d
	return d
}

func (p *presenter) paint() {
	h := p.wnd.Hwnd()
	var ps win.PAINTSTRUCT
	hdcW, err := h.BeginPaint(&ps)
	if err != nil {
		return
	}
	defer h.EndPaint(&ps)
	rc, _ := h.GetClientRect()
	hdc := uintptr(hdcW)
	switch p.screen {
	case presentBlack:
		fillRect(hdc, &rc, 0)
		return
	case presentWhite:
		fillRect(hdc, &rc, 0xFFFFFF)
		return
	}
	pg := p.pages[p.index]
	sr := p.slideRect(rc, pg)
	// The black bars around a slide of another shape than the screen.
	for _, bar := range []win.RECT{
		{Left: 0, Top: 0, Right: rc.Right, Bottom: sr.Top},
		{Left: 0, Top: sr.Bottom, Right: rc.Right, Bottom: rc.Bottom},
		{Left: 0, Top: sr.Top, Right: sr.Left, Bottom: sr.Bottom},
		{Left: sr.Right, Top: sr.Top, Right: rc.Right, Bottom: sr.Bottom},
	} {
		if bar.Right > bar.Left && bar.Bottom > bar.Top {
			fillRect(hdc, &bar, 0)
		}
	}
	w, hh := int(sr.Right-sr.Left), int(sr.Bottom-sr.Top)
	p.bitmap(p.index, w, hh).blit(hdc, sr.Left, sr.Top)
	// Get the next slide ready while the speaker talks.
	if next := p.index + 1; next < len(p.pages) {
		if p.cache[next] == nil {
			defer p.bitmap(next, w, hh)
		}
	}
}
