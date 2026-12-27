package doc

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// PictureLink writes the path of a picture as a link in Markdown.
func PictureLink(path string) string {
	return strings.NewReplacer("%", "%25", " ", "%20", "(", "%28", ")", "%29", "<", "%3C", ">", "%3E").Replace(filepath.ToSlash(path))
}

// IsPictureFile tells by its name whether a file is a picture that a slide
// can show.
func IsPictureFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".svg":
		return true
	}
	return false
}

// AddPicture returns the path of a picture relative to the folder of the
// deck. A picture from somewhere else is copied to that folder; it never
// overwrites another file there.
func AddPicture(dir, path string) (string, error) {
	if rel, err := filepath.Rel(dir, path); err == nil && filepath.IsLocal(rel) {
		return rel, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return SavePicture(dir, filepath.Base(path), data)
}

// SavePicture writes a picture in the folder of the deck and returns its
// name there, which has some of its content in it when another file has the
// name already.
func SavePicture(dir, name string, data []byte) (string, error) {
	ext := filepath.Ext(name)
	sum := sha256.Sum256(data)
	for _, n := range []string{name, strings.TrimSuffix(name, ext) + "-" + hex.EncodeToString(sum[:4]) + ext} {
		have, err := os.ReadFile(filepath.Join(dir, n))
		if err == nil && bytes.Equal(have, data) {
			return n, nil
		}
		if errors.Is(err, os.ErrNotExist) {
			return n, os.WriteFile(filepath.Join(dir, n), data, 0o644)
		}
	}
	return "", errors.New("there is another file with the name " + name)
}

// DIBToPNG converts a picture as the Windows clipboard has it to PNG; it
// returns nil when it cannot.
func DIBToPNG(dib []byte) []byte { return dibToPNG(dib) }
