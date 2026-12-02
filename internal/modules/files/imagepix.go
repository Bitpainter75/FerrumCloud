package files

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"

	"golang.org/x/image/bmp"
	"golang.org/x/image/draw"
)

// Pixelarbeit der Bildbearbeitung, wenn es nicht verlustfrei über jpegtran geht: Bild in der
// Lage des Plans umformen, zuschneiden, skalieren, kodieren und die Angaben der Quelle (EXIF,
// Farbprofil, Texte) in die neue Datei übernehmen. Die Standardbibliothek verwirft diese
// Angaben beim Kodieren; ohne sie verlöre ein Foto Aufnahmedaten und Farbprofil.

// pixBuf ist der Speicher eines Bildes mit festen Bytes je Pixel.
type pixBuf struct {
	pix    []byte
	stride int
	bpp    int
	rect   image.Rectangle
}

// pixOf liefert den Speicher der Bildtypen, die beim Umformen unverändert bleiben (so bleibt
// etwa ein PNG mit Palette eines mit derselben Palette, eines mit 16 Bit eines mit 16 Bit).
func pixOf(img image.Image) (pixBuf, bool) {
	switch v := img.(type) {
	case *image.RGBA:
		return pixBuf{v.Pix, v.Stride, 4, v.Rect}, true
	case *image.NRGBA:
		return pixBuf{v.Pix, v.Stride, 4, v.Rect}, true
	case *image.RGBA64:
		return pixBuf{v.Pix, v.Stride, 8, v.Rect}, true
	case *image.NRGBA64:
		return pixBuf{v.Pix, v.Stride, 8, v.Rect}, true
	case *image.Gray:
		return pixBuf{v.Pix, v.Stride, 1, v.Rect}, true
	case *image.Gray16:
		return pixBuf{v.Pix, v.Stride, 2, v.Rect}, true
	case *image.Alpha:
		return pixBuf{v.Pix, v.Stride, 1, v.Rect}, true
	case *image.Alpha16:
		return pixBuf{v.Pix, v.Stride, 2, v.Rect}, true
	case *image.CMYK:
		return pixBuf{v.Pix, v.Stride, 4, v.Rect}, true
	case *image.Paletted:
		return pixBuf{v.Pix, v.Stride, 1, v.Rect}, true
	}
	return pixBuf{}, false
}

// newLike legt ein leeres Bild desselben Typs an.
func newLike(img image.Image, r image.Rectangle) (image.Image, pixBuf) {
	var out image.Image
	switch v := img.(type) {
	case *image.RGBA:
		out = image.NewRGBA(r)
	case *image.NRGBA:
		out = image.NewNRGBA(r)
	case *image.RGBA64:
		out = image.NewRGBA64(r)
	case *image.NRGBA64:
		out = image.NewNRGBA64(r)
	case *image.Gray:
		out = image.NewGray(r)
	case *image.Gray16:
		out = image.NewGray16(r)
	case *image.Alpha:
		out = image.NewAlpha(r)
	case *image.Alpha16:
		out = image.NewAlpha16(r)
	case *image.CMYK:
		out = image.NewCMYK(r)
	case *image.Paletted:
		out = image.NewPaletted(r, v.Palette)
	default:
		out = image.NewNRGBA(r)
	}
	b, _ := pixOf(out)
	return out, b
}

// normalizeImage bringt andere Typen (YCbCr aus JPEG und WebP) in einen mit festem Speicher.
func normalizeImage(img image.Image) image.Image {
	if _, ok := pixOf(img); ok {
		return img
	}
	b := img.Bounds()
	if _, ok := img.(*image.YCbCr); ok {
		dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
		return dst
	}
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	return dst
}

// transformImage formt ein Bild nach der Matrix um (Pixel für Pixel, ohne Verlust).
func transformImage(img image.Image, m dmat) image.Image {
	img = normalizeImage(img)
	src, _ := pixOf(img)
	w, h := src.rect.Dx(), src.rect.Dy()
	nw, nh := m.size(w, h)
	if m == identityMat {
		return img
	}
	out, dst := newLike(img, image.Rect(0, 0, nw, nh))
	bpp := src.bpp
	for y := 0; y < h; y++ {
		// Doppelte Koordinaten der Pixelmitten um die Bildmitte, damit alles ganzzahlig bleibt.
		cy := 2*y + 1 - h
		row := src.pix[y*src.stride:]
		for x := 0; x < w; x++ {
			cx := 2*x + 1 - w
			nx := (m.a*cx + m.b*cy + nw - 1) / 2
			ny := (m.c*cx + m.d*cy + nh - 1) / 2
			o := ny*dst.stride + nx*bpp
			copy(dst.pix[o:o+bpp], row[x*bpp:x*bpp+bpp])
		}
	}
	return out
}

// cropImage schneidet aus einem Bild mit Ursprung 0, 0 das Rechteck aus.
func cropImage(img image.Image, r image.Rectangle) image.Image {
	b := img.Bounds()
	if r == image.Rect(0, 0, b.Dx(), b.Dy()) {
		return img
	}
	if s, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	}); ok {
		return s.SubImage(r.Add(b.Min))
	}
	return img
}

// scaleImage skaliert mit Catmull-Rom (scharf, ohne Treppen). 16-Bit-Bilder bleiben bei 16 Bit.
func scaleImage(img image.Image, w, h int) image.Image {
	var dst draw.Image
	switch img.(type) {
	case *image.RGBA64, *image.NRGBA64, *image.Gray16, *image.Alpha16:
		dst = image.NewRGBA64(image.Rect(0, 0, w, h))
	case *image.Gray:
		dst = image.NewGray(image.Rect(0, 0, w, h))
	default:
		dst = image.NewRGBA(image.Rect(0, 0, w, h))
	}
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Src, nil)
	return dst
}

// renderPlan wendet einen Plan auf das dekodierte Rohbild an.
func renderPlan(raw image.Image, p imagePlan) image.Image {
	img := transformImage(raw, p.lay)
	img = cropImage(img, p.crop)
	if p.resize() {
		img = scaleImage(img, p.outW, p.outH)
	}
	return img
}

// opaqueOnWhite legt ein Bild mit Durchsichtigkeit für JPEG auf Weiß (JPEG kennt keine).
func opaqueOnWhite(img image.Image) image.Image {
	if o, ok := img.(interface{ Opaque() bool }); ok && o.Opaque() {
		return img
	}
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Over)
	return dst
}

// encodeImage schreibt das Ergebnis im Zielformat; meta sind die Angaben der Quelle (JPEG:
// APP-Segmente, PNG: Chunks), schon passend zum Ergebnis.
func encodeImage(w io.Writer, img image.Image, format string, quality int, meta [][]byte) error {
	var buf bytes.Buffer
	switch format {
	case "jpeg":
		if err := jpeg.Encode(&buf, opaqueOnWhite(img), &jpeg.Options{Quality: quality}); err != nil {
			return err
		}
		data := buf.Bytes()
		// Nach SOI die Segmente der Quelle (JFIF zuerst, wie in der Quelle).
		if _, err := w.Write(data[:2]); err != nil {
			return err
		}
		for _, seg := range meta {
			if _, err := w.Write(seg); err != nil {
				return err
			}
		}
		_, err := w.Write(data[2:])
		return err
	case "png":
		enc := png.Encoder{CompressionLevel: png.DefaultCompression}
		if err := enc.Encode(&buf, img); err != nil {
			return err
		}
		data := buf.Bytes()
		// Signatur (8) und IHDR (25 Bytes), danach die übernommenen Chunks.
		const head = 8 + 25
		if _, err := w.Write(data[:head]); err != nil {
			return err
		}
		for _, c := range meta {
			if _, err := w.Write(c); err != nil {
				return err
			}
		}
		_, err := w.Write(data[head:])
		return err
	case "bmp":
		return bmp.Encode(w, img)
	}
	return errImageUnsupported
}

// --- Angaben der Quelle ---

// jpegMeta sammelt die Segmente vor den Bilddaten, die in die neue Datei gehören: APP0 bis
// APP13, APP15 und Kommentare. APP14 (Adobe) nicht: es beschreibt die Farbumrechnung der
// Quelle, die neue Datei ist gewöhnliches YCbCr. Im EXIF wird die Ausrichtung auf 1 gesetzt
// (die Pixel stehen schon richtig) und die Bildgröße angepasst.
func jpegMeta(r io.Reader, w, h int) [][]byte {
	data, err := io.ReadAll(io.LimitReader(r, 4<<20))
	if err != nil || len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return nil
	}
	var out [][]byte
	pos := 2
	for pos+4 <= len(data) {
		if data[pos] != 0xFF {
			break
		}
		marker := data[pos+1]
		if marker == 0xFF {
			pos++
			continue
		}
		if marker == 0xDA || marker == 0xD9 {
			break
		}
		size := int(binary.BigEndian.Uint16(data[pos+2:]))
		if size < 2 || pos+2+size > len(data) {
			break
		}
		seg := data[pos : pos+2+size]
		if (marker >= 0xE0 && marker <= 0xEF && marker != 0xEE) || marker == 0xFE {
			c := bytes.Clone(seg)
			if marker == 0xE1 && bytes.HasPrefix(c[4:], []byte("Exif\x00\x00")) {
				patchExifTIFF(c[10:], w, h)
			}
			out = append(out, c)
		}
		pos += 2 + size
	}
	return out
}

// patchExifTIFF setzt im TIFF-Block eines EXIF-Segments die Ausrichtung auf 1 und die Größe
// (PixelXDimension, PixelYDimension), soweit vorhanden. Die Werte stehen im Eintrag selbst,
// die Länge ändert sich nicht.
func patchExifTIFF(data []byte, w, h int) {
	if len(data) < 8 {
		return
	}
	t := &tiffReader{data: data}
	switch string(data[:2]) {
	case "II":
		t.order = binary.LittleEndian
	case "MM":
		t.order = binary.BigEndian
	default:
		return
	}
	if t.order.Uint16(data[2:]) != 42 {
		return
	}
	put := func(e tiffEntry, v int) {
		switch {
		case e.typ == 3 && len(e.value) >= 2 && v <= 0xFFFF:
			t.order.PutUint16(e.value, uint16(v))
		case e.typ == 4 && len(e.value) >= 4:
			t.order.PutUint32(e.value, uint32(v))
		}
	}
	var exifOff uint32
	for _, e := range t.ifd(t.order.Uint32(data[4:])) {
		switch e.tag {
		case 0x0112:
			put(e, 1)
		case 0x8769:
			exifOff, _ = t.uint(e)
		}
	}
	if exifOff != 0 {
		for _, e := range t.ifd(exifOff) {
			switch e.tag {
			case 0xA002:
				put(e, w)
			case 0xA003:
				put(e, h)
			}
		}
	}
}

// patchJPEGExif setzt im EXIF einer fertigen JPEG die Ausrichtung auf 1 und die Größe (nach
// jpegtran, das die Segmente unverändert übernimmt). Ändert nur Bytes, nie die Länge.
func patchJPEGExif(head []byte, w, h int) bool {
	if len(head) < 4 || head[0] != 0xFF || head[1] != 0xD8 {
		return false
	}
	pos := 2
	for pos+4 <= len(head) {
		if head[pos] != 0xFF {
			return false
		}
		marker := head[pos+1]
		if marker == 0xDA || marker == 0xD9 {
			return false
		}
		size := int(binary.BigEndian.Uint16(head[pos+2:]))
		if size < 2 || pos+2+size > len(head) {
			return false
		}
		seg := head[pos+4 : pos+2+size]
		if marker == 0xE1 && bytes.HasPrefix(seg, []byte("Exif\x00\x00")) {
			patchExifTIFF(seg[6:], w, h)
			return true
		}
		pos += 2 + size
	}
	return false
}

// pngKeep sind die Chunks, die eine bearbeitete PNG von der Quelle übernimmt: Farbangaben,
// Auflösung, Texte. Alle stehen vor PLTE und IDAT. eXIf nicht: seine Ausrichtung behandeln
// Browser unterschiedlich.
var pngKeep = map[string]bool{"iCCP": true, "sRGB": true, "gAMA": true, "cHRM": true, "pHYs": true, "tEXt": true, "zTXt": true, "iTXt": true}

// pngMeta liest die zu übernehmenden Chunks einer PNG (vollständig mit Länge und Prüfsumme).
func pngMeta(r io.Reader) [][]byte {
	data, err := io.ReadAll(io.LimitReader(r, 16<<20))
	if err != nil || len(data) < 8 || string(data[:8]) != "\x89PNG\r\n\x1a\n" {
		return nil
	}
	var out [][]byte
	pos := 8
	for pos+12 <= len(data) {
		n := int(binary.BigEndian.Uint32(data[pos:]))
		if n < 0 || pos+12+n > len(data) {
			break
		}
		typ := string(data[pos+4 : pos+8])
		if typ == "IDAT" || typ == "IEND" {
			break
		}
		chunk := data[pos : pos+12+n]
		if pngKeep[typ] && crc32.ChecksumIEEE(chunk[4:8+n]) == binary.BigEndian.Uint32(chunk[8+n:]) {
			out = append(out, bytes.Clone(chunk))
		}
		pos += 12 + n
	}
	return out
}
