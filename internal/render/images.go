package render

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/maussoft/deck4win/internal/theme"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// Image is a picture of a deck or a theme: PNG, JPEG, GIF or SVG.
type Image struct {
	Ref    string
	Data   []byte
	Format string // png, jpeg, gif or svg
	W, H   int    // the natural size, in pixels

	once    sync.Once
	decoded image.Image
}

// Decoded returns the bitmap of a PNG, JPEG or GIF picture (nil for SVG or
// when it cannot be read).
func (im *Image) Decoded() image.Image {
	if im.Format == "svg" {
		return nil
	}
	im.once.Do(func() {
		im.decoded, _, _ = image.Decode(bytes.NewReader(im.Data))
	})
	return im.decoded
}

// Rasterize draws the picture at w by h pixels: an SVG is rendered at that
// size, a bitmap is returned as it is (the caller scales it).
func (im *Image) Rasterize(w, h int) image.Image {
	if im.Format != "svg" {
		return im.Decoded()
	}
	icon, err := oksvg.ReadIconStream(bytes.NewReader(im.Data), oksvg.IgnoreErrorMode)
	if err != nil || w <= 0 || h <= 0 {
		return nil
	}
	icon.SetTarget(0, 0, float64(w), float64(h))
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	icon.Draw(rasterx.NewDasher(w, h, scanner), 1)
	return img
}

// Images loads pictures and keeps them while their files do not change.
type Images struct {
	mu    sync.Mutex
	cache map[string]cached
}

type cached struct {
	mod  time.Time
	size int64
	img  *Image
	err  error
}

// NewImages makes an empty cache.
func NewImages() *Images { return &Images{cache: map[string]cached{}} }

// Load reads a picture: a file, a theme resource (builtin:...) or a data:
// URL.
func (c *Images) Load(ref string) (*Image, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var mod time.Time
	var size int64
	isFile := !strings.HasPrefix(ref, "builtin:") && !strings.HasPrefix(ref, "data:")
	if isFile {
		st, err := os.Stat(ref)
		if err != nil {
			return nil, fmt.Errorf("picture %s not found", filepath.Base(ref))
		}
		mod, size = st.ModTime(), st.Size()
	}
	if e, ok := c.cache[ref]; ok && e.mod.Equal(mod) && e.size == size {
		return e.img, e.err
	}
	img, err := load(ref)
	c.cache[ref] = cached{mod: mod, size: size, img: img, err: err}
	return img, err
}

func load(ref string) (*Image, error) {
	var data []byte
	var err error
	switch {
	case strings.HasPrefix(ref, "data:"):
		head, body, ok := strings.Cut(ref[5:], ",")
		if !ok || !strings.HasSuffix(head, ";base64") {
			return nil, fmt.Errorf("unsupported data URL")
		}
		data, err = base64.StdEncoding.DecodeString(body)
	default:
		data, err = theme.Open(ref)
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read picture %s", filepath.Base(ref))
	}
	return DecodeImage(ref, data)
}

// DecodeImage makes a picture of the content of a file.
func DecodeImage(ref string, data []byte) (*Image, error) {
	im := &Image{Ref: ref, Data: data}
	if isSVG(data) {
		im.Format = "svg"
		icon, err := oksvg.ReadIconStream(bytes.NewReader(data), oksvg.IgnoreErrorMode)
		if err != nil {
			return nil, fmt.Errorf("cannot read picture %s: %v", filepath.Base(ref), err)
		}
		im.W, im.H = int(icon.ViewBox.W+0.5), int(icon.ViewBox.H+0.5)
		if im.W <= 0 || im.H <= 0 {
			im.W, im.H = 300, 150
		}
		return im, nil
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("cannot read picture %s: %v", filepath.Base(ref), err)
	}
	im.Format, im.W, im.H = format, cfg.Width, cfg.Height
	return im, nil
}

func isSVG(data []byte) bool {
	head := strings.ToLower(string(data[:min(len(data), 512)]))
	return strings.Contains(head, "<svg") || strings.HasPrefix(strings.TrimSpace(head), "<?xml") && strings.Contains(strings.ToLower(string(data[:min(len(data), 4096)])), "<svg")
}
