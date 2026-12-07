// Package config keeps the settings of deck4win in
// %APPDATA%\deck4win\settings.json.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Settings is everything that is remembered between runs.
type Settings struct {
	// The window, in pixels; a width of 0 lets Windows choose.
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximized bool `json:"maximized"`

	// Split is the part of the window the editor takes, from 0.2 to 0.8.
	Split     float64 `json:"split"`
	StatusBar bool    `json:"statusBar"`
	Notes     bool    `json:"notes"`    // the speaker notes under the preview
	WordWrap  bool    `json:"wordWrap"` // in the editor
	// SlideMode edits the deck a slide at a time, in boxes, instead of as
	// Markdown.
	SlideMode bool `json:"slideMode"`
	FontSize  int  `json:"fontSize"` // of the editor, in points
	// PresentHere presents on the screen of the window, also when there
	// is another screen.
	PresentHere bool `json:"presentHere"`

	MatchCase bool `json:"matchCase"`
	WholeWord bool `json:"wholeWord"`

	Recent []string `json:"recent"`
}

// MaxRecent is the length of the recent decks list.
const MaxRecent = 9

// Default returns the settings of a first run.
func Default() *Settings {
	return &Settings{Split: 0.42, StatusBar: true, Notes: true, WordWrap: true, FontSize: 11}
}

// Dir returns the folder of the settings file.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "deck4win"), nil
}

// Load reads the settings; without a readable file it returns the defaults.
func Load(dir string) *Settings {
	s := Default()
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		return s
	}
	if json.Unmarshal(data, s) != nil {
		return Default()
	}
	if s.Split < 0.2 || s.Split > 0.8 {
		s.Split = 0.42
	}
	if s.FontSize < 6 || s.FontSize > 48 {
		s.FontSize = 11
	}
	if len(s.Recent) > MaxRecent {
		s.Recent = s.Recent[:MaxRecent]
	}
	return s
}

// Save writes the settings.
func (s *Settings) Save(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "settings.json.tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "settings.json"))
}

// AddRecent puts a file at the top of the recent decks.
func (s *Settings) AddRecent(path string) {
	list := []string{path}
	for _, p := range s.Recent {
		if p != path && len(list) < MaxRecent {
			list = append(list, p)
		}
	}
	s.Recent = list
}
