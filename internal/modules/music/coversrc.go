package music

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	_ "image/gif"
	_ "image/png"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/netguard"
	"github.com/Bitpainter75/FerrumCloud/internal/server"
)

// Neue Cover für den Tag-Editor: hochgeladen, aus der Ablage oder vom Cover Art Archive
// (gefunden über MusicBrainz). Jedes Bild landet zunächst als Marke (token) unter
// cache/music/tagcovers, gehört dem Konto, das es geholt hat, und verfällt nach 24 Stunden.
// Geschrieben wird es erst mit "Anwenden".

const (
	coverTokenTTL   = 24 * time.Hour
	maxCoverPixels  = 50_000_000
	maxThumbBytes   = 2 << 20
	mbSearchLimit   = 15
	netTimeout      = 15 * time.Second
	mbMinInterval   = time.Second
	coverTokenLimit = 50
)

type coverToken struct {
	user int64
	file string
	mime string
	w, h int
	size int
	at   time.Time
}

// imageSize liest die Pixelgröße eines Bilds (0, 0 bei unbekanntem Format).
func imageSize(data []byte) (int, int) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

// normalizeCover nimmt JPEG und PNG unverändert; GIF, WebP und BMP werden zu JPEG, weil nicht
// jedes Format jedes Bild einbetten kann. Rückgabe: Daten, Typ, Breite, Höhe.
func normalizeCover(data []byte) ([]byte, string, int, int, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, "", 0, 0, apiError{http.StatusBadRequest, "invalid_image"}
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxCoverPixels {
		return nil, "", 0, 0, apiError{http.StatusBadRequest, "invalid_image"}
	}
	switch format {
	case "jpeg":
		return data, "image/jpeg", cfg.Width, cfg.Height, nil
	case "png":
		return data, "image/png", cfg.Width, cfg.Height, nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", 0, 0, apiError{http.StatusBadRequest, "invalid_image"}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 92}); err != nil {
		return nil, "", 0, 0, err
	}
	return b.Bytes(), "image/jpeg", cfg.Width, cfg.Height, nil
}

// storeCover legt ein Bild als Marke ab und räumt verfallene Marken weg.
func (m *Module) storeCover(u auth.User, data []byte) (string, coverToken, error) {
	if len(data) > maxCoverBytes {
		return "", coverToken{}, apiError{http.StatusRequestEntityTooLarge, "too_large"}
	}
	data, mime, w, h, err := normalizeCover(data)
	if err != nil {
		return "", coverToken{}, err
	}
	b := make([]byte, 16)
	rand.Read(b)
	tok := hex.EncodeToString(b)
	ext := ".jpg"
	if mime == "image/png" {
		ext = ".png"
	}
	file := filepath.Join(m.cacheDir, "tagcovers", tok+ext)
	if err := writeAtomic(file, data); err != nil {
		return "", coverToken{}, err
	}
	ct := coverToken{user: u.ID, file: file, mime: mime, w: w, h: h, size: len(data), at: m.now()}
	m.coverMu.Lock()
	defer m.coverMu.Unlock()
	mine := 0
	for k, c := range m.covers {
		if m.now().Sub(c.at) > coverTokenTTL {
			os.Remove(c.file)
			delete(m.covers, k)
		} else if c.user == u.ID {
			mine++
		}
	}
	// Höchstens 50 Marken je Konto: die älteste fällt weg.
	for mine >= coverTokenLimit {
		oldest := ""
		for k, c := range m.covers {
			if c.user == u.ID && (oldest == "" || c.at.Before(m.covers[oldest].at)) {
				oldest = k
			}
		}
		os.Remove(m.covers[oldest].file)
		delete(m.covers, oldest)
		mine--
	}
	m.covers[tok] = ct
	return tok, ct, nil
}

// coverByToken liefert eine eigene, gültige Marke.
func (m *Module) coverByToken(u auth.User, tok string) (coverToken, bool) {
	m.coverMu.Lock()
	defer m.coverMu.Unlock()
	c, ok := m.covers[tok]
	if !ok || c.user != u.ID || m.now().Sub(c.at) > coverTokenTTL {
		return coverToken{}, false
	}
	return c, true
}

// coverForReq übersetzt die Cover-Angabe einer Änderung (nil: Cover nicht ersetzen).
func (m *Module) coverForReq(u auth.User, req *coverReq) (*coverToken, error) {
	if req == nil || req.Token == "" {
		return nil, nil
	}
	c, ok := m.coverByToken(u, req.Token)
	if !ok {
		return nil, apiError{http.StatusBadRequest, "cover_expired"}
	}
	return &c, nil
}

func coverJSON(tok string, c coverToken) map[string]any {
	return map[string]any{"token": tok, "width": c.w, "height": c.h, "size": c.size, "type": c.mime}
}

// handleTagCoverUpload nimmt ein Bild als Körper an.
func (m *Module) handleTagCoverUpload(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxCoverBytes))
	if err != nil {
		m.fail(w, apiError{http.StatusRequestEntityTooLarge, "too_large"})
		return
	}
	tok, c, err := m.storeCover(userOf(r), data)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, coverJSON(tok, c))
}

// handleTagCoverFile nimmt ein Bild aus der Ablage {area, path} (Leserecht).
func (m *Module) handleTagCoverFile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Area int64  `json:"area"`
		Path string `json:"path"`
	}
	if err := readJSON(w, r, &req, 4096); err != nil {
		m.fail(w, err)
		return
	}
	u := userOf(r)
	_, data, err := m.lib.ReadFileAs(r.Context(), u, req.Area, req.Path, maxCoverBytes)
	if err != nil {
		m.fail(w, err)
		return
	}
	tok, c, err := m.storeCover(u, data)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, coverJSON(tok, c))
}

// handleTagCoverGet liefert das Bild einer eigenen Marke.
func (m *Module) handleTagCoverGet(w http.ResponseWriter, r *http.Request) {
	c, ok := m.coverByToken(userOf(r), r.PathValue("token"))
	if !ok {
		m.fail(w, errNotFound)
		return
	}
	data, err := os.ReadFile(c.file)
	if err != nil {
		m.fail(w, errNotFound)
		return
	}
	w.Header().Set("Content-Type", c.mime)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Write(data)
}

// --- MusicBrainz und Cover Art Archive ---

var reMBID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// userAgent nennt Programm und Projektseite, wie MusicBrainz es verlangt; nie Angaben zum
// Konto oder zur Installation.
func (m *Module) userAgent() string {
	v := m.version
	if v == "" {
		v = "dev"
	}
	return "FerrumCloud/" + v + " ( " + server.SourceURL + " )"
}

// netContext legt die Regel für ausgehende Verbindungen fest: nur öffentliche Adressen.
func (m *Module) netContext(ctx context.Context) context.Context {
	return netguard.WithPolicy(ctx, netguard.Policy{Loopback: m.testLoopback})
}

func newNetClient() *http.Client {
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           netguard.DialContext(netTimeout),
		TLSHandshakeTimeout:   netTimeout,
		ResponseHeaderTimeout: netTimeout,
		// Keine wiederverwendeten Verbindungen: jede Verbindung geht durch die Prüfung.
		DisableKeepAlives: true,
	}
	return &http.Client{Transport: transport, Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "https" && req.URL.Scheme != "http" {
				return errors.New("redirect scheme not allowed")
			}
			return nil
		}}
}

// mbWait hält höchstens eine Anfrage je Sekunde an MusicBrainz ein (Regel des Dienstes).
func (m *Module) mbWait(ctx context.Context) error {
	m.mbMu.Lock()
	defer m.mbMu.Unlock()
	if wait := mbMinInterval - m.now().Sub(m.mbLast); wait > 0 {
		t := time.NewTimer(wait)
		defer t.Stop()
		select {
		case <-t.C:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	m.mbLast = m.now()
	return nil
}

// netGet holt eine Adresse mit Zeitlimit und Größengrenze. 404 ergibt errNotFound.
func (m *Module) netGet(ctx context.Context, target, accept string, max int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(m.netContext(ctx), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", m.userAgent())
	req.Header.Set("Accept", accept)
	res, err := m.httpc.Do(req)
	if err != nil {
		return nil, apiError{http.StatusBadGateway, "remote_failed"}
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil, errNotFound
	}
	if res.StatusCode != http.StatusOK {
		return nil, apiError{http.StatusBadGateway, "remote_failed"}
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, max+1))
	if err != nil {
		return nil, apiError{http.StatusBadGateway, "remote_failed"}
	}
	if int64(len(data)) > max {
		return nil, apiError{http.StatusBadGateway, "remote_too_large"}
	}
	return data, nil
}

type mbRelease struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Artist  string `json:"artist"`
	Date    string `json:"date"`
	Country string `json:"country"`
	Tracks  int    `json:"tracks"`
	Format  string `json:"format"`
	Type    string `json:"type"`
}

// luceneQuote setzt einen Suchbegriff für MusicBrainz in Anführungszeichen.
func luceneQuote(s string) string {
	s = strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(strings.TrimSpace(s))
	return `"` + s + `"`
}

// handleMBSearch sucht Veröffentlichungen nach Album und Künstler.
func (m *Module) handleMBSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	album, artist := strings.TrimSpace(q.Get("album")), strings.TrimSpace(q.Get("artist"))
	if album == "" || len(album) > 300 || len(artist) > 300 {
		m.fail(w, errBadRequest)
		return
	}
	query := "release:" + luceneQuote(album)
	if artist != "" {
		query += " AND artist:" + luceneQuote(artist)
	}
	if err := m.mbWait(r.Context()); err != nil {
		m.fail(w, err)
		return
	}
	target := m.mbBase + "/release/?" + url.Values{"query": {query}, "fmt": {"json"},
		"limit": {strconv.Itoa(mbSearchLimit)}}.Encode()
	data, err := m.netGet(r.Context(), target, "application/json", 4<<20)
	if err != nil {
		m.fail(w, err)
		return
	}
	list, err := parseMBReleases(data)
	if err != nil {
		m.fail(w, apiError{http.StatusBadGateway, "remote_failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"releases": list})
}

// parseMBReleases liest die Suchantwort von MusicBrainz.
func parseMBReleases(data []byte) ([]mbRelease, error) {
	var res struct {
		Releases []struct {
			ID           string `json:"id"`
			Title        string `json:"title"`
			Date         string `json:"date"`
			Country      string `json:"country"`
			TrackCount   int    `json:"track-count"`
			ArtistCredit []struct {
				Name       string `json:"name"`
				JoinPhrase string `json:"joinphrase"`
			} `json:"artist-credit"`
			ReleaseGroup struct {
				PrimaryType string `json:"primary-type"`
			} `json:"release-group"`
			Media []struct {
				Format string `json:"format"`
			} `json:"media"`
		} `json:"releases"`
	}
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	out := []mbRelease{}
	for _, rel := range res.Releases {
		if !reMBID.MatchString(rel.ID) {
			continue
		}
		var artist strings.Builder
		for _, ac := range rel.ArtistCredit {
			artist.WriteString(ac.Name + ac.JoinPhrase)
		}
		var formats []string
		seen := map[string]bool{}
		for _, md := range rel.Media {
			if md.Format != "" && !seen[md.Format] {
				seen[md.Format] = true
				formats = append(formats, md.Format)
			}
		}
		out = append(out, mbRelease{ID: rel.ID, Title: rel.Title, Artist: artist.String(), Date: rel.Date,
			Country: rel.Country, Tracks: rel.TrackCount, Format: strings.Join(formats, ", "), Type: rel.ReleaseGroup.PrimaryType})
	}
	return out, nil
}

// sniffImage erkennt JPEG und PNG an den ersten Bytes.
func sniffImage(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg"
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	}
	return ""
}

// handleMBThumb liefert das kleine Cover einer Veröffentlichung (250 Punkte) über den Server,
// damit der Browser keine fremde Adresse aufruft. Zwischengespeichert unter cache/music/mb.
func (m *Module) handleMBThumb(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if !reMBID.MatchString(id) {
		m.fail(w, errBadRequest)
		return
	}
	cached := filepath.Join(m.cacheDir, "mb", id+"-250")
	data, err := os.ReadFile(cached)
	if err != nil {
		data, err = m.netGet(r.Context(), m.caaBase+"/release/"+id+"/front-250", "image/*", maxThumbBytes)
		if err != nil {
			m.fail(w, err)
			return
		}
		if sniffImage(data) == "" {
			m.fail(w, errNotFound)
			return
		}
		if err := writeAtomic(cached, data); err != nil {
			m.log.Warn("music mb thumb cache", "error", err)
		}
	}
	mime := sniffImage(data)
	if mime == "" {
		m.fail(w, errNotFound)
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.Write(data)
}

// caaSizes sind die Größen beim Cover Art Archive, die der eingestellten Kantenlänge am nächsten
// kommen, ohne darunter zu liegen (wie FerrumKix), danach das Original.
func caaSizes(edge int) []string {
	switch {
	case edge <= 250:
		return []string{"front-250", "front"}
	case edge <= 500:
		return []string{"front-500", "front"}
	case edge <= 1200:
		return []string{"front-1200", "front"}
	}
	return []string{"front"}
}

// handleTagCoverMB holt das große Cover einer Veröffentlichung {id} vom Cover Art Archive
// (Größe nach der Einstellung, sonst das Original) und legt es als Marke ab.
func (m *Module) handleTagCoverMB(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := readJSON(w, r, &req, 4096); err != nil {
		m.fail(w, err)
		return
	}
	if !reMBID.MatchString(req.ID) {
		m.fail(w, errBadRequest)
		return
	}
	var data []byte
	prefs, err := m.loadTagPrefs(r.Context(), userOf(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	for _, size := range caaSizes(prefs.CoverSize) {
		data, err = m.netGet(r.Context(), m.caaBase+"/release/"+req.ID+"/"+size, "image/*", maxCoverBytes)
		if err == nil {
			break
		}
		if !errors.Is(err, errNotFound) {
			break
		}
	}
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
