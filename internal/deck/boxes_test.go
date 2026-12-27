package deck

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

var (
	roomNone    = Slots{}
	roomBody    = Slots{Body: true}
	roomTwo     = Slots{Parts: 2}
	roomPicture = Slots{Body: true, Pictures: true}
)

// kinds writes boxes short: t for text, p for a picture, capitals when
// something is in it, and | before a new part.
func kinds(boxes []Box) string {
	var b strings.Builder
	for _, x := range boxes {
		if x.Break {
			b.WriteString("|")
		}
		k := "t"
		if x.Picture {
			k = "p"
		}
		if !x.Empty() {
			k = strings.ToUpper(k)
		}
		b.WriteString(k)
	}
	return b.String()
}

func TestBoxes(t *testing.T) {
	const pic = "![A](a.png)"
	for name, c := range map[string]struct {
		parts []string
		room  Slots
		fixed bool
		want  string
	}{
		"empty":                    {[]string{""}, roomBody, false, "t"},
		"no parts":                 {nil, roomBody, true, "t"},
		"title only":               {[]string{""}, roomNone, true, ""},
		"title only, automatic":    {[]string{""}, roomNone, false, "t"},
		"title only, with text":    {[]string{"text"}, roomNone, true, "T"},
		"title only, empty parts":  {[]string{"", ""}, roomNone, true, ""},
		"comparison":               {[]string{""}, roomTwo, true, "t|t"},
		"comparison, one side":     {[]string{"text"}, roomTwo, true, "T|t"},
		"comparison, right side":   {[]string{"", "text"}, roomTwo, true, "t|T"},
		"comparison, three":        {[]string{"a", "b", "c"}, roomTwo, true, "T|T"},
		"picture in a column":      {[]string{"text", pic}, roomTwo, false, "T|T"},
		"added column":             {[]string{"text", ""}, roomTwo, false, "T|t"},
		"inline":                   {[]string{"text\n\n" + pic}, roomBody, true, "T"},
		"in a sentence":            {[]string{"see " + pic}, roomPicture, true, "Tp"},
		"picture only":             {[]string{pic}, roomBody, true, "T"},
		"picture layout":           {[]string{"text\n\n" + pic}, roomPicture, true, "TP"},
		"picture layout, reversed": {[]string{pic + "\n\ntext"}, roomPicture, true, "PT"},
		"picture layout, empty":    {[]string{""}, roomPicture, true, "tp"},
		"picture layout, picture":  {[]string{pic}, roomPicture, true, "tP"},
		"picture layout, parts":    {[]string{"text", pic}, roomPicture, true, "TP"},
		"inline and apart":         {[]string{"a\n\n" + pic, pic}, roomPicture, true, "TP"},
		"inline, no picture apart": {[]string{"a\n\n" + pic, ""}, roomPicture, true, "Tp"},
		"one body":                 {[]string{"a", "b"}, roomBody, true, "T"},
		"one body, picture":        {[]string{"a", pic}, roomBody, true, "T"},
		"pictures of all parts":    {[]string{"a\n\n" + pic, "b\n\n" + pic}, roomPicture, true, "TP"},
	} {
		got := Boxes(c.parts, c.room, c.fixed)
		if kinds(got) != c.want {
			t.Errorf("%s: got %q, want %q", name, kinds(got), c.want)
		}
		// Nothing is lost.
		words := func(parts []string) []string {
			w := strings.Fields(strings.Join(parts, " "))
			sort.Strings(w)
			return w
		}
		if before, after := words(c.parts), words(JoinBoxes(got)); !reflect.DeepEqual(before, after) {
			t.Errorf("%s: %q became %q", name, before, after)
		}
	}
}

func TestSplitPictures(t *testing.T) {
	texts, pics, first := splitPictures("one\n\n![A](a.png)\n![B](b.png)\n\ntwo\n\n```\n![C](c.png)\n```\n\n![D][d]\n\n[d]: d.png")
	if texts != "one\n\n\n\n\ntwo\n\n```\n![C](c.png)\n```\n\n\n\n[d]: d.png" || first {
		t.Errorf("text %q, %v", texts, first)
	}
	if pics != "![A](a.png)\n![B](b.png)\n\n![D](d.png)" {
		t.Errorf("pictures %q", pics)
	}
	b := Box{Text: pics, Picture: true}
	var srcs []string
	for _, im := range b.Pictures() {
		srcs = append(srcs, im.Src)
	}
	if !reflect.DeepEqual(srcs, []string{"a.png", "b.png", "d.png"}) {
		t.Errorf("%q", srcs)
	}
}

func TestSetColumns(t *testing.T) {
	const pic = "![A](a.png)"
	for _, c := range []struct {
		parts []string
		room  Slots
		n     int
		want  []string
	}{
		{[]string{"a"}, roomBody, 3, []string{"a", "", ""}},
		{[]string{""}, roomBody, 2, []string{"", ""}},
		{[]string{"a", "b", "c"}, Slots{Parts: 3}, 2, []string{"a", "b\n\nc"}},
		{[]string{"a", "b", "c"}, Slots{Parts: 3}, 1, []string{"a\n\nb\n\nc"}},
		{[]string{"a", ""}, roomTwo, 1, []string{"a"}},
		{[]string{"a", pic}, roomTwo, 1, []string{"a\n\n" + pic}},
		// A picture box becomes a column, a picture in the text stays there.
		{[]string{"a\n\n" + pic}, roomPicture, 1, []string{"a\n\n" + pic}},
		{[]string{"a\n\n" + pic}, roomPicture, 3, []string{"a", pic, ""}},
		{[]string{"a\n\n" + pic}, roomBody, 2, []string{"a\n\n" + pic, ""}},
	} {
		got := SetColumns(Boxes(c.parts, c.room, false), c.n)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q to %d: %q, want %q", c.parts, c.n, got, c.want)
		}
	}
}

// Pictures in the text of a layout with a place for pictures stay in the
// text when the slide is written and read again.
func TestPicturesApart(t *testing.T) {
	const a, b = "![A](a.png)", "![B](b.png)"
	for _, picture := range []string{"", b} {
		boxes := []Box{{Text: "one\n\n" + a + "\n\ntwo"}, {Text: picture, Picture: true}}
		parts := JoinBoxes(boxes)
		got := Boxes(parts, roomPicture, true)
		if len(got) != 2 || got[0].Text != boxes[0].Text || got[1].Text != picture || !got[1].Picture {
			t.Errorf("%q became %+v", parts, got)
		}
		s := Parse("# T\n\n---\n\n" + strings.Join(parts, "\n\n***\n\n")).Slides[1]
		pics, rest := PicturesApart(s.Blocks)
		if want := len(picture) > 0; (len(pics) == 1) != want || len(rest) != 3 {
			t.Errorf("%q: %d pictures, %d other blocks", parts, len(pics), len(rest))
		}
	}
	pics, rest := PicturesApart(Parse("# T\n\n---\n\none\n\n" + a + "\n\ntwo").Slides[1].Blocks)
	if len(pics) != 1 || len(rest) != 2 {
		t.Errorf("one part: %d pictures, %d other blocks", len(pics), len(rest))
	}
}

func TestPlaceAndRemovePicture(t *testing.T) {
	const pic, old = "![A](a.png)", "![O](o.png)"
	for name, c := range map[string]struct {
		parts []string
		room  Slots
		at    int
		want  []string
		in    int
	}{
		"empty text":          {[]string{"a"}, roomTwo, 1, []string{"a"}, -1},
		"text":                {[]string{"a"}, roomTwo, 0, []string{"a"}, -1},
		"text next to a slot": {[]string{"a"}, roomPicture, 0, []string{"a"}, -1},
		"slot":                {[]string{"a"}, roomPicture, 1, []string{"a\n\n" + pic}, 1},
		"replace":             {[]string{"a\n\n" + old}, roomPicture, 1, []string{"a\n\n" + pic}, 1},
		"nowhere, slot":       {[]string{"a"}, roomPicture, -1, []string{"a\n\n" + pic}, 1},
		"nowhere, text":       {[]string{"a", "b"}, roomTwo, -1, []string{"a", "b\n\n" + pic}, 1},
		"no boxes":            {[]string{""}, roomNone, -1, []string{pic}, 0},
	} {
		got, in := PlacePicture(Boxes(c.parts, c.room, true), c.at, pic)
		if !reflect.DeepEqual(JoinBoxes(got), c.want) || in != c.in {
			t.Errorf("%s: %q in %d, want %q in %d", name, JoinBoxes(got), in, c.want, c.in)
		}
	}
	if got := JoinBoxes(RemovePicture(Boxes([]string{"a\n\n" + pic}, roomPicture, true), 1)); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("removed: %q", got)
	}
}
