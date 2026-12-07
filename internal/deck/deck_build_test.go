package deck

import "testing"

func TestBuildKinds(t *testing.T) {
	d := Parse("---\nbuild: slide\n---\n# A\n\n- one\n- two\n\n---\nbuild: no\n---\n## B\n\n- x\n\n---\n\n## C\n\n* starred\n")
	if len(d.Slides) != 3 {
		t.Fatalf("%d slides", len(d.Slides))
	}
	if s := d.Slides[0]; s.Build != "slide" || !s.Blocks[1].(*List).Build {
		t.Errorf("slide 1: %q", s.Build)
	}
	if s := d.Slides[1]; s.Build != "" || s.Blocks[1].(*List).Build {
		t.Errorf("slide 2: %q", s.Build)
	}
	if s := d.Slides[2]; s.Build != "slide" {
		t.Errorf("slide 3: %q", s.Build)
	}
	for in, want := range map[string]string{"yes": "fade", "true": "fade", "no": "", "": "", "Fade": "fade", "appear": "appear"} {
		if got := BuildKind(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
