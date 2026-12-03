package server

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// helpLanguages sind die Sprachen des eingebauten Handbuchs; die erste ist die Vorgabe.
var helpLanguages = []string{"en", "de"}

// helpHandler liefert das Benutzerhandbuch aus, das der Bau des Frontends nach dist/help kopiert
// (Homepage/cloud im Repository FerrumDocs, siehe web/vite.config.js). Seine Schriften lädt es
// relativ aus /fonts/ (dist/fonts, Homepage/fonts in FerrumDocs); die liefert spaHandler wie jede
// andere Datei aus dist aus. Öffentlich, ohne Anmeldung und ohne Cookies: derselbe Inhalt steht ohnehin im
// Netz, und die Anmeldeseite verweist darauf. Anders als die App gibt es hier keinen Rückfall
// auf index.html: was fehlt, ist 404. /help/ leitet nach der Sprache des Browsers weiter (die
// App verweist direkt auf /help/<sprache>/ in der Sprache des Kontos).
func helpHandler(fsys fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		// Hilfe einer privaten Installation braucht keine Suchmaschine.
		h.Set("X-Robots-Tag", "noindex, nofollow")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			h.Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if fsys == nil {
			http.NotFound(w, r)
			return
		}
		p := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if p == "help" || p == "help/index.html" {
			http.Redirect(w, r, "/help/"+helpLanguage(r.Header.Get("Accept-Language"))+"/", http.StatusFound)
			return
		}
		st, err := fs.Stat(fsys, p)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if st.IsDir() {
			// Ordner nur mit Schrägstrich am Ende, damit relative Verweise der Seiten stimmen.
			if !strings.HasSuffix(r.URL.Path, "/") {
				http.Redirect(w, r, "/"+p+"/", http.StatusMovedPermanently)
				return
			}
			p = path.Join(p, "index.html")
			if st, err = fs.Stat(fsys, p); err != nil || st.IsDir() {
				http.NotFound(w, r)
				return
			}
		}
		if strings.HasSuffix(p, ".html") {
			h.Set("Cache-Control", "no-cache")
		} else {
			// Stil, Skript, Schriften und Bilder ohne Inhaltshash im Namen: eine Stunde.
			h.Set("Cache-Control", "public, max-age=3600")
		}
		http.ServeFileFS(w, r, fsys, p)
	})
}

// helpLanguage wählt die Sprache des Handbuchs nach Accept-Language (erste passende Sprache).
func helpLanguage(accept string) string {
	for _, part := range strings.Split(accept, ",") {
		tag := strings.TrimSpace(strings.SplitN(part, ";", 2)[0])
		base := strings.ToLower(strings.SplitN(tag, "-", 2)[0])
		for _, l := range helpLanguages {
			if base == l {
				return l
			}
		}
	}
	return helpLanguages[0]
}
