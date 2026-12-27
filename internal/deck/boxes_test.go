package deck

import (
	"reflect"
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
		"comparison, three":        {[]string{"a", "b", "c"}, roomTwo, true, "T|T|T"},
		"picture column":           {[]string{"text", pic}, roomTwo, false, "T|P"},
		"added column":             {[]string{"text", ""}, roomTwo, false, "T|t"},
		"inline":                   {[]string{"text\n\n" + pic}, roomBody, true, "T"},
		"in a sentence":            {[]string{"see " + pic}, roomPicture, true, "Tp"},
		"picture only":             {[]string{pic}, roomBody, true, "P"},
		"picture layout":           {[]string{"text\n\n" + pic}, roomPicture, true, "TP"},
		"picture layout, reversed": {[]string{pic + "\n\ntext"}, roomPicture, true, "PT"},
		"picture layout, empty":    {[]string{""}, roomPicture, true, "tp"},
		"picture layout, picture":  {[]string{pic}, roomPicture, true, "tP"},
		"picture layout, parts":    {[]string{"text", pic}, roomPicture, true, "T|P"},
	} {
		got := Boxes(c.parts, c.room, c.fixed)
		if kinds(got) != c.want {
			t.Errorf("%s: got %q, want %q", name, kinds(got), c.want)
		}
		// Showing a slide does not change it.
		before := strings.TrimRight(strings.Join(c.parts, "\x00"), "\x00")
		if after := strings.TrimRight(strings.Join(JoinBoxes(got), "\x00"), "\x00"); after != before {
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
		n     int
		want  []string
	}{
		{[]string{"a"}, 3, []string{"a", "", ""}},
		{[]string{""}, 2, []string{"", ""}},
		{[]string{"a", "b", "c"}, 1, []string{"a\n\nb\n\nc"}},
		{[]string{"a", pic}, 1, []string{"a\n\n" + pic}},
		{[]string{"", pic}, 1, []string{pic}},
		{[]string{"a", ""}, 1, []string{"a"}},
	} {
		got := JoinBoxes(SetColumns(Boxes(c.parts, roomBody, false), c.n))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q to %d: %q, want %q", c.parts, c.n, got, c.want)
		}
	}
}

func TestPlaceAndRemovePicture(t *testing.T) {
	const pic, old = "![A](a.png)", "![O](o.png)"
	for name, c := range map[string]struct {
		parts []string
		room  Slots
		at    int
		want  string
		in    int
	}{
		"empty column":       {[]string{"a"}, roomTwo, 1, "T|P", 1},
		"other column":       {[]string{"a"}, roomTwo, -1, "T|P", 1},
		"in the text":        {[]string{"a"}, roomTwo, 0, "T|t", -1},
		"replace":            {[]string{old, "b"}, roomTwo, 0, "P|T", 0},
		"room for a picture": {[]string{"a"}, roomPicture, 0, "TP", 1},
		"full":               {[]string{"a", "b"}, roomTwo, -1, "T|T|P", 2},
		"no boxes":           {[]string{""}, roomNone, -1, "P", 0},
	} {
		got, in := PlacePicture(Boxes(c.parts, c.room, true), c.at, pic, c.room)
		if kinds(got) != c.want || in != c.in {
			t.Errorf("%s: %q in %d, want %q in %d", name, kinds(got), in, c.want, c.in)
		}
	}
	for name, c := range map[string]struct {
		parts []string
		room  Slots
		i     int
		want  []string
	}{
		"column":         {[]string{"a", pic}, roomTwo, 1, []string{"a", ""}},
		"first column":   {[]string{pic, "b"}, roomTwo, 0, []string{"", "b"}},
		"picture region": {[]string{"a\n\n" + pic}, roomPicture, 1, []string{"a"}},
		"before text":    {[]string{"a", pic + "\n\nb"}, roomPicture, 1, []string{"a", "b"}},
	} {
		got := JoinBoxes(RemovePicture(Boxes(c.parts, c.room, true), c.i))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("remove, %s: %q, want %q", name, got, c.want)
		}
	}
}
