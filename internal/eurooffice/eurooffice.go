// Package eurooffice findet und liefert die Dateien des Office-Editors (Euro-Office):
// Editoren (sdkjs, web-apps), x2t als WebAssembly, Schriften. Sie liegen als Ordner neben dem
// Programm (im Abbild /usr/local/share/ferrumcloud/eurooffice, sonst FERRUMCLOUD_EUROOFFICE),
// zusammengestellt von docker/eurooffice/prepare.sh, und werden unter
// /office/eo/<Fassung>/<Schlüssel>/ ausgeliefert. Fehlt der Ordner, gibt es den Editor nicht.
//
// Die Editoren laufen in einem Rahmen mit opaker Herkunft (sandbox ohne allow-same-origin, siehe
// docker/eurooffice/host.js). Anfragen von dort tragen keine Cookies; deshalb prüft der Server
// hier keine Anmeldung, sondern verlangt den Schlüssel im Pfad: zufällig je Installation (Datei
// im Datenverzeichnis), nur über die API an angemeldete Konten gegeben (Base). Ohne ihn sind auch
// die Schriftliste mit den eigenen Schriften und diese selbst nicht abrufbar. Alle Antworten
// erlauben Abrufe von jeder Herkunft (CORS), weil die opake Herkunft "null" ist.
package eurooffice

import (
	"bytes"
	"crypto/subtle"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// Prefix ist der Anfang aller Adressen der Editor-Dateien.
const Prefix = "/office/eo/"

const defaultDir = "/usr/local/share/ferrumcloud/eurooffice"

var (
	once    sync.Once
	dir     string
	version string
	key     string // Schlüssel im Pfad, leer: noch nicht bereit
)

// Base nennt den Anfang der Adressen der Editor-Dateien, leer ohne Dateien oder Schlüssel.
func Base() string {
	v := Version()
	stateMu.RLock()
	k := key
	stateMu.RUnlock()
	if v == "" || k == "" {
		return ""
	}
	return Prefix + v + "/" + k + "/"
}

func find() {
	d := os.Getenv("FERRUMCLOUD_EUROOFFICE")
	if d == "" {
		d = defaultDir
	}
	b, err := os.ReadFile(path.Join(d, "VERSION"))
	if err != nil {
		return
	}
	v := strings.TrimSpace(string(b))
	if v == "" || strings.ContainsAny(v, "/\\ ") {
		return
	}
	dir, version = d, v
}

// Reset liest den Ordner der Editor-Dateien beim nächsten Aufruf neu (für Tests anderer Pakete,
// nach t.Setenv("FERRUMCLOUD_EUROOFFICE", ...)).
func Reset() {
	once = sync.Once{}
	dir, version = "", ""
}

// Version nennt die Fassung der Dateien, leer heißt: nicht vorhanden.
func Version() string {
	once.Do(find)
	return version
}

// CSP ist die Inhaltsrichtlinie für alle Seiten und Skripte des Editors. Er braucht mehr als die
// App, im Browser ausprobiert (ohne eines davon öffnet keine Datei): Inline-Skripte (elf in
// index.html), eval (sdkjs erzeugt Code zur Laufzeit), WebAssembly (Schriften, x2t im Worker).
// Bilder und Schriften auch aus blob: und data:, Verbindungen nur zum eigenen Server und zu
// blob: (Editor.bin); nichts aus dem Netz. Gilt nur unter Prefix, nie für die App.
// Die Anweisung sandbox schottet auch einen direkten Aufruf der Seiten ab (zweite Linie neben
// dem Attribut sandbox am Rahmen); Worker kommen aus blob: (opake Herkunft).
const CSP = "default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval' 'wasm-unsafe-eval'; worker-src 'self' blob:; " +
	"connect-src 'self' blob: data:; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline' blob:; font-src 'self' data: blob:; " +
	"media-src 'self' blob:; frame-src 'self' blob:; object-src 'none'; frame-ancestors 'self'; base-uri 'self'; form-action 'none'; " +
	"sandbox allow-scripts allow-downloads allow-modals allow-popups"

// editorPage: Seiten der Editoren (und Hilfsseiten, die api.js als Rahmen lädt), in die frame.js
// als erstes Skript kommt.
var editorPage = regexp.MustCompile(`^web-apps/apps/((documenteditor|spreadsheeteditor|presentationeditor)/(main|embed|forms)/index(_loader)?|api/documents/(preload|cache-scripts)|common/index)\.html$`)

var headTag = regexp.MustCompile(`(?i)<head[^>]*>`)

// injectFrameScript setzt frame.js (docker/eurooffice/frame.js) als erstes Skript in eine Seite
// der Editoren: es ersetzt window.parent.APP, das der Build von CryptPad sonst in der einbettenden
// Seite erwartet, die aber in der Sandbox eine andere Herkunft hat. Die Datei auf der Platte
// bleibt unverändert; ohne Kopf bleibt die Seite, wie sie ist.
func injectFrameScript(b []byte, p string) []byte {
	loc := headTag.FindIndex(b)
	if loc == nil {
		return b
	}
	tag := []byte(`<script src="` + strings.Repeat("../", strings.Count(p, "/")) + `fnx/frame.js"></script>`)
	out := make([]byte, 0, len(b)+len(tag))
	out = append(out, b[:loc[1]]...)
	out = append(out, tag...)
	return append(out, b[loc[1]:]...)
}

// Handler liefert die Dateien unter Prefix + Fassung + "/". Vorkomprimierte Fassungen (.br)
// gehen an Browser, die Brotli annehmen; die Adressen enthalten die Fassung, deshalb dürfen
// Browser die festen Dateien dauerhaft zwischenspeichern. Nur für angemeldete Konten (im Server
// davor geprüft): die Schriftliste nennt die eigenen Schriften.
func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v := Version()
		rest, ok := strings.CutPrefix(r.URL.Path, Prefix)
		if !ok || v == "" {
			http.NotFound(w, r)
			return
		}
		ver, rest, ok := strings.Cut(rest, "/")
		k, p, ok2 := strings.Cut(rest, "/")
		stateMu.RLock()
		want := key
		stateMu.RUnlock()
		if !ok || !ok2 || ver != v || want == "" || subtle.ConstantTimeCompare([]byte(k), []byte(want)) != 1 {
			http.NotFound(w, r)
			return
		}
		// path.Clean entfernt doppelte Schrägstriche (die Schriftliste nennt "/fonts/x.ttf"
		// hinter einem Pfad, der schon auf "/" endet) und jedes "..".
		p = strings.TrimPrefix(path.Clean("/"+p), "/")
		if p == "" || p == "VERSION" || strings.HasSuffix(p, ".br") {
			http.NotFound(w, r)
			return
		}
		// Wechselnde Dateien (Schriftliste, Vorschaubilder der Schriften, eigene Schriften) kommen
		// aus dem Datenverzeichnis bzw. werden bei jedem Abruf geprüft; alles andere ist fest.
		base, name, fixed := dir, p, true
		gen := currentGen()
		switch {
		case p == "sdkjs/common/AllFonts.js" || p == "x2t/AllFonts.js":
			fixed = false
			if gen != "" {
				base, name = gen, "AllFonts.js"
			}
		case strings.HasPrefix(p, "sdkjs/common/Images/fonts_thumbnail"):
			fixed = false
			if gen != "" {
				base, name = filepath.Join(gen, "images"), path.Base(p)
			}
		case strings.HasPrefix(p, "fonts/user/"):
			fixed = false
			base, name = userFontDir(), strings.TrimPrefix(p, "fonts/user/")
			if base == "" || !fontExts[strings.ToLower(path.Ext(name))] {
				http.NotFound(w, r)
				return
			}
		}
		root, err := os.OpenRoot(base)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer root.Close()
		st, err := root.Stat(name)
		if err != nil || !st.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		ctype := mime.TypeByExtension(path.Ext(p))
		switch path.Ext(p) {
		case ".wasm":
			ctype = "application/wasm"
		case ".ttf", ".ttc", ".otf", ".bin", ".dic", ".aff", "":
			ctype = "application/octet-stream"
		}
		if ctype == "" {
			ctype = "application/octet-stream"
		}
		h.Set("Content-Type", ctype)
		h.Set("Content-Security-Policy", CSP)
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Cross-Origin-Resource-Policy", "cross-origin")
		h.Set("Referrer-Policy", "no-referrer")
		if fixed {
			h.Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			h.Set("Cache-Control", "private, no-cache")
		}
		h.Set("Vary", "Accept-Encoding")
		if editorPage.MatchString(p) {
			// Die Seiten der Editoren rahmt host.html mit opaker Herkunft ein; die passt auf
			// keinen Eintrag von frame-ancestors und nicht zu X-Frame-Options. Für sie gilt die
			// Richtlinie ohne diese Angabe; Schutz bleibt der Schlüssel im Pfad und die Sandbox.
			h.Set("Content-Security-Policy", strings.Replace(CSP, " frame-ancestors 'self';", "", 1))
			h.Del("X-Frame-Options")
			b, err := root.ReadFile(name)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			http.ServeContent(w, r, "", st.ModTime(), bytes.NewReader(injectFrameScript(b, p)))
			return
		}
		if fixed && strings.Contains(r.Header.Get("Accept-Encoding"), "br") && r.Header.Get("Range") == "" {
			if bst, err := root.Stat(name + ".br"); err == nil && bst.Mode().IsRegular() {
				name = name + ".br"
				st = bst
				h.Set("Content-Encoding", "br")
			}
		}
		f, err := root.Open(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		http.ServeContent(w, r, "", st.ModTime(), f)
	})
}
