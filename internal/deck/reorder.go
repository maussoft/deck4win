package deck

// The slides of a document are moved, copied and deleted as a selection:
// their indexes, from low to high. A gap is a place between slides: 0 is
// before the first slide, 1 after it, and so on.

// Clone returns a copy of the slide that shares nothing with it.
func (s *SlideDoc) Clone() *SlideDoc {
	c := *s
	c.Parts = append([]string(nil), s.Parts...)
	return &c
}

func contains(sel []int, i int) bool {
	for _, s := range sel {
		if s == i {
			return true
		}
	}
	return false
}

// MoveSlides puts the selected slides together in a gap, in the order they
// have, and returns where they are now, or nil when nothing changes.
func (d *Document) MoveSlides(sel []int, gap int) []int {
	var moved, out []*SlideDoc
	at := 0
	for i, s := range d.Slides {
		if contains(sel, i) {
			moved = append(moved, s)
			continue
		}
		if i < gap {
			at++
		}
		out = append(out, s)
	}
	if len(moved) == 0 {
		return nil
	}
	out = append(out[:at:at], append(moved, out[at:]...)...)
	same := true
	for i := range out {
		same = same && out[i] == d.Slides[i]
	}
	if same {
		return nil
	}
	d.Slides = out
	return span(at, len(moved))
}

// CopySlides puts copies of the selected slides in a gap and returns where
// the copies are.
func (d *Document) CopySlides(sel []int, gap int) []int {
	var copies []*SlideDoc
	for i, s := range d.Slides {
		if contains(sel, i) {
			copies = append(copies, s.Clone())
		}
	}
	if len(copies) == 0 {
		return nil
	}
	gap = max(0, min(gap, len(d.Slides)))
	d.Slides = append(d.Slides[:gap:gap], append(copies, d.Slides[gap:]...)...)
	return span(gap, len(copies))
}

// ShiftSlides moves each selected slide one place up (by -1) or down (by
// 1), as far as there is room, and returns where they are now, or nil when
// nothing changes.
func (d *Document) ShiftSlides(sel []int, by int) []int {
	on := make([]bool, len(d.Slides))
	for _, i := range sel {
		on[i] = true
	}
	changed := false
	swap := func(i, j int) {
		if on[i] && !on[j] {
			d.Slides[i], d.Slides[j] = d.Slides[j], d.Slides[i]
			on[i], on[j] = false, true
			changed = true
		}
	}
	if by < 0 {
		for i := 1; i < len(on); i++ {
			swap(i, i-1)
		}
	} else {
		for i := len(on) - 2; i >= 0; i-- {
			swap(i, i+1)
		}
	}
	if !changed {
		return nil
	}
	var out []int
	for i, s := range on {
		if s {
			out = append(out, i)
		}
	}
	return out
}

// DeleteSlides removes the selected slides and returns the slide to show
// after it, or nil when no slide would be left.
func (d *Document) DeleteSlides(sel []int) []int {
	var out []*SlideDoc
	for i, s := range d.Slides {
		if !contains(sel, i) {
			out = append(out, s)
		}
	}
	if len(sel) == 0 || len(out) == 0 {
		return nil
	}
	d.Slides = out
	return []int{min(sel[0], len(out)-1)}
}

func span(from, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = from + i
	}
	return out
}
