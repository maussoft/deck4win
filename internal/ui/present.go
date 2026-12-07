//go:build windows

package ui

// The presentation: the slides on the whole screen, on black. With more
// than one screen it goes to a screen without the main window (the
// projector), unless View, Present on this screen is on.

import (
	"syscall"
	"time"

	"github.com/maussoft/deck4win/internal/render"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

const (
	timerCursor  = 2
	timerAnim    = 3
	presentBlack = 1
	presentWhite = 2
)

// buildDuration is how long an item of a list that builds takes to come
// in; slideIn is how far it comes from when it slides, as a part of the
// slide's width.
const (
	buildDuration = 0.3
	slideIn       = 0.06
)

type presenter struct {
	a       *App
	wnd     *ui.Modal
	pages   []*render.Page
	index   int
	step    int // the build step of the slide
	cache   map[[2]int]*dib
	anim    *anim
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
	p := &presenter{a: a, pages: pages, index: max(0, min(index, len(pages)-1)), cache: map[[2]int]*dib{}}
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
	on.WmLButtonDown(func(_ ui.WmMouse) { p.next() })
	on.WmRButtonDown(func(_ ui.WmMouse) { p.prev() })
	on.Wm(wmMouseWheel, func(m ui.Wm) uintptr {
		if int16(m.WParam>>16) < 0 {
			p.next()
		} else {
			p.prev()
		}
		return 0
	})
	on.WmTimer(timerAnim, func() {
		if p.anim == nil || p.anim.progress() >= 1 {
			p.stopAnim()
		}
		invalidate(p.wnd.Hwnd())
	})
	on.WmDestroy(func() { p.stopAnim() })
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

// next shows the next build step, or the next slide.
func (p *presenter) next() {
	if p.screen == 0 && p.step < p.pages[p.index].Steps {
		p.stopAnim()
		p.step++
		pg := p.pages[p.index]
		switch pg.Build {
		case "appear":
		case "slide":
			p.startAnim("build-slide", buildDuration, false, p.index, p.step-1)
			if p.anim != nil {
				p.anim.box = pg.StepBox(p.step)
				p.anim.pageW = pg.W
			}
		default:
			p.startAnim("fade", buildDuration, false, p.index, p.step-1)
		}
		invalidate(p.wnd.Hwnd())
		return
	}
	p.go_(p.index + 1)
}

// prev takes back a build step, or goes to the previous slide, with all
// of it shown.
func (p *presenter) prev() {
	if p.screen == 0 && p.step > 0 {
		p.stopAnim()
		p.step--
		invalidate(p.wnd.Hwnd())
		return
	}
	if p.index > 0 {
		p.show(p.index-1, p.pages[p.index-1].Steps, true)
	}
}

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
			p.jump(typed - 1)
		} else {
			p.next()
		}
	case co.VK_RIGHT, co.VK_DOWN, co.VK_SPACE, co.VK_NEXT, 'N':
		p.next()
	case co.VK_LEFT, co.VK_UP, co.VK_BACK, co.VK_PRIOR, 'P':
		p.prev()
	case co.VK_HOME:
		p.jump(0)
	case co.VK_END:
		p.jump(len(p.pages) - 1)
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

// go_ goes on to slide i, with its transition; past the last slide the
// presentation ends.
func (p *presenter) go_(i int) {
	p.screen = 0
	switch {
	case i >= len(p.pages):
		p.close()
		return
	case i < 0:
		i = 0
	}
	p.show(i, 0, false)
}

// jump goes to slide i without a transition.
func (p *presenter) jump(i int) {
	p.screen = 0
	p.stopAnim()
	i = max(0, min(i, len(p.pages)-1))
	p.index, p.step = i, 0
	invalidate(p.wnd.Hwnd())
}

// show goes to build step step of slide i. Going forward the new slide
// comes in with its transition, going back the old one leaves with its
// own, played in reverse.
func (p *presenter) show(i, step int, back bool) {
	p.screen = 0
	if i == p.index && step == p.step {
		return
	}
	p.stopAnim()
	fromIndex, fromStep := p.index, p.step
	p.index, p.step = i, step
	if i != fromIndex {
		pg := p.pages[i]
		if back {
			pg = p.pages[fromIndex]
		}
		p.startAnim(pg.Transition, pg.Duration, back, fromIndex, fromStep)
	}
	invalidate(p.wnd.Hwnd())
}

// anim is a transition being played, from one picture to the one shown.
type anim struct {
	kind  string
	back  bool
	from  *dib
	fromI [2]int
	start time.Time
	dur   time.Duration
	// box is where the items that come in are, in slide pixels of a
	// slide pageW wide, for build-slide.
	box   render.Box
	pageW float64
}

func (a *anim) progress() float64 {
	if a.dur <= 0 {
		return 1
	}
	t := min(1, float64(time.Since(a.start))/float64(a.dur))
	return t * t * (3 - 2*t) // ease in and out
}

func (p *presenter) startAnim(kind string, seconds float64, back bool, fromIndex, fromStep int) {
	if kind == "" || kind == "none" || seconds <= 0 {
		return
	}
	p.anim = &anim{kind: kind, back: back, fromI: [2]int{fromIndex, fromStep}, start: time.Now(), dur: time.Duration(seconds * float64(time.Second))}
	p.wnd.Hwnd().SetTimer(timerAnim, 10)
}

func (p *presenter) stopAnim() {
	if p.anim != nil {
		p.anim = nil
		p.wnd.Hwnd().KillTimer(timerAnim)
	}
}

func (p *presenter) slideRect(rc win.RECT, pg *render.Page) win.RECT {
	s := min(float64(rc.Right)/pg.W, float64(rc.Bottom)/pg.H)
	w, h := int32(pg.W*s+0.5), int32(pg.H*s+0.5)
	x, y := (rc.Right-w)/2, (rc.Bottom-h)/2
	return win.RECT{Left: x, Top: y, Right: x + w, Bottom: y + h}
}

// bitmap is slide i at build step step, drawn at w by h pixels.
func (p *presenter) bitmap(i, step int, w, h int) *dib {
	key := [2]int{i, step}
	if d := p.cache[key]; d != nil && d.w == w && d.h == h {
		return d
	}
	d := renderDIB(p.pages[i].At(step), w, h)
	p.cache[key] = d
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
	to := p.bitmap(p.index, p.step, w, hh)
	if a := p.anim; a != nil {
		from := p.bitmap(a.fromI[0], a.fromI[1], w, hh)
		buf := newBuffer(hdc, int32(w), int32(hh))
		drawTransition(buf.hdc, a, from, to, a.progress())
		buf.blit(hdc, sr.Left, sr.Top)
		return
	}
	to.blit(hdc, sr.Left, sr.Top)
	// Get what comes next ready while the speaker talks.
	next := [2]int{p.index, p.step + 1}
	if p.step >= p.pages[p.index].Steps {
		next = [2]int{p.index + 1, 0}
	}
	if next[0] < len(p.pages) && p.cache[next] == nil {
		defer p.bitmap(next[0], next[1], w, hh)
	}
}

// drawTransition draws a frame of a transition, at t from 0 to 1, in a
// device context the size of the pictures. Played back, the old picture
// leaves the way it would have come in.
func drawTransition(hdc uintptr, a *anim, from, to *dib, t float64) {
	w, h := int32(to.w), int32(to.h)
	if a.back {
		from, to, t = to, from, 1-t
	}
	switch a.kind {
	case "build-slide":
		// The new items slide in from the left and fade in; the rest of
		// the slide stays as it was.
		from.blit(hdc, 0, 0)
		if a.box.Empty() || a.pageW <= 0 {
			to.alphaBlit(hdc, 0, 0, w, h, t)
			return
		}
		s := float64(w) / a.pageW
		pad := 4.0
		x0 := max(0, int32((a.box.X-pad)*s))
		y0 := max(0, int32((a.box.Y-pad)*s))
		x1 := min(w, int32((a.box.X+a.box.W+pad)*s+1))
		y1 := min(h, int32((a.box.Y+a.box.H+pad)*s+1))
		if x1 <= x0 || y1 <= y0 {
			return
		}
		off := int32((1 - t) * slideIn * float64(w))
		to.alphaBlitPart(hdc, x0-off, y0, x0, y0, x1-x0, y1-y0, t)
	case "push":
		dx := int32(float64(w) * t)
		from.blit(hdc, -dx, 0)
		to.blit(hdc, w-dx, 0)
	case "wipe":
		from.blit(hdc, 0, 0)
		if cut := int32(float64(w) * t); cut > 0 {
			to.blitPart(hdc, 0, 0, cut, h)
		}
	case "zoom":
		from.blit(hdc, 0, 0)
		s := 0.8 + 0.2*t
		zw, zh := int32(float64(w)*s), int32(float64(h)*s)
		to.alphaBlit(hdc, (w-zw)/2, (h-zh)/2, zw, zh, t)
	default: // fade
		from.blit(hdc, 0, 0)
		to.alphaBlit(hdc, 0, 0, w, h, t)
	}
}
