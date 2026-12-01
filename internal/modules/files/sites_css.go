package files

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Eigenes CSS einer veröffentlichten Seite. Die Seite lesen fremde Besucher; das CSS darf deshalb
// nichts von außen laden und nichts ausführen. Geprüft wird beim Speichern, abgewiesen statt still
// verändert, damit der Besitzer sieht, was nicht geht. Zusätzlich erlaubt die Inhaltsrichtlinie
// der App Bilder und Schriften nur aus der App selbst und aus data:, ein übersehenes url() holt
// also trotzdem nichts aus dem Netz.

const maxSiteCSS = 64 << 10

// cssError nennt den Grund, aus dem ein CSS abgewiesen wurde.
type cssError struct{ reason string }

func (e cssError) Error() string { return "invalid_css: " + e.reason }

var (
	cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	// Hexadezimale Escapes (1 bis 6 Stellen, ein Leerraum danach gehört dazu) und Escapes eines
	// einzelnen Zeichens. Eine Zeilenfortsetzung (Backslash vor Zeilenumbruch) fällt weg.
	cssEscape = regexp.MustCompile(`\\([0-9a-fA-F]{1,6})(\r\n|[ \t\r\n\f])?|\\(\r\n|[\r\n\f])|\\(.)`)

	cssForbidden = []struct {
		re     *regexp.Regexp
		reason string
	}{
		{regexp.MustCompile(`@import`), "import"},
		{regexp.MustCompile(`@font-face`), "font_face"},
		{regexp.MustCompile(`expression\s*\(`), "expression"},
		{regexp.MustCompile(`(java|vb)script\s*:`), "script"},
		{regexp.MustCompile(`behavior\s*:`), "behavior"},
		{regexp.MustCompile(`-moz-binding`), "binding"},
		// image-set nimmt Zeichenketten als Adressen, src() ist die neue Schreibweise von url().
		{regexp.MustCompile(`image-set\s*\(`), "image_set"},
		{regexp.MustCompile(`(^|[^a-z0-9_-])src\s*\(`), "url"},
	}
	cssURL       = regexp.MustCompile(`url\s*\(`)
	cssDataImage = regexp.MustCompile(`^data:image/(png|jpeg|jpg|gif|webp)[;,]`)
)

// normalizeCSS entfernt Kommentare und löst Escapes auf, damit sich ein verbotenes Wort nicht
// hinter "\75 rl(" oder "@im/**/port" verstecken kann, und schreibt alles klein.
func normalizeCSS(css string) string {
	css = cssComment.ReplaceAllString(css, "")
	// Ein offener Kommentar ohne Ende reicht bis zum Ende der Datei.
	if i := strings.Index(css, "/*"); i >= 0 {
		css = css[:i]
	}
	css = cssEscape.ReplaceAllStringFunc(css, func(s string) string {
		sub := cssEscape.FindStringSubmatch(s)
		switch {
		case sub[1] != "":
			n, err := strconv.ParseUint(sub[1], 16, 32)
			if err != nil || n == 0 || n > utf8.MaxRune || (n >= 0xd800 && n <= 0xdfff) {
				return "�"
			}
			return string(rune(n))
		case sub[3] != "":
			return ""
		default:
			return sub[4]
		}
	})
	return strings.ToLower(css)
}

// checkSiteCSS prüft eigenes CSS. Leer ist erlaubt.
func checkSiteCSS(css string) error {
	if css == "" {
		return nil
	}
	if len(css) > maxSiteCSS {
		return cssError{"too_large"}
	}
	if !utf8.ValidString(css) || strings.ContainsRune(css, 0) {
		return cssError{"invalid_text"}
	}
	// Kein "<": schließt "</style" und HTML-Kommentare aus, egal wie das CSS eingebunden wird.
	if strings.Contains(css, "<") {
		return cssError{"angle_bracket"}
	}
	n := normalizeCSS(css)
	if strings.Contains(n, "<") {
		return cssError{"angle_bracket"}
	}
	for _, f := range cssForbidden {
		if f.re.MatchString(n) {
			return cssError{f.reason}
		}
	}
	for _, loc := range cssURL.FindAllStringIndex(n, -1) {
		arg := strings.TrimLeft(n[loc[1]:], " \t\r\n\f")
		arg = strings.TrimLeft(arg, `"'`)
		arg = strings.TrimLeft(arg, " \t\r\n\f")
		if !cssDataImage.MatchString(arg) {
			return cssError{"url"}
		}
	}
	return nil
}

func (m *Module) failSiteReq(w http.ResponseWriter, err error) {
	var ce cssError
	if errors.As(err, &ce) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_css", "reason": ce.reason})
		return
	}
	m.fail(w, err)
}

// handlePublicSiteStyle liefert das eigene CSS einer Seite mit denselben Prüfungen wie die übrigen
// öffentlichen Wege. Ohne CSS eine leere Datei, damit das Leselayout den Link immer setzen kann.
func (m *Module) handlePublicSiteStyle(w http.ResponseWriter, r *http.Request) {
	s, _, err := m.openSite(r)
	if err != nil {
		m.failSite(w, err)
		return
	}
	var css string
	if err := m.db.QueryRowContext(r.Context(), "SELECT custom_css FROM sites WHERE id = ?", s.ID).Scan(&css); err != nil {
		m.fail(w, err)
		return
	}
	// Vor dem Ausliefern noch einmal prüfen: ein Wert aus einer älteren Fassung der Prüfung
	// geht nicht hinaus.
	if checkSiteCSS(css) != nil {
		css = ""
	}
	sum := sha256.Sum256([]byte(css))
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	h := w.Header()
	h.Set("Content-Type", "text/css; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "private, no-cache")
	h.Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(css))
}
