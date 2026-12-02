package files

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
)

// Symbole (ICO) und Mauszeiger (CUR): eine Liste von Bildern in mehreren Größen, jedes als PNG
// oder als Bitmap ohne Dateikopf mit doppelter Höhe (Farben, darunter die UND-Maske). Genommen
// wird das größte, bei gleicher Größe das mit den meisten Farben.

const maxIconBytes = 10 << 20

func decodeIcon(data []byte) (image.Image, error) {
	if len(data) < 6 || binary.LittleEndian.Uint16(data) != 0 {
		return nil, errNoThumb
	}
	typ := binary.LittleEndian.Uint16(data[2:])
	count := int(binary.LittleEndian.Uint16(data[4:]))
	if (typ != 1 && typ != 2) || count == 0 || 6+16*count > len(data) {
		return nil, errNoThumb
	}
	bestArea, bestBits, bestOff, bestSize := -1, -1, 0, 0
	for i := 0; i < count; i++ {
		e := data[6+16*i:]
		w, h := int(e[0]), int(e[1])
		if w == 0 {
			w = 256
		}
		if h == 0 {
			h = 256
		}
		bits := int(binary.LittleEndian.Uint16(e[6:]))
		if typ == 2 {
			bits = 0 // bei CUR stehen dort die Koordinaten des Zeigers
		}
		size := int(binary.LittleEndian.Uint32(e[8:]))
		off := int(binary.LittleEndian.Uint32(e[12:]))
		if off < 0 || size <= 0 || off+size > len(data) || off+size < off {
			continue
		}
		// Die Kopfangabe ist bei 256 und mehr nur 0; die echte Größe steht im Bild.
		if pw, ph, ok := iconEntrySize(data[off : off+size]); ok {
			w, h = pw, ph
		}
		if w*h > bestArea || (w*h == bestArea && bits > bestBits) {
			bestArea, bestBits, bestOff, bestSize = w*h, bits, off, size
		}
	}
	if bestArea <= 0 {
		return nil, errNoThumb
	}
	entry := data[bestOff : bestOff+bestSize]
	if bytes.HasPrefix(entry, []byte("\x89PNG")) {
		cfg, err := png.DecodeConfig(bytes.NewReader(entry))
		if err != nil || int64(cfg.Width)*int64(cfg.Height) > maxThumbPixels {
			return nil, errNoThumb
		}
		img, err := png.Decode(bytes.NewReader(entry))
		if err != nil {
			return nil, errNoThumb
		}
		return img, nil
	}
	return decodeIconDIB(entry)
}

// iconEntrySize liest die Größe aus dem Bild selbst (PNG-Kopf oder BITMAPINFOHEADER).
func iconEntrySize(b []byte) (int, int, bool) {
	if bytes.HasPrefix(b, []byte("\x89PNG")) && len(b) >= 24 {
		return int(binary.BigEndian.Uint32(b[16:])), int(binary.BigEndian.Uint32(b[20:])), true
	}
	if len(b) >= 40 && binary.LittleEndian.Uint32(b) >= 40 {
		w := int(int32(binary.LittleEndian.Uint32(b[4:])))
		h := int(int32(binary.LittleEndian.Uint32(b[8:]))) / 2
		if w > 0 && h > 0 {
			return w, h, true
		}
	}
	return 0, 0, false
}

// decodeIconDIB liest eine Bitmap mit 1, 4, 8, 24 oder 32 Bit je Punkt samt UND-Maske.
func decodeIconDIB(b []byte) (image.Image, error) {
	if len(b) < 40 {
		return nil, errNoThumb
	}
	hdr := int(binary.LittleEndian.Uint32(b))
	w := int(int32(binary.LittleEndian.Uint32(b[4:])))
	h := int(int32(binary.LittleEndian.Uint32(b[8:]))) / 2
	bits := int(binary.LittleEndian.Uint16(b[14:]))
	compression := binary.LittleEndian.Uint32(b[16:])
	used := int(binary.LittleEndian.Uint32(b[32:]))
	if hdr < 40 || hdr > len(b) || w <= 0 || h <= 0 || w > 4096 || h > 4096 || compression != 0 {
		return nil, errNoThumb
	}
	var palette []color.NRGBA
	pos := hdr
	if bits <= 8 {
		n := 1 << bits
		if used > 0 && used < n {
			n = used
		}
		if pos+4*n > len(b) {
			return nil, errNoThumb
		}
		for i := 0; i < n; i++ {
			p := b[pos+4*i:]
			palette = append(palette, color.NRGBA{p[2], p[1], p[0], 0xFF})
		}
		pos += 4 * n
	}
	switch bits {
	case 1, 4, 8, 24, 32:
	default:
		return nil, errNoThumb
	}
	stride := ((w*bits + 31) / 32) * 4
	maskStride := ((w + 31) / 32) * 4
	if pos+stride*h > len(b) {
		return nil, errNoThumb
	}
	pixels := b[pos : pos+stride*h]
	var mask []byte
	if m := pos + stride*h; m+maskStride*h <= len(b) {
		mask = b[m : m+maskStride*h]
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	anyAlpha := false
	for y := 0; y < h; y++ {
		row := pixels[(h-1-y)*stride:]
		for x := 0; x < w; x++ {
			var c color.NRGBA
			switch bits {
			case 32:
				p := row[4*x:]
				c = color.NRGBA{p[2], p[1], p[0], p[3]}
				if p[3] != 0 {
					anyAlpha = true
				}
			case 24:
				p := row[3*x:]
				c = color.NRGBA{p[2], p[1], p[0], 0xFF}
			default:
				per := 8 / bits
				v := int(row[x/per]>>(uint(8-bits)-uint(x%per)*uint(bits))) & (1<<bits - 1)
				if v < len(palette) {
					c = palette[v]
				}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	// Die UND-Maske gilt, wenn das Bild keinen eigenen Alphakanal hat (oder er überall 0 ist).
	if mask != nil && (bits != 32 || !anyAlpha) {
		for y := 0; y < h; y++ {
			row := mask[(h-1-y)*maskStride:]
			for x := 0; x < w; x++ {
				transparent := row[x/8]&(0x80>>uint(x%8)) != 0
				i := img.PixOffset(x, y)
				if transparent {
					img.Pix[i+3] = 0
				} else {
					img.Pix[i+3] = 0xFF
				}
			}
		}
	}
	return img, nil
}
