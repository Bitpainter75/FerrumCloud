package music

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Einstellungen für Tags und Umwandeln je Konto, mit denselben Vorgaben wie FerrumKix (Patricks
// Desktop-Player): Kantenlänge und JPEG-Güte des Covers, Dateiname nach dem Taggen, Album
// Artist folgt Artist, Album-Sortierung folgt Jahr, übrige Tags entfernen, Tracknummer auffüllen,
// Genre-Vorgaben; für das Umwandeln Format, Bitrate, VBR, Modus, Dateiname und Auffüllen.
// Gespeichert ohne Migration als JSON in settings unter music.tagprefs.<Konto> mit dem
// Anlagezeitpunkt des Kontos (wie die Musikordner): eine wiederverwendete Kontonummer erbt nichts.

const (
	defaultTagNamePattern  = "%artist% - %track% - %title%"
	defaultConvNamePattern = "%track% - %artist% - %title%"
	maxGenres              = 200
	maxGenreLen            = 100
)

// convBitrates sind die Bitraten, unter denen das Umwandeln wählen lässt (wie FerrumKix).
var convBitrates = []int{128, 192, 256, 320}

// tagPrefs sind die Einstellungen eines Kontos.
type tagPrefs struct {
	CoverSize          int      `json:"coverSize"`
	CoverQuality       int      `json:"coverQuality"`
	NamePattern        string   `json:"namePattern"`
	RenameFiles        bool     `json:"renameFiles"`
	AlbumArtistFollows bool     `json:"albumArtistFollows"`
	AlbumSortFollows   bool     `json:"albumSortFollows"`
	RemoveOther        bool     `json:"removeOther"`
	PadTrack           bool     `json:"padTrack"`
	Genres             []string `json:"genres"`
	ConvFormat         string   `json:"convFormat"`
	ConvBitrate        int      `json:"convBitrate"`
	ConvVBR            bool     `json:"convVbr"`
	ConvMode           string   `json:"convMode"`
	ConvPattern        string   `json:"convPattern"`
	ConvPadTrack       bool     `json:"convPadTrack"`
}

func defaultTagPrefs() tagPrefs {
	return tagPrefs{
		CoverSize: 800, CoverQuality: 95, NamePattern: defaultTagNamePattern, RenameFiles: true,
		AlbumArtistFollows: true, AlbumSortFollows: true, RemoveOther: true, PadTrack: true,
		Genres: []string{}, ConvFormat: "mp3", ConvBitrate: 192, ConvMode: "single",
		ConvPattern: defaultConvNamePattern, ConvPadTrack: true,
	}
}

type storedPrefs struct {
	Owner int64 `json:"owner"`
	tagPrefs
}

func tagPrefsKey(uid int64) string { return "music.tagprefs." + strconv.FormatInt(uid, 10) }

// numFunction erkennt "$num(%track%,2)" aus älteren Mustern; die Nullen regelt die Einstellung.
var numFunction = regexp.MustCompile(`(?i)\$num\(\s*([^,()]*?)\s*,\s*\d{1,2}\s*\)`)

// normalizeNamePattern macht aus einem leeren Muster die Vorgabe.
func normalizeNamePattern(p, def string) string {
	p = strings.TrimSpace(numFunction.ReplaceAllString(p, "$1"))
	if p == "" {
		return def
	}
	return p
}

// nearestBitrate wählt die angebotene Bitrate, die am nächsten liegt.
func nearestBitrate(v int) int {
	best := convBitrates[0]
	for _, b := range convBitrates {
		if abs(b-v) < abs(best-v) {
			best = b
		}
	}
	return best
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func clampInt(v, lo, hi int) int {
	return max(lo, min(hi, v))
}

// normalize bringt gelesene oder übergebene Werte in gültige Grenzen (wie FerrumKix beim Laden).
func (p *tagPrefs) normalize() {
	p.CoverSize = clampInt(p.CoverSize, 64, 3000)
	p.CoverQuality = clampInt(p.CoverQuality, 1, 100)
	p.NamePattern = normalizeNamePattern(p.NamePattern, defaultTagNamePattern)
	p.ConvPattern = normalizeNamePattern(p.ConvPattern, defaultConvNamePattern)
	if _, ok := convFormats[p.ConvFormat]; !ok {
		p.ConvFormat = "mp3"
	}
	p.ConvBitrate = nearestBitrate(p.ConvBitrate)
	switch p.ConvMode {
	case "single", "all", "folder":
	default:
		p.ConvMode = "single"
	}
	seen := map[string]bool{}
	genres := []string{}
	for _, g := range p.Genres {
		g = strings.TrimSpace(g)
		k := strings.ToLower(g)
		if g == "" || seen[k] || len(g) > maxGenreLen {
			continue
		}
		seen[k] = true
		genres = append(genres, g)
		if len(genres) >= maxGenres {
			break
		}
	}
	p.Genres = genres
}

// loadTagPrefs liest die Einstellungen des Kontos (sonst die Vorgaben).
func (m *Module) loadTagPrefs(ctx context.Context, u auth.User) (tagPrefs, error) {
	p := defaultTagPrefs()
	var raw string
	err := m.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", tagPrefsKey(u.ID)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	s := storedPrefs{tagPrefs: defaultTagPrefs()}
	if json.Unmarshal([]byte(raw), &s) != nil || s.Owner != u.CreatedAt.Unix() {
		return p, nil
	}
	s.tagPrefs.normalize()
	return s.tagPrefs, nil
}

func (m *Module) handleTagPrefsGet(w http.ResponseWriter, r *http.Request) {
	p, err := m.loadTagPrefs(r.Context(), userOf(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"prefs": p, "defaults": defaultTagPrefs()})
}

// handleTagPrefsPut speichert die Einstellungen; fehlende Felder bleiben, wie sie waren.
func (m *Module) handleTagPrefsPut(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	p, err := m.loadTagPrefs(r.Context(), u)
	if err != nil {
		m.fail(w, err)
		return
	}
	if err := readJSON(w, r, &p, 64<<10); err != nil {
		m.fail(w, err)
		return
	}
	for _, pat := range []string{p.NamePattern, p.ConvPattern} {
		if strings.TrimSpace(pat) != "" && !validKixPattern(normalizeNamePattern(pat, "x")) {
			m.fail(w, apiError{http.StatusBadRequest, "invalid_pattern"})
			return
		}
	}
	p.normalize()
	b, err := json.Marshal(storedPrefs{Owner: u.CreatedAt.Unix(), tagPrefs: p})
	if err != nil {
		m.fail(w, err)
		return
	}
	if _, err := m.db.ExecContext(r.Context(), `INSERT INTO settings(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, tagPrefsKey(u.ID), string(b)); err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"prefs": p, "defaults": defaultTagPrefs()})
}

// --- Muster im Stil von FerrumKix (%artist%) ---

// kixPlaceholders sind die Platzhalter der Dateinamen (Schreibweise wie in FerrumKix).
var kixPlaceholders = []string{"artist", "albumartist", "album", "title", "track", "totaltracks", "disc", "year", "genre"}

// kixToBraces übersetzt ein Muster mit %name% in die Schreibweise {name} des Umwandelns. Ein
// unbekannter Name bleibt als Text stehen (wie in FerrumKix).
func kixToBraces(p string) string {
	p = numFunction.ReplaceAllString(p, "$1")
	for _, n := range kixPlaceholders {
		p = replaceFold(p, "%"+n+"%", "{"+n+"}")
	}
	return p
}

// replaceFold ersetzt old ohne Rücksicht auf Groß- und Kleinschreibung.
func replaceFold(s, old, repl string) string {
	lo := strings.ToLower(s)
	lold := strings.ToLower(old)
	var b strings.Builder
	for {
		i := strings.Index(lo, lold)
		if i < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:i])
		b.WriteString(repl)
		s, lo = s[i+len(old):], lo[i+len(old):]
	}
}

// validKixPattern prüft ein Muster mit %name% oder {name}: Platzhalter in geschweiften Klammern
// müssen bekannt sein, höchstens vier Teile, keine leeren Teile.
func validKixPattern(p string) bool {
	return validPattern(kixToBraces(p))
}

// formatTrackNumber setzt die Tracknummer wie FerrumKix: mit Auffüllen mindestens zwei Stellen,
// sonst so viele, wie die Titelzahl des Albums hat (01 bei 10 Titeln, 001 bei 100).
func formatTrackNumber(n, total int, pad bool) string {
	if n <= 0 {
		return ""
	}
	if !pad {
		return strconv.Itoa(n)
	}
	digits := max(2, len(strconv.Itoa(max(total, n))))
	s := strconv.Itoa(n)
	for len(s) < digits {
		s = "0" + s
	}
	return s
}

// kixFileName setzt den Dateinamen (ohne Endung) nach dem Taggen wie FerrumKix: Platzhalter
// füllen, unzulässige Zeichen zu Leerzeichen, doppelte Leerzeichen zusammen, Trenner am Rand weg.
// Ein leeres Ergebnis heißt: nicht umbenennen.
func kixFileName(pattern string, ts tagSet, total int, pad bool) string {
	n, _ := strconv.Atoi(ts.Track)
	year := ""
	if y := yearOf(ts.Date); y > 0 {
		year = strconv.Itoa(y)
	}
	totalText := ""
	if total > 0 {
		totalText = strconv.Itoa(total)
	}
	genre := strings.TrimSpace(strings.NewReplacer("//", " ", "/", " ").Replace(ts.Genre))
	vals := map[string]string{
		"artist": ts.Artist, "albumartist": ts.AlbumArtist, "album": ts.Album, "title": ts.Title,
		"track": formatTrackNumber(n, total, pad), "totaltracks": totalText, "disc": digitsOnly(ts.Disc),
		"year": year, "genre": genre,
	}
	text := numFunction.ReplaceAllString(pattern, "$1")
	for _, k := range kixPlaceholders {
		text = replaceFold(text, "%"+k+"%", strings.TrimSpace(vals[k]))
	}
	text = strings.Map(func(r rune) rune {
		if r < 0x20 || strings.ContainsRune(`/\:*?"<>|`, r) {
			return ' '
		}
		return r
	}, text)
	text = strings.Join(strings.Fields(text), " ")
	for {
		t := strings.Trim(strings.TrimSpace(text), "-_.")
		t = strings.TrimSpace(t)
		if t == text {
			break
		}
		text = t
	}
	return truncateUTF8(text, 200)
}
