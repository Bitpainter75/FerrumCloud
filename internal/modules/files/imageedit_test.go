package files

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Farben der vier Viertel des angezeigten Testbildes: oben links rot, oben rechts grün, unten
// links blau, unten rechts weiß. Daran lässt sich jede Drehung und Spiegelung ablesen.
var (
	qRed   = color.RGBA{220, 20, 20, 255}
	qGreen = color.RGBA{20, 200, 20, 255}
	qBlue  = color.RGBA{20, 20, 220, 255}
	qWhite = color.RGBA{250, 250, 250, 255}
)

// quadrants zeichnet das angezeigte Testbild w x h.
func quadrants(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := qRed
			switch {
			case x >= w/2 && y < h/2:
				c = qGreen
			case x < w/2 && y >= h/2:
				c = qBlue
			case x >= w/2 && y >= h/2:
				c = qWhite
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// inverseOrient ist die Ausrichtung, die eine Ausrichtung rückgängig macht.
func inverseOrient(o int) int {
	switch o {
	case 6:
		return 8
	case 8:
		return 6
	}
	return o
}

// exifAPP1 baut ein APP1 mit EXIF: Ausrichtung und Bildgröße (PixelX/YDimension, LONG).
func exifAPP1(orientation, w, h int) []byte {
	le := binary.LittleEndian
	tiff := []byte("II*\x00")
	tiff = le.AppendUint32(tiff, 8)
	// IFD0: zwei Einträge (Ausrichtung, Verweis auf das EXIF-IFD), danach 0.
	tiff = le.AppendUint16(tiff, 2)
	tiff = le.AppendUint16(tiff, 0x0112)
	tiff = le.AppendUint16(tiff, 3)
	tiff = le.AppendUint32(tiff, 1)
	tiff = le.AppendUint16(tiff, uint16(orientation))
	tiff = le.AppendUint16(tiff, 0)
	exifOff := 8 + 2 + 2*12 + 4
	tiff = le.AppendUint16(tiff, 0x8769)
	tiff = le.AppendUint16(tiff, 4)
	tiff = le.AppendUint32(tiff, 1)
	tiff = le.AppendUint32(tiff, uint32(exifOff))
	tiff = le.AppendUint32(tiff, 0)
	tiff = le.AppendUint16(tiff, 2)
	for _, e := range [][2]int{{0xA002, w}, {0xA003, h}} {
		tiff = le.AppendUint16(tiff, uint16(e[0]))
		tiff = le.AppendUint16(tiff, 4)
		tiff = le.AppendUint32(tiff, 1)
		tiff = le.AppendUint32(tiff, uint32(e[1]))
	}
	tiff = le.AppendUint32(tiff, 0)
	payload := append([]byte("Exif\x00\x00"), tiff...)
	seg := []byte{0xFF, 0xE1}
	seg = binary.BigEndian.AppendUint16(seg, uint16(len(payload)+2))
	return append(seg, payload...)
}

var iccSegment = func() []byte {
	payload := append([]byte("ICC_PROFILE\x00\x01\x01"), []byte("not a real profile")...)
	seg := []byte{0xFF, 0xE2}
	seg = binary.BigEndian.AppendUint16(seg, uint16(len(payload)+2))
	return append(seg, payload...)
}()

// makeJPEG kodiert das angezeigte Bild shown so, dass es mit der Ausrichtung o wieder so
// erscheint: gespeichert werden die Pixel in der Gegenrichtung (über orient aus thumb.go, also
// unabhängig vom Code der Bearbeitung).
func makeJPEG(t *testing.T, shown image.Image, o int, gray bool) []byte {
	t.Helper()
	raw := orient(shown, inverseOrient(o))
	var src image.Image = raw
	if gray {
		g := image.NewGray(raw.Bounds())
		for y := 0; y < raw.Bounds().Dy(); y++ {
			for x := 0; x < raw.Bounds().Dx(); x++ {
				g.Set(x, y, raw.At(x, y))
			}
		}
		src = g
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	b := raw.Bounds()
	data := buf.Bytes()
	out := append([]byte{}, data[:2]...)
	out = append(out, exifAPP1(o, b.Dx(), b.Dy())...)
	out = append(out, iccSegment...)
	return append(out, data[2:]...)
}

// rawSegments sind die Segmente vor den Bilddaten, unverändert (wie jpegtran -copy all).
func rawSegments(data []byte) [][]byte {
	var out [][]byte
	pos := 2
	for pos+4 <= len(data) && data[pos] == 0xFF {
		marker := data[pos+1]
		if marker == 0xDA || marker == 0xD9 {
			break
		}
		size := int(binary.BigEndian.Uint16(data[pos+2:]))
		if marker >= 0xE0 && marker <= 0xEF || marker == 0xFE {
			out = append(out, append([]byte{}, data[pos:pos+2+size]...))
		}
		pos += 2 + size
	}
	return out
}

// fakeJpegtran ersetzt jpegtran: es formt um oder schneidet zu (über Dekodieren und neu
// Kodieren, aber mit denselben Regeln: -perfect bricht bei Randblöcken ab, ein Zuschnitt muss an
// einer Blockgrenze beginnen) und übernimmt alle Segmente unverändert.
type fakeJpegtran struct {
	mu    sync.Mutex
	calls []string
	fail  bool
}

func (f *fakeJpegtran) run(_ context.Context, args []string, in *os.File, out io.Writer) error {
	f.mu.Lock()
	f.calls = append(f.calls, strings.Join(args, " "))
	f.mu.Unlock()
	if f.fail {
		return fmt.Errorf("kaputt")
	}
	data, err := io.ReadAll(in)
	if err != nil {
		return err
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return err
	}
	mw, mh := jpegMCU(bytes.NewReader(data))
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	var res image.Image
	if i := indexOf(args, "-crop"); i >= 0 {
		var cw, ch, cx, cy int
		if _, err := fmt.Sscanf(args[i+1], "%dx%d+%d+%d", &cw, &ch, &cx, &cy); err != nil {
			return err
		}
		if cx%mw != 0 || cy%mh != 0 || cx+cw > w || cy+ch > h {
			return fmt.Errorf("crop nicht an Blockgrenze")
		}
		res = cropImage(normalizeImage(img), image.Rect(cx, cy, cx+cw, cy+ch))
	} else {
		code := 0
		for c, a := range jpegtranTransform {
			if strings.Contains(strings.Join(args, " "), strings.Join(a, " ")) {
				code = c
			}
		}
		if code == 0 {
			return fmt.Errorf("unbekannt: %v", args)
		}
		if !perfectTransform(code, w, h, mw, mh) {
			return fmt.Errorf("not perfect")
		}
		res = transformImage(img, orientMat(code))
	}
	return encodeImage(out, res, "jpeg", 95, rawSegments(data))
}

func (f *fakeJpegtran) all() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(f.calls, " | ")
}

func indexOf(list []string, s string) int {
	for i, v := range list {
		if v == s {
			return i
		}
	}
	return -1
}

func imageEnv(t *testing.T) (*env, Area) {
	e := newEnv(t)
	e.m.jpegtranPath = ""
	return e, e.personal(e.anna)
}

func withFakeJpegtran(e *env) *fakeJpegtran {
	f := &fakeJpegtran{}
	e.m.jpegtranPath = "jpegtran"
	e.m.runJpegtran = f.run
	return f
}

type editBody struct {
	Area    int64     `json:"area"`
	Path    string    `json:"path"`
	Ops     []imageOp `json:"ops"`
	Quality int       `json:"quality,omitempty"`
	Target  struct {
		Mode string `json:"mode,omitempty"`
		Name string `json:"name,omitempty"`
	} `json:"target"`
	DryRun bool `json:"dryRun,omitempty"`
}

func editImage(e *env, a Area, p string, mode string, ops ...imageOp) resp {
	b := editBody{Area: a.ID, Path: p, Ops: ops}
	b.Target.Mode = mode
	return e.do(e.anna, "POST", "/image/edit", b)
}

func rot(deg int) imageOp { return imageOp{Op: "rotate", Deg: deg} }

// decodeArea dekodiert eine Datei des Bereichs und liefert dazu die EXIF-Angaben.
func decodeArea(t *testing.T, e *env, a Area, p string) (image.Image, []byte) {
	t.Helper()
	data := []byte(readArea(t, e, a, p))
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode %s: %v", p, err)
	}
	return img, data
}

func near(c color.Color, want color.RGBA) bool {
	r, g, b, _ := c.RGBA()
	d := func(x uint32, y uint8) int { return max(int(x>>8)-int(y), int(y)-int(x>>8)) }
	return d(r, want.R) < 40 && d(g, want.G) < 40 && d(b, want.B) < 40
}

// checkQuadrants prüft die Farben in der Mitte der vier Viertel.
func checkQuadrants(t *testing.T, img image.Image, tl, tr, bl, br color.RGBA) {
	t.Helper()
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	pts := []struct {
		x, y int
		want color.RGBA
		name string
	}{{w / 4, h / 4, tl, "oben links"}, {3 * w / 4, h / 4, tr, "oben rechts"}, {w / 4, 3 * h / 4, bl, "unten links"}, {3 * w / 4, 3 * h / 4, br, "unten rechts"}}
	for _, p := range pts {
		if c := img.At(b.Min.X+p.x, b.Min.Y+p.y); !near(c, p.want) {
			t.Fatalf("%s: %v, erwartet %v", p.name, c, p.want)
		}
	}
}

func TestPlanImageEditGeometry(t *testing.T) {
	p, err := planImageEdit(400, 300, 1, []imageOp{rot(90)})
	if err != nil || p.outW != 300 || p.outH != 400 || p.lay.orientOf() != 6 || !p.fullCrop() {
		t.Fatalf("drehen: %+v %v", p, err)
	}
	// EXIF 6: angezeigt 300 x 400; die obere Hälfte des angezeigten Bildes.
	p, err = planImageEdit(400, 300, 6, []imageOp{{Op: "crop", X0: 0, Y0: 0, X1: 1, Y1: 0.5}})
	if err != nil || p.outW != 300 || p.outH != 200 || p.crop != image.Rect(0, 0, 300, 200) || p.lay.orientOf() != 6 {
		t.Fatalf("EXIF 6 und zuschneiden: %+v %v", p, err)
	}
	// Erst zuschneiden (linke Hälfte), dann nach rechts drehen: der Zuschnitt wandert mit.
	p, _ = planImageEdit(400, 300, 1, []imageOp{{Op: "crop", X0: 0, Y0: 0, X1: 0.5, Y1: 1}, rot(90)})
	if p.crop != image.Rect(0, 0, 300, 200) || p.outW != 300 || p.outH != 200 {
		t.Fatalf("zuschneiden, drehen: %+v", p)
	}
	// Spiegeln und viermal drehen ergibt wieder die Ausgangslage plus Spiegelung.
	p, _ = planImageEdit(10, 20, 1, []imageOp{{Op: "flip", Axis: "h"}, rot(90), rot(90), rot(-90), rot(-90)})
	if p.lay.orientOf() != 2 {
		t.Fatalf("spiegeln: %d", p.lay.orientOf())
	}
	// Größe ändern, danach zuschneiden: das Ergebnis hat die Hälfte der neuen Größe.
	p, _ = planImageEdit(400, 300, 1, []imageOp{{Op: "resize", W: 200, H: 150}, {Op: "crop", X0: 0.5, Y0: 0, X1: 1, Y1: 1}})
	if p.outW != 100 || p.outH != 150 || p.crop != image.Rect(200, 0, 400, 300) || !p.resize() {
		t.Fatalf("skalieren, zuschneiden: %+v", p)
	}
	// Doppelte Größe geht, mehr nicht.
	if _, err := planImageEdit(400, 300, 1, []imageOp{{Op: "resize", W: 800, H: 600}}); err != nil {
		t.Fatal(err)
	}
	for _, ops := range [][]imageOp{
		nil,
		{{Op: "resize", W: 802, H: 600}},
		{{Op: "resize", W: 0, H: 10}},
		{rot(45)},
		{{Op: "flip", Axis: "x"}},
		{{Op: "crop", X0: 0.5, Y0: 0, X1: 0.5, Y1: 1}},
		{{Op: "crop", X0: -0.1, Y0: 0, X1: 1, Y1: 1}},
		{{Op: "crop", X0: 0, Y0: 0, X1: 1.5, Y1: 1}},
		{{Op: "crop", X0: 0, Y0: 0, X1: 0.001, Y1: 1}},
		{{Op: "blur"}},
	} {
		if _, err := planImageEdit(400, 300, 1, ops); err == nil {
			t.Fatalf("angenommen: %+v", ops)
		}
	}
	many := make([]imageOp, maxImageOps+1)
	for i := range many {
		many[i] = rot(90)
	}
	if _, err := planImageEdit(400, 300, 1, many); err == nil {
		t.Fatal("zu viele Schritte")
	}
}

func TestLosslessJPEGPlan(t *testing.T) {
	plan := func(w, h, o int, ops ...imageOp) imagePlan {
		p, err := planImageEdit(w, h, o, ops)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	// 640 x 480, Blöcke 16 x 16: alles teilbar.
	steps, err := losslessJPEG(plan(640, 480, 1, rot(90)), 16, 16)
	if err != nil || len(steps) != 1 || steps[0].transform != 6 {
		t.Fatalf("drehen: %+v %v", steps, err)
	}
	if got := strings.Join(jpegtranArgs(steps[0]), " "); got != "-copy all -perfect -rotate 90" {
		t.Fatalf("args: %s", got)
	}
	// Zuschnitt ab 32, 48: an Blockgrenzen.
	steps, err = losslessJPEG(plan(640, 480, 1, imageOp{Op: "crop", X0: 0.05, Y0: 0.1, X1: 0.5, Y1: 0.5}), 16, 16)
	if err != nil || len(steps) != 1 || steps[0].crop != image.Rect(32, 48, 320, 240) {
		t.Fatalf("zuschneiden: %+v %v", steps, err)
	}
	if got := strings.Join(jpegtranArgs(steps[0]), " "); got != "-copy all -perfect -crop 288x192+32+48" {
		t.Fatalf("args: %s", got)
	}
	// Nicht an der Blockgrenze: neu kodieren.
	if _, err := losslessJPEG(plan(640, 480, 1, imageOp{Op: "crop", X0: 0.01, Y0: 0, X1: 1, Y1: 1}), 16, 16); err == nil {
		t.Fatal("Zuschnitt ab 6 verlustfrei?")
	}
	// Größe ändern ist nie verlustfrei.
	if _, err := losslessJPEG(plan(640, 480, 1, imageOp{Op: "resize", W: 320, H: 240}), 16, 16); err == nil {
		t.Fatal("skalieren verlustfrei?")
	}
	// 90 Grad braucht eine Höhe in ganzen Blöcken: 470 nicht, 640 x 470 also nicht.
	if _, err := losslessJPEG(plan(640, 470, 1, rot(90)), 16, 16); err == nil {
		t.Fatal("Höhe 470 verlustfrei gedreht?")
	}
	// Aber 270 Grad braucht nur die Breite.
	if steps, err := losslessJPEG(plan(640, 470, 1, rot(-90)), 16, 16); err != nil || steps[0].transform != 8 {
		t.Fatalf("270 Grad: %+v %v", steps, err)
	}
	// Höhe 470, unten abgeschnitten auf 464, dann gedreht: erst zuschneiden, dann drehen.
	steps, err = losslessJPEG(plan(640, 470, 1, imageOp{Op: "crop", X0: 0, Y0: 0, X1: 1, Y1: 464.0 / 470}, rot(90)), 16, 16)
	if err != nil || len(steps) != 2 || steps[0].crop != image.Rect(0, 0, 640, 464) || steps[1].transform != 6 {
		t.Fatalf("zuschneiden vor dem Drehen: %+v %v", steps, err)
	}
	// EXIF 6 und wieder zurückgedreht: nichts zu tun.
	if steps, err := losslessJPEG(plan(640, 480, 6, rot(-90)), 16, 16); err != nil || len(steps) != 0 {
		t.Fatalf("zurückgedreht: %+v %v", steps, err)
	}
	// EXIF 6 ohne Drehung durch den Benutzer, nur zuschneiden: die Lage 6 wird angewendet.
	if steps, err := losslessJPEG(plan(640, 480, 6, imageOp{Op: "crop", X0: 0, Y0: 0, X1: 1, Y1: 0.5}), 16, 16); err != nil || steps[0].transform != 6 {
		t.Fatalf("EXIF 6 zuschneiden: %+v %v", steps, err)
	}
}

func TestJPEGMCU(t *testing.T) {
	data := makeJPEG(t, quadrants(64, 32), 1, false)
	if w, h := jpegMCU(bytes.NewReader(data)); w != 16 || h != 16 {
		t.Fatalf("farbig: %dx%d", w, h)
	}
	data = makeJPEG(t, quadrants(64, 32), 1, true)
	if w, h := jpegMCU(bytes.NewReader(data)); w != 8 || h != 8 {
		t.Fatalf("grau: %dx%d", w, h)
	}
}

// TestImageEditReencodeEXIF: ohne jpegtran wird neu kodiert; Fotos mit Ausrichtung 6 und 8
// landen so, wie der Benutzer sie gedreht gesehen hat, mit Ausrichtung 1, angepasster Größe im
// EXIF und erhaltenem Farbprofil.
func TestImageEditReencodeEXIF(t *testing.T) {
	for _, o := range []int{1, 3, 6, 8} {
		t.Run(strconv.Itoa(o), func(t *testing.T) {
			e, a := imageEnv(t)
			e.upload(e.anna, a.ID, "", "foto.jpg", string(makeJPEG(t, quadrants(64, 32), o, false)))
			var info imageInfo
			e.do(e.anna, "GET", fmt.Sprintf("/image/info?area=%d&path=foto.jpg", a.ID), nil).json(t, &info)
			if info.Width != 64 || info.Height != 32 || info.Orientation != o || info.Lossless || info.Format != "jpeg" || !info.Replace {
				t.Fatalf("info: %+v", info)
			}
			r := editImage(e, a, "foto.jpg", "", rot(90))
			if r.code != 200 {
				t.Fatalf("edit: %d %s", r.code, r.body)
			}
			var res imageEditResult
			r.json(t, &res)
			if res.Path != "foto (bearbeitet).jpg" || res.Width != 32 || res.Height != 64 || res.Lossless {
				t.Fatalf("result: %+v", res)
			}
			img, data := decodeArea(t, e, a, res.Path)
			// Nach rechts gedreht: links unten kommt nach links oben.
			checkQuadrants(t, img, qBlue, qRed, qWhite, qGreen)
			ex := readJPEGExif(bytes.NewReader(data))
			if ex.Orientation != 1 {
				t.Fatalf("Ausrichtung %d", ex.Orientation)
			}
			if !bytes.Contains(data, []byte("not a real profile")) {
				t.Fatal("Farbprofil verloren")
			}
			if !bytes.Contains(data, binary.LittleEndian.AppendUint32([]byte{0x02, 0xA0, 4, 0, 1, 0, 0, 0}, 32)) {
				t.Fatal("Breite im EXIF nicht angepasst")
			}
		})
	}
}

// TestImageEditLosslessFake: mit (nachgebautem) jpegtran wählt der Server den verlustfreien Weg,
// ruft es mit den passenden Argumenten und setzt danach die Ausrichtung auf 1.
func TestImageEditLosslessFake(t *testing.T) {
	e, a := imageEnv(t)
	fake := withFakeJpegtran(e)
	e.upload(e.anna, a.ID, "", "foto.jpg", string(makeJPEG(t, quadrants(64, 32), 6, false)))
	// Gespeichert sind 32 x 64 Pixel (Ausrichtung 6); nach rechts gedreht: insgesamt 180 Grad.
	r := editImage(e, a, "foto.jpg", "", rot(90))
	var res imageEditResult
	r.json(t, &res)
	if r.code != 200 || !res.Lossless || res.Width != 32 || res.Height != 64 {
		t.Fatalf("edit: %d %s", r.code, r.body)
	}
	if got := fake.all(); got != "-copy all -perfect -rotate 180" {
		t.Fatalf("Aufrufe: %s", got)
	}
	img, data := decodeArea(t, e, a, res.Path)
	checkQuadrants(t, img, qBlue, qRed, qWhite, qGreen)
	if readJPEGExif(bytes.NewReader(data)).Orientation != 1 {
		t.Fatal("Ausrichtung nicht zurückgesetzt")
	}

	// Rechte Hälfte des Angezeigten, danach nach links gedreht: Ausrichtung 6 und die Drehung
	// heben sich auf, die rechte Hälfte ist die obere des Rohbildes (32 x 64), also ein Aufruf.
	fake.calls = nil
	r = editImage(e, a, "foto.jpg", "", imageOp{Op: "crop", X0: 0.5, Y0: 0, X1: 1, Y1: 1}, rot(-90))
	r.json(t, &res)
	if r.code != 200 || !res.Lossless || res.Width != 32 || res.Height != 32 {
		t.Fatalf("zuschneiden: %d %s", r.code, r.body)
	}
	if got := fake.all(); got != "-copy all -perfect -crop 32x32+0+0" {
		t.Fatalf("Aufrufe: %s", got)
	}
	img, _ = decodeArea(t, e, a, res.Path)
	// Rechte Hälfte (grün oben, weiß unten) nach links gedreht: grün links, weiß rechts.
	if !near(img.At(8, 16), qGreen) || !near(img.At(24, 16), qWhite) {
		t.Fatalf("Zuschnitt falsch: %v %v", img.At(8, 16), img.At(24, 16))
	}

	// Zuschnitt nicht an der Blockgrenze: neu kodiert, jpegtran gar nicht gerufen.
	fake.calls = nil
	r = editImage(e, a, "foto.jpg", "", imageOp{Op: "crop", X0: 0.1, Y0: 0.1, X1: 1, Y1: 1})
	r.json(t, &res)
	if r.code != 200 || res.Lossless || fake.all() != "" {
		t.Fatalf("unausgerichtet: %d %s %q", r.code, r.body, fake.all())
	}

	// Scheitert jpegtran, wird neu kodiert statt abzubrechen.
	fake.fail = true
	r = editImage(e, a, "foto.jpg", "", rot(180))
	r.json(t, &res)
	if r.code != 200 || res.Lossless {
		t.Fatalf("Rückfall: %d %s", r.code, r.body)
	}
	img, _ = decodeArea(t, e, a, res.Path)
	// Angezeigt (64 x 32) um 180 Grad: unten rechts nach oben links.
	checkQuadrants(t, img, qWhite, qBlue, qGreen, qRed)

	// Probelauf sagt dasselbe voraus, ohne etwas zu schreiben.
	fake.fail = false
	b := editBody{Area: a.ID, Path: "foto.jpg", Ops: []imageOp{rot(90)}, DryRun: true}
	r = e.do(e.anna, "POST", "/image/edit", b)
	res = imageEditResult{}
	r.json(t, &res)
	if r.code != 200 || !res.Lossless || res.Path != "" || res.Width != 32 {
		t.Fatalf("dry run: %d %s", r.code, r.body)
	}
}

func TestImageEditResizeAndQuality(t *testing.T) {
	e, a := imageEnv(t)
	e.upload(e.anna, a.ID, "", "foto.jpg", string(makeJPEG(t, quadrants(200, 100), 1, false)))
	r := editImage(e, a, "foto.jpg", "", imageOp{Op: "resize", W: 100, H: 50})
	var res imageEditResult
	r.json(t, &res)
	if r.code != 200 || res.Width != 100 || res.Height != 50 {
		t.Fatalf("resize: %d %s", r.code, r.body)
	}
	img, _ := decodeArea(t, e, a, res.Path)
	if img.Bounds().Dx() != 100 || img.Bounds().Dy() != 50 {
		t.Fatalf("Größe %v", img.Bounds())
	}
	checkQuadrants(t, img, qRed, qGreen, qBlue, qWhite)
	// Größe über 200 Prozent und Qualität außerhalb der Grenzen.
	if r := editImage(e, a, "foto.jpg", "", imageOp{Op: "resize", W: 500, H: 250}); r.code != 400 {
		t.Fatalf("zu groß: %d", r.code)
	}
	b := editBody{Area: a.ID, Path: "foto.jpg", Ops: []imageOp{rot(90)}, Quality: 20}
	if r := e.do(e.anna, "POST", "/image/edit", b); r.code != 400 {
		t.Fatalf("Qualität 20: %d", r.code)
	}
	// Eigener Name, Endung wird ergänzt.
	b = editBody{Area: a.ID, Path: "foto.jpg", Ops: []imageOp{rot(90)}, Quality: 75}
	b.Target.Name = "Klein"
	r = e.do(e.anna, "POST", "/image/edit", b)
	r.json(t, &res)
	if res.Path != "Klein.jpg" {
		t.Fatalf("Name: %s", r.body)
	}
	b.Target.Name = "a/b"
	if r := e.do(e.anna, "POST", "/image/edit", b); r.code != 400 {
		t.Fatalf("Name mit Schrägstrich: %d", r.code)
	}
}

// pngWithText kodiert ein Bild als PNG und fügt einen tEXt-Chunk hinter IHDR ein.
func pngWithText(t *testing.T, img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	body := []byte("tEXtComment\x00Hallo Welt")
	chunk := binary.BigEndian.AppendUint32(nil, uint32(len(body)-4))
	chunk = append(chunk, body...)
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(body))
	out := append([]byte{}, data[:33]...)
	out = append(out, chunk...)
	return append(out, data[33:]...)
}

func TestImageEditPNGLosslessRoundTrip(t *testing.T) {
	e, a := imageEnv(t)
	src := image.NewNRGBA(image.Rect(0, 0, 5, 3))
	for i := range src.Pix {
		src.Pix[i] = byte(i * 7)
	}
	e.upload(e.anna, a.ID, "", "bild.png", string(pngWithText(t, src)))
	r := editImage(e, a, "bild.png", "", rot(90), rot(90), rot(90), rot(90), imageOp{Op: "flip", Axis: "v"}, imageOp{Op: "flip", Axis: "v"})
	var res imageEditResult
	r.json(t, &res)
	if r.code != 200 || res.Path != "bild (bearbeitet).png" || res.Format != "png" {
		t.Fatalf("edit: %d %s", r.code, r.body)
	}
	img, data := decodeArea(t, e, a, res.Path)
	got, ok := img.(*image.NRGBA)
	if !ok || !bytes.Equal(got.Pix, src.Pix) {
		t.Fatalf("Pixel verändert: %T", img)
	}
	if !bytes.Contains(data, []byte("Hallo Welt")) {
		t.Fatal("Text verloren")
	}
	// Einmal gedreht: Pixel genau an der neuen Stelle.
	r = editImage(e, a, "bild.png", "replace", rot(90))
	r.json(t, &res)
	if r.code != 200 || res.Path != "bild.png" {
		t.Fatalf("replace: %d %s", r.code, r.body)
	}
	img, _ = decodeArea(t, e, a, "bild.png")
	n := img.(*image.NRGBA)
	if n.Bounds().Dx() != 3 || n.Bounds().Dy() != 5 || n.NRGBAAt(2, 0) != src.NRGBAAt(0, 0) || n.NRGBAAt(0, 4) != src.NRGBAAt(4, 2) {
		t.Fatalf("gedreht: %v", n.Bounds())
	}
}

func TestImageEditFormats(t *testing.T) {
	e, a := imageEnv(t)
	var buf bytes.Buffer
	gif.Encode(&buf, quadrants(20, 10), nil)
	e.upload(e.anna, a.ID, "", "bild.gif", buf.String())
	r := editImage(e, a, "bild.gif", "", rot(90))
	var res imageEditResult
	r.json(t, &res)
	if r.code != 200 || res.Path != "bild (bearbeitet).png" || res.Format != "png" {
		t.Fatalf("gif: %d %s", r.code, r.body)
	}
	if r := editImage(e, a, "bild.gif", "replace", rot(90)); r.code != 400 || r.errCode() != "image_replace_format" {
		t.Fatalf("gif ersetzen: %d %s", r.code, r.body)
	}
	// Animiert: nicht bearbeitbar.
	pal := []color.Color{color.Black, color.White}
	anim := &gif.GIF{Image: []*image.Paletted{image.NewPaletted(image.Rect(0, 0, 4, 4), pal), image.NewPaletted(image.Rect(0, 0, 4, 4), pal)}, Delay: []int{10, 10}}
	buf.Reset()
	gif.EncodeAll(&buf, anim)
	e.upload(e.anna, a.ID, "", "anim.gif", buf.String())
	if r := editImage(e, a, "anim.gif", "", rot(90)); r.code != 415 || r.errCode() != "image_animated" {
		t.Fatalf("animiert: %d %s", r.code, r.body)
	}
	// Keine Bilddatei.
	e.upload(e.anna, a.ID, "", "text.jpg", "kein bild")
	if r := editImage(e, a, "text.jpg", "", rot(90)); r.code != 415 {
		t.Fatalf("kaputt: %d", r.code)
	}
	e.upload(e.anna, a.ID, "", "notiz.txt", "hallo")
	if r := editImage(e, a, "notiz.txt", "", rot(90)); r.code != 415 {
		t.Fatalf("txt: %d", r.code)
	}
	var tools map[string]bool
	e.do(e.anna, "GET", "/image/tools", nil).json(t, &tools)
	if tools["jpegtran"] {
		t.Fatal("jpegtran gemeldet")
	}
}

func TestImageEditRightsAndReplace(t *testing.T) {
	e, a := imageEnv(t)
	e.do(e.anna, "POST", "/mkdir", map[string]any{"area": a.ID, "path": "", "name": "Fotos"})
	e.upload(e.anna, a.ID, "Fotos", "foto.jpg", string(makeJPEG(t, quadrants(64, 32), 1, false)))
	before := readArea(t, e, a, "Fotos/foto.jpg")
	if _, err := e.db.Exec(`INSERT INTO documents(area_id, path, status, ocr_state, added_at, checksum) VALUES(?, 'Fotos/foto.jpg', 'filed', 'none', 1, 'alt')`, a.ID); err != nil {
		t.Fatal(err)
	}
	// Ben: fremd, also nicht gefunden.
	b := editBody{Area: a.ID, Path: "Fotos/foto.jpg", Ops: []imageOp{rot(90)}}
	if r := e.do(e.ben, "POST", "/image/edit", b); r.code != 404 {
		t.Fatalf("fremd: %d", r.code)
	}
	// Mit Leserecht: Probelauf ja, speichern nein.
	if err := e.m.access.Set(context.Background(), a.ID, "Fotos", PrincipalUser, e.ben.ID, Read); err != nil {
		t.Fatal(err)
	}
	if r := e.do(e.ben, "POST", "/image/edit", b); r.code != 403 {
		t.Fatalf("lesend neu: %d", r.code)
	}
	b.Target.Mode = "replace"
	if r := e.do(e.ben, "POST", "/image/edit", b); r.code != 403 {
		t.Fatalf("lesend ersetzen: %d", r.code)
	}
	b.DryRun = true
	if r := e.do(e.ben, "POST", "/image/edit", b); r.code != 200 {
		t.Fatalf("lesend Probelauf: %d %s", r.code, r.body)
	}
	// Anna ersetzt: Pfad, Recht und Dokument bleiben, Prüfsumme neu, alte Fassung im Papierkorb.
	r := editImage(e, a, "Fotos/foto.jpg", "replace", rot(90))
	var res imageEditResult
	r.json(t, &res)
	if r.code != 200 || res.Path != "Fotos/foto.jpg" {
		t.Fatalf("replace: %d %s", r.code, r.body)
	}
	img, _ := decodeArea(t, e, a, "Fotos/foto.jpg")
	if img.Bounds().Dx() != 32 {
		t.Fatalf("nicht ersetzt: %v", img.Bounds())
	}
	var sum string
	e.db.QueryRow("SELECT checksum FROM documents WHERE path = 'Fotos/foto.jpg'").Scan(&sum)
	if sum == "alt" || sum == "" {
		t.Fatalf("Prüfsumme: %q", sum)
	}
	if r := e.do(e.ben, "GET", fmt.Sprintf("/info?area=%d&path=Fotos/foto.jpg", a.ID), nil); r.code != 200 {
		t.Fatalf("Recht verloren: %d", r.code)
	}
	var items []trashItem
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", a.ID), nil).json(t, &items)
	if len(items) != 1 || items[0].OrigPath != "Fotos/foto.jpg" {
		t.Fatalf("Papierkorb: %+v", items)
	}
	trashed, err := os.ReadFile(filepath.Join(e.m.areas.AbsRoot(a), internalDir, "trash", trashName(t, e, items[0].ID)))
	if err != nil || string(trashed) != before {
		t.Fatalf("Kopie im Papierkorb: %v", err)
	}
	// Ungültige Modi.
	b = editBody{Area: a.ID, Path: "Fotos/foto.jpg", Ops: []imageOp{rot(90)}}
	b.Target.Mode = "kaputt"
	if r := e.do(e.anna, "POST", "/image/edit", b); r.code != 400 {
		t.Fatalf("mode: %d", r.code)
	}
}

func trashName(t *testing.T, e *env, id int64) string {
	var n string
	if err := e.db.QueryRow("SELECT trash_name FROM trash WHERE id = ?", id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestImageEditSymlink(t *testing.T) {
	e, a := imageEnv(t)
	e.upload(e.anna, a.ID, "", "foto.jpg", string(makeJPEG(t, quadrants(16, 16), 1, false)))
	root := e.m.areas.AbsRoot(a)
	if err := os.Symlink(filepath.Join(root, "foto.jpg"), filepath.Join(root, "link.jpg")); err != nil {
		t.Skip(err)
	}
	if r := editImage(e, a, "link.jpg", "", rot(90)); r.code == 200 {
		t.Fatal("Symlink als Quelle angenommen")
	}
}

// TestImageEditRealJpegtran prüft den verlustfreien Weg gegen das echte Programm, wenn es
// installiert ist: Ausrichtungen 6 und 8, Drehen, Zuschneiden an Blockgrenzen, Rand nicht
// teilbar (dann neu kodiert).
func TestImageEditRealJpegtran(t *testing.T) {
	p, err := exec.LookPath("jpegtran")
	if err != nil || !toolsSupported() {
		t.Skip("jpegtran nicht installiert")
	}
	for _, o := range []int{1, 6, 8} {
		t.Run(strconv.Itoa(o), func(t *testing.T) {
			e, a := imageEnv(t)
			e.m.jpegtranPath = p
			e.upload(e.anna, a.ID, "", "foto.jpg", string(makeJPEG(t, quadrants(64, 32), o, false)))
			r := editImage(e, a, "foto.jpg", "", rot(90))
			var res imageEditResult
			r.json(t, &res)
			if r.code != 200 || !res.Lossless || res.Width != 32 || res.Height != 64 {
				t.Fatalf("drehen: %d %s", r.code, r.body)
			}
			img, data := decodeArea(t, e, a, res.Path)
			checkQuadrants(t, img, qBlue, qRed, qWhite, qGreen)
			if o := readJPEGExif(bytes.NewReader(data)).Orientation; o != 1 || !bytes.Contains(data, []byte("not a real profile")) {
				t.Fatalf("EXIF %d oder Farbprofil %v", o, bytes.Contains(data, []byte("not a real profile")))
			}
			// Rechte Hälfte (ab 32): verlustfrei; danach nach links gedreht.
			r = editImage(e, a, "foto.jpg", "", imageOp{Op: "crop", X0: 0.5, Y0: 0, X1: 1, Y1: 1}, rot(-90))
			r.json(t, &res)
			if r.code != 200 || !res.Lossless || res.Width != 32 || res.Height != 32 {
				t.Fatalf("zuschneiden: %d %s", r.code, r.body)
			}
			img, _ = decodeArea(t, e, a, res.Path)
			// Rechte Hälfte (grün oben, weiß unten) nach links gedreht: grün links, weiß rechts.
			if !near(img.At(8, 16), qGreen) || !near(img.At(24, 16), qWhite) {
				t.Fatalf("Zuschnitt: %v %v", img.At(8, 16), img.At(24, 16))
			}
		})
	}
	// Rand nicht in ganzen Blöcken: 70 x 40 nach rechts drehen geht nicht verlustfrei.
	e, a := imageEnv(t)
	e.m.jpegtranPath = p
	e.upload(e.anna, a.ID, "", "rand.jpg", string(makeJPEG(t, quadrants(70, 40), 1, false)))
	r := editImage(e, a, "rand.jpg", "", rot(90))
	var res imageEditResult
	r.json(t, &res)
	if r.code != 200 || res.Lossless || res.Width != 40 || res.Height != 70 {
		t.Fatalf("Rand: %d %s", r.code, r.body)
	}
	img, _ := decodeArea(t, e, a, res.Path)
	checkQuadrants(t, img, qBlue, qRed, qWhite, qGreen)
}
