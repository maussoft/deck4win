package config

import "testing"

func TestSaveLoad(t *testing.T) {
	dir := t.TempDir()
	s := Default()
	s.Notes = false
	s.Split = 0.5
	s.AddRecent(`C:\a.md`)
	s.AddRecent(`C:\b.md`)
	s.AddRecent(`C:\a.md`)
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	got := Load(dir)
	if got.Notes || !got.StatusBar || got.Split != 0.5 {
		t.Errorf("loaded %+v", got)
	}
	if len(got.Recent) != 2 || got.Recent[0] != `C:\a.md` {
		t.Errorf("recent %v", got.Recent)
	}
}

func TestDefaultsWithoutFile(t *testing.T) {
	if s := Load(t.TempDir()); s.Split != 0.42 || s.FontSize != 11 || !s.WordWrap {
		t.Errorf("defaults %+v", s)
	}
}
