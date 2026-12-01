package music

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/image/draw"
)

// Cover wie in FerrumKix: beim Schreiben auf die eingestellte Kantenlänge gebracht (das
// Seitenverhältnis bleibt, ein kleineres Bild wird nie vergrößert) und als JPEG mit der
// eingestellten Güte gespeichert. Dazu Bilder, die aus einem anderen Browser-Tab auf das Cover
// gezogen oder als Adresse eingefügt werden: der Server holt sie, nie der Browser.

// fitSize ist die Größe eines Bilds w x h nach dem Einpassen in edge x edge (nie größer).
func fitSize(w, h, edge int) (int, int) {
	if w <= 0 || h <= 0 || edge <= 0 {
		return w, h
	}
	scale := math.Min(1, math.Min(float64(edge)/float64(w), float64(edge)/float64(h)))
	return max(1, int(math.Round(float64(w)*scale))), max(1, int(math.Round(float64(h)*scale)))
}

// scaleCoverData verkleinert ein Bild auf edge und kodiert es als JPEG mit quality.
func scaleCoverData(data []byte, edge, quality int) ([]byte, int, int, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, apiError{http.StatusBadRequest, "invalid_image"}
	}
	b := img.Bounds()
	w, h := fitSize(b.Dx(), b.Dy(), edge)
	if w != b.Dx() || h != b.Dy() {
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
		img = dst
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: clampInt(quality, 1, 100)}); err != nil {
		return nil, 0, 0, err
	}
	return out.Bytes(), w, h, nil
}

// scaledCover legt zu einer Marke die verkleinerte Fassung daneben (einmal je Größe und Güte).
func (m *Module) scaledCover(c coverToken, edge, quality int) (coverToken, error) {
	file := strings.TrimSuffix(c.file, filepath.Ext(c.file)) + fmt.Sprintf("-%d-%d.jpg", edge, quality)
	if data, err := os.ReadFile(file); err == nil {
		w, h := imageSize(data)
		return coverToken{user: c.user, file: file, mime: "image/jpeg", w: w, h: h, size: len(data), at: c.at}, nil
	}
	src, err := os.ReadFile(c.file)
	if err != nil {
		return coverToken{}, apiError{http.StatusBadRequest, "cover_expired"}
	}
	data, w, h, err := scaleCoverData(src, edge, quality)
	if err != nil {
		return coverToken{}, err
	}
	if err := writeAtomic(file, data); err != nil {
		return coverToken{}, err
	}
	return coverToken{user: c.user, file: file, mime: "image/jpeg", w: w, h: h, size: len(data), at: c.at}, nil
}

// handleTagCoverURL holt ein Bild von einer Adresse {url} (aus einem anderen Tab gezogen oder
// eingefügt): nur http und https, nur öffentliche Adressen (netguard, auch nach
// Weiterleitungen), höchstens 10 MB, Typ nach den Bytes (JPEG, PNG, GIF, WebP, BMP; nie SVG).
func (m *Module) handleTagCoverURL(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := readJSON(w, r, &req, 8192); err != nil {
		m.fail(w, err)
		return
	}
	target, err := url.Parse(strings.TrimSpace(req.URL))
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" || target.User != nil || len(req.URL) > 4096 {
		m.fail(w, apiError{http.StatusBadRequest, "invalid_url"})
		return
	}
	data, err := m.fetchImage(r.Context(), target.String())
	if err != nil {
		m.fail(w, err)
		return
	}
	tok, c, err := m.storeCover(userOf(r), data)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, coverJSON(tok, c))
}

// fetchImage lädt ein Bild über netGet und prüft den Inhalt (nicht den angegebenen Typ).
func (m *Module) fetchImage(ctx context.Context, target string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	data, err := m.netGet(ctx, target, "image/*", maxCoverBytes)
	if err != nil {
		if err == errNotFound {
			return nil, apiError{http.StatusBadGateway, "remote_failed"}
		}
		return nil, err
	}
	if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
		return nil, apiError{http.StatusBadRequest, "invalid_image"}
	}
	return data, nil
}

// coverOriginal liefert das Cover eines Albums so, wie es vorliegt (eingebettet oder als
// Bild im Ordner), zum Speichern ("Cover speichern unter" in FerrumKix).
func (m *Module) coverOriginal(ctx context.Context, r *http.Request, ref coverRef) ([]byte, string, error) {
	u := userOf(r)
	if !ref.embedded {
		_, data, err := m.lib.ReadFileAs(ctx, u, ref.area, ref.path, maxCoverBytes)
		if err != nil {
			return nil, "", err
		}
		return data, strings.ToLower(filepath.Ext(ref.path)), nil
	}
	f, _, _, err := m.lib.OpenMedia(ctx, u, ref.area, ref.path)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	data, ext, err := m.cover(ctx, f)
	if err != nil {
		return nil, "", errNotFound
	}
	return data, ext, nil
}
