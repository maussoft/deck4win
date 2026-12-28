package doc

import (
	"encoding/binary"
	"image"
	"image/color"
)

// wmf makes a Windows metafile of a picture: the one format for pictures in
// RTF that every RichEdit control takes. Transparent parts become white.
func wmf(img image.Image) []byte {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	stride := (w*3 + 3) / 4 * 4
	le := binary.LittleEndian
	dib := le.AppendUint32(nil, 40)
	dib = le.AppendUint32(dib, uint32(w))
	dib = le.AppendUint32(dib, uint32(h))
	dib = le.AppendUint16(dib, 1)
	dib = le.AppendUint16(dib, 24)
	dib = append(dib, make([]byte, 24)...)
	pix := make([]byte, stride*h)
	for y := range h {
		row := pix[(h-1-y)*stride:]
		for x := range w {
			c := color.NRGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA)
			on := func(v uint8) byte { return byte((int(v)*int(c.A) + 255*(255-int(c.A))) / 255) }
			row[x*3], row[x*3+1], row[x*3+2] = on(c.B), on(c.G), on(c.R)
		}
	}
	dib = append(dib, pix...)

	var recs []byte
	most := 0
	rec := func(fn uint16, data []byte) {
		n := 3 + len(data)/2
		most = max(most, n)
		recs = le.AppendUint32(recs, uint32(n))
		recs = le.AppendUint16(recs, fn)
		recs = append(recs, data...)
	}
	words := func(v ...int) []byte {
		var out []byte
		for _, x := range v {
			out = le.AppendUint16(out, uint16(x))
		}
		return out
	}
	rec(0x0103, words(8))    // SetMapMode(MM_ANISOTROPIC)
	rec(0x020B, words(0, 0)) // SetWindowOrg
	rec(0x020C, words(h, w)) // SetWindowExt
	// StretchDIBits: SRCCOPY, the colours, the source and the target.
	rec(0x0F43, append(words(0x0020, 0x00CC, 0, h, w, 0, 0, h, w, 0, 0), dib...))
	rec(0, nil)
	out := words(1, 9, 0x0300)
	out = le.AppendUint32(out, uint32(9+len(recs)/2))
	out = append(out, words(0)...)
	out = le.AppendUint32(out, uint32(most))
	out = append(out, words(0)...)
	return append(out, recs...)
}
