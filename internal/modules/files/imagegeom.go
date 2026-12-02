package files

import (
	"errors"
	"image"
	"math"
)

// Geometrie der Bildbearbeitung: drehen, spiegeln, zuschneiden und skalieren als reine Rechnung,
// ohne ein Bild anzufassen. Die Oberfläche schickt die Schritte in der Reihenfolge, in der sie
// angewendet wurden; planImageEdit fasst sie zu einer festen Form zusammen:
//
//	Ergebnis = Skalieren(Zuschneiden(Lage(Rohbild)))
//
// Lage ist eine der acht Drehungen und Spiegelungen (die Gruppe der EXIF-Ausrichtungen), der
// Zuschnitt liegt in den Koordinaten des gedrehten Bildes, die Größe ist die des Ergebnisses.
// So lässt sich eine JPEG oft verlustfrei mit jpegtran bearbeiten (Lage und Zuschnitt), und
// sonst wird genau einmal dekodiert, umgerechnet und kodiert.

// dmat ist eine Drehung oder Spiegelung als 2x2-Matrix auf Koordinaten um die Bildmitte, y nach
// unten: x' = a*x + b*y, y' = c*x + d*y.
type dmat struct{ a, b, c, d int }

var identityMat = dmat{1, 0, 0, 1}

// orientMats sind die Matrizen der EXIF-Ausrichtungen 1 bis 8: sie bilden das gespeicherte Bild
// auf das angezeigte ab (wie orient in thumb.go). Dieselben Nummern benennen die Umformungen von
// jpegtran (siehe jpegtranTransform).
var orientMats = [9]dmat{
	{},
	{1, 0, 0, 1},   // 1 unverändert
	{-1, 0, 0, 1},  // 2 waagrecht gespiegelt
	{-1, 0, 0, -1}, // 3 180 Grad
	{1, 0, 0, -1},  // 4 senkrecht gespiegelt
	{0, 1, 1, 0},   // 5 an der Hauptdiagonale gespiegelt
	{0, -1, 1, 0},  // 6 90 Grad im Uhrzeigersinn
	{0, -1, -1, 0}, // 7 an der Nebendiagonale gespiegelt
	{0, 1, -1, 0},  // 8 90 Grad gegen den Uhrzeigersinn
}

func orientMat(o int) dmat {
	if o < 1 || o > 8 {
		return identityMat
	}
	return orientMats[o]
}

// orientOf ist die Nummer (1 bis 8) einer Matrix.
func (m dmat) orientOf() int {
	for i := 1; i <= 8; i++ {
		if orientMats[i] == m {
			return i
		}
	}
	return 1
}

// then ist erst m, danach e.
func (m dmat) then(e dmat) dmat {
	return dmat{
		e.a*m.a + e.b*m.c, e.a*m.b + e.b*m.d,
		e.c*m.a + e.d*m.c, e.c*m.b + e.d*m.d,
	}
}

// inverse: die Matrizen sind orthogonal, die Umkehrung ist die Transponierte.
func (m dmat) inverse() dmat { return dmat{m.a, m.c, m.b, m.d} }

// swaps sagt, ob Breite und Höhe tauschen.
func (m dmat) swaps() bool { return m.a == 0 }

// size ist die Größe des Ergebnisses für ein Bild w x h.
func (m dmat) size(w, h int) (int, int) {
	if m.swaps() {
		return h, w
	}
	return w, h
}

// mapRect bildet ein Rechteck (Kanten als Zahlen, 0 bis w bzw. h) eines Bildes w x h ab.
func (m dmat) mapRect(r frect, w, h int) frect {
	nw, nh := m.size(w, h)
	pt := func(x, y float64) (float64, float64) {
		cx, cy := x-float64(w)/2, y-float64(h)/2
		return float64(m.a)*cx + float64(m.b)*cy + float64(nw)/2, float64(m.c)*cx + float64(m.d)*cy + float64(nh)/2
	}
	x0, y0 := pt(r.x0, r.y0)
	x1, y1 := pt(r.x1, r.y1)
	return frect{math.Min(x0, x1), math.Min(y0, y1), math.Max(x0, x1), math.Max(y0, y1)}
}

type frect struct{ x0, y0, x1, y1 float64 }

func (r frect) w() float64 { return r.x1 - r.x0 }
func (r frect) h() float64 { return r.y1 - r.y0 }

// imageOp ist ein Schritt aus der Oberfläche.
type imageOp struct {
	Op   string  `json:"op"`             // rotate, flip, crop, resize
	Deg  int     `json:"deg,omitempty"`  // rotate: 90, -90, 180, 270, -270
	Axis string  `json:"axis,omitempty"` // flip: h (waagrecht, links und rechts tauschen) oder v
	X0   float64 `json:"x0,omitempty"`   // crop: Anteile des Bildes, wie es gerade angezeigt wird
	Y0   float64 `json:"y0,omitempty"`
	X1   float64 `json:"x1,omitempty"`
	Y1   float64 `json:"y1,omitempty"`
	W    int     `json:"w,omitempty"` // resize: neue Größe in Pixeln
	H    int     `json:"h,omitempty"`
}

// Grenzen der Bearbeitung.
const (
	maxImageOps   = 50
	maxImageEdge  = 30000
	maxImageScale = 2 // höchstens doppelte Größe (200 Prozent)
)

var errImageOps = apiError{400, "invalid_image_ops"}

// imagePlan ist die zusammengefasste Bearbeitung eines Bildes, dessen gespeicherte Pixel rawW x
// rawH groß sind. lay bildet sie auf die Lage des Ergebnisses ab (EXIF-Ausrichtung schon
// enthalten), crop liegt in diesen Koordinaten, outW x outH ist die Größe des Ergebnisses.
type imagePlan struct {
	rawW, rawH int
	lay        dmat
	crop       image.Rectangle
	outW, outH int
}

// resize sagt, ob das Ergebnis skaliert werden muss.
func (p imagePlan) resize() bool {
	return p.outW != p.crop.Dx() || p.outH != p.crop.Dy()
}

// fullCrop sagt, ob der Zuschnitt das ganze gedrehte Bild umfasst.
func (p imagePlan) fullCrop() bool {
	w, h := p.lay.size(p.rawW, p.rawH)
	return p.crop == image.Rect(0, 0, w, h)
}

// planImageEdit fasst die Schritte zusammen. orientation ist die EXIF-Ausrichtung der Datei
// (1 ohne EXIF): die Oberfläche sieht das Bild so, wie es angezeigt wird.
func planImageEdit(rawW, rawH, orientation int, ops []imageOp) (imagePlan, error) {
	if rawW < 1 || rawH < 1 {
		return imagePlan{}, errImageOps
	}
	if len(ops) == 0 || len(ops) > maxImageOps {
		return imagePlan{}, errImageOps
	}
	lay := orientMat(orientation)
	fw, fh := lay.size(rawW, rawH)
	r := frect{0, 0, float64(fw), float64(fh)}
	// size ist die ausdrücklich gesetzte Größe nach einem Skalieren (0: Größe des Zuschnitts).
	sw, sh := 0, 0
	cur := func() (int, int) {
		if sw > 0 {
			return sw, sh
		}
		return int(math.Round(r.w())), int(math.Round(r.h()))
	}
	for _, op := range ops {
		switch op.Op {
		case "rotate", "flip":
			var e dmat
			switch {
			case op.Op == "rotate" && (op.Deg == 90 || op.Deg == -270):
				e = orientMats[6]
			case op.Op == "rotate" && (op.Deg == -90 || op.Deg == 270):
				e = orientMats[8]
			case op.Op == "rotate" && (op.Deg == 180 || op.Deg == -180):
				e = orientMats[3]
			case op.Op == "flip" && op.Axis == "h":
				e = orientMats[2]
			case op.Op == "flip" && op.Axis == "v":
				e = orientMats[4]
			default:
				return imagePlan{}, errImageOps
			}
			r = e.mapRect(r, fw, fh)
			fw, fh = e.size(fw, fh)
			if e.swaps() {
				sw, sh = sh, sw
			}
			lay = lay.then(e)
		case "crop":
			if !fraction(op.X0) || !fraction(op.Y0) || !fraction(op.X1) || !fraction(op.Y1) || op.X1 <= op.X0 || op.Y1 <= op.Y0 {
				return imagePlan{}, errImageOps
			}
			cw, ch := cur()
			px0, px1 := math.Round(op.X0*float64(cw)), math.Round(op.X1*float64(cw))
			py0, py1 := math.Round(op.Y0*float64(ch)), math.Round(op.Y1*float64(ch))
			if px1-px0 < 1 || py1-py0 < 1 {
				return imagePlan{}, errImageOps
			}
			// Pixel des sichtbaren Bildes zurück auf den Zuschnitt im gedrehten Rohbild.
			sx, sy := r.w()/float64(cw), r.h()/float64(ch)
			r = frect{r.x0 + px0*sx, r.y0 + py0*sy, r.x0 + px1*sx, r.y0 + py1*sy}
			if sw > 0 {
				sw, sh = int(px1-px0), int(py1-py0)
			}
		case "resize":
			cw, ch := cur()
			if op.W < 1 || op.H < 1 || op.W > maxImageEdge || op.H > maxImageEdge ||
				op.W > cw*maxImageScale+1 || op.H > ch*maxImageScale+1 {
				return imagePlan{}, errImageOps
			}
			sw, sh = op.W, op.H
		default:
			return imagePlan{}, errImageOps
		}
	}
	crop := image.Rect(clampInt(int(math.Round(r.x0)), 0, fw), clampInt(int(math.Round(r.y0)), 0, fh),
		clampInt(int(math.Round(r.x1)), 0, fw), clampInt(int(math.Round(r.y1)), 0, fh))
	if crop.Dx() < 1 || crop.Dy() < 1 {
		return imagePlan{}, errImageOps
	}
	p := imagePlan{rawW: rawW, rawH: rawH, lay: lay, crop: crop, outW: crop.Dx(), outH: crop.Dy()}
	if sw > 0 {
		p.outW, p.outH = sw, sh
	}
	if int64(p.outW)*int64(p.outH) > maxThumbPixels {
		return imagePlan{}, errImageOps
	}
	return p, nil
}

func fraction(v float64) bool { return !math.IsNaN(v) && v >= 0 && v <= 1 }

func clampInt(v, lo, hi int) int { return max(lo, min(hi, v)) }

// --- Verlustfrei mit jpegtran ---

// jpegStep ist ein Aufruf von jpegtran: entweder eine Umformung (transform 2 bis 8) oder ein
// Zuschnitt in den Koordinaten seiner Eingabe.
type jpegStep struct {
	transform int
	crop      image.Rectangle
}

// errNotLossless: die Bearbeitung geht mit jpegtran nicht ohne Verlust.
var errNotLossless = errors.New("not lossless")

// perfectTransform sagt wie jpegtran -perfect, ob eine Umformung ohne Randblöcke geht, die
// jpegtran nicht umformen kann: Ränder, die nach links oder oben wandern, müssen ganze Blöcke
// (MCU) sein.
func perfectTransform(t, w, h, mw, mh int) bool {
	switch t {
	case 2, 8: // waagrecht spiegeln, 270 Grad
		return w%mw == 0
	case 4, 6: // senkrecht spiegeln, 90 Grad
		return h%mh == 0
	case 3, 7: // 180 Grad, an der Nebendiagonale
		return w%mw == 0 && h%mh == 0
	}
	return true // 1 und 5 (an der Hauptdiagonale) gehen immer
}

// losslessJPEG plant die Aufrufe von jpegtran für eine Bearbeitung ohne Skalieren. mw x mh ist
// die Blockgröße (MCU) des gespeicherten Bildes. Zwei Wege: erst umformen, dann zuschneiden
// (der Zuschnitt muss dann im umgeformten Bild an Blockgrenzen beginnen), oder erst im Rohbild
// zuschneiden und dann umformen. Rechte und untere Kante eines Zuschnitts sind frei.
func losslessJPEG(p imagePlan, mw, mh int) ([]jpegStep, error) {
	if p.resize() || mw < 1 || mh < 1 {
		return nil, errNotLossless
	}
	t := p.lay.orientOf()
	full := p.fullCrop()
	// Erst umformen, dann zuschneiden.
	if perfectTransform(t, p.rawW, p.rawH, mw, mh) {
		tmw, tmh := mw, mh
		if p.lay.swaps() {
			tmw, tmh = mh, mw
		}
		if full || (p.crop.Min.X%tmw == 0 && p.crop.Min.Y%tmh == 0) {
			var steps []jpegStep
			if t != 1 {
				steps = append(steps, jpegStep{transform: t})
			}
			if !full {
				steps = append(steps, jpegStep{crop: p.crop})
			}
			return steps, nil
		}
	}
	// Erst im Rohbild zuschneiden, dann umformen.
	fw, fh := p.lay.size(p.rawW, p.rawH)
	rr := p.lay.inverse().mapRect(frect{float64(p.crop.Min.X), float64(p.crop.Min.Y), float64(p.crop.Max.X), float64(p.crop.Max.Y)}, fw, fh)
	raw := image.Rect(int(math.Round(rr.x0)), int(math.Round(rr.y0)), int(math.Round(rr.x1)), int(math.Round(rr.y1)))
	if raw.Min.X%mw == 0 && raw.Min.Y%mh == 0 && perfectTransform(t, raw.Dx(), raw.Dy(), mw, mh) {
		steps := []jpegStep{{crop: raw}}
		if t != 1 {
			steps = append(steps, jpegStep{transform: t})
		}
		return steps, nil
	}
	return nil, errNotLossless
}
