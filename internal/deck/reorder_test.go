package deck

import (
	"reflect"
	"testing"
)

func letters(s string) *Document {
	d := &Document{}
	for _, r := range s {
		d.Slides = append(d.Slides, &SlideDoc{Title: string(r), TitleLevel: 2, Parts: []string{""}})
	}
	return d
}

func order(d *Document) string {
	s := ""
	for _, x := range d.Slides {
		s += x.Title
	}
	return s
}

func TestReorder(t *testing.T) {
	move := (*Document).MoveSlides
	cp := (*Document).CopySlides
	shift := (*Document).ShiftSlides
	for _, c := range []struct {
		op   func(*Document, []int, int) []int
		sel  []int
		arg  int
		want string
		now  []int
	}{
		{move, []int{0}, 3, "bcade", []int{2}},
		{move, []int{0}, 5, "bcdea", []int{4}},
		{move, []int{3}, 0, "dabce", []int{0}},
		{move, []int{1}, 1, "abcde", nil},
		{move, []int{1}, 2, "abcde", nil},
		{move, []int{0, 2, 4}, 2, "baced", []int{1, 2, 3}},
		{move, []int{1, 3}, 2, "abdce", []int{1, 2}},
		{move, []int{0, 1, 2, 3, 4}, 2, "abcde", nil},
		{cp, []int{0, 2}, 5, "abcdeac", []int{5, 6}},
		{cp, []int{1}, 0, "babcde", []int{0}},
		{shift, []int{1, 2}, -1, "bcade", []int{0, 1}},
		{shift, []int{0, 2}, -1, "acbde", []int{0, 1}},
		{shift, []int{0, 1}, -1, "abcde", nil},
		{shift, []int{1, 3}, 1, "acbed", []int{2, 4}},
	} {
		d := letters("abcde")
		now := c.op(d, c.sel, c.arg)
		if order(d) != c.want || !reflect.DeepEqual(now, c.now) {
			t.Errorf("%v to %d: %s %v, want %s %v", c.sel, c.arg, order(d), now, c.want, c.now)
		}
	}
	d := letters("abcde")
	if now := d.DeleteSlides([]int{1, 4}); order(d) != "acd" || !reflect.DeepEqual(now, []int{1}) {
		t.Errorf("delete: %s %v", order(d), now)
	}
	if d.DeleteSlides([]int{0, 1, 2}) != nil || order(d) != "acd" {
		t.Error("the last slides were deleted")
	}
}
