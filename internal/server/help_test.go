package server

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestHelpServed(t *testing.T) {
	e := newEnv(t)
	// Ohne Anmeldung und ohne Folgen von Weiterleitungen.
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(path, lang string) (*http.Response, string) {
		t.Helper()
		req, _ := http.NewRequest("GET", e.srv.URL+path, nil)
		if lang != "" {
			req.Header.Set("Accept-Language", lang)
		}
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp, string(b)
	}

	resp, body := get("/help/de/03-files.html", "")
	if resp.StatusCode != 200 || !strings.Contains(body, "Die Ablage") || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("chapter: %d %q %q", resp.StatusCode, resp.Header.Get("Content-Type"), body)
	}
	if !strings.Contains(resp.Header.Get("X-Robots-Tag"), "noindex") || resp.Header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("headers: %v", resp.Header)
	}
	if csp := resp.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") {
		t.Fatalf("csp: %q", csp)
	}
	if resp, body := get("/help/de/", ""); resp.StatusCode != 200 || !strings.Contains(body, "Handbuch") {
		t.Fatalf("language index: %d %q", resp.StatusCode, body)
	}
	if resp, _ := get("/help/de", ""); resp.StatusCode != http.StatusMovedPermanently || resp.Header.Get("Location") != "/help/de/" {
		t.Fatalf("dir without slash: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	for path, ct := range map[string]string{
		"/help/assets/docs.css": "text/css",
		"/help/assets/docs.js":  "text/javascript",
		"/help/de/images/a.png": "image/png",
	} {
		resp, _ := get(path, "")
		if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), ct) || !strings.Contains(resp.Header.Get("Cache-Control"), "max-age") {
			t.Fatalf("%s: %d %q %q", path, resp.StatusCode, resp.Header.Get("Content-Type"), resp.Header.Get("Cache-Control"))
		}
	}

	// Weiterleitung nach der Sprache des Browsers, Vorgabe Englisch.
	for lang, want := range map[string]string{
		"de-DE,de;q=0.9,en;q=0.8": "/help/de/",
		"fr-FR,en;q=0.5":          "/help/en/",
		"":                        "/help/en/",
	} {
		for _, p := range []string{"/help/", "/help/index.html"} {
			resp, _ := get(p, lang)
			if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != want {
				t.Fatalf("%s %q: %d %q", p, lang, resp.StatusCode, resp.Header.Get("Location"))
			}
		}
	}
	if resp, _ := get("/help", ""); resp.StatusCode/100 != 3 || resp.Header.Get("Location") != "/help/" {
		t.Fatalf("/help: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}

	// Fehlendes ist 404, nie die App.
	for _, p := range []string{"/help/de/99-nope.html", "/help/fr/", "/help/de/images/", "/help/x", "/help/assets/"} {
		resp, body := get(p, "")
		if resp.StatusCode != http.StatusNotFound || strings.Contains(body, "<title>FerrumCloud") {
			t.Fatalf("%s: %d %q", p, resp.StatusCode, body)
		}
	}
	// Nur lesen.
	req, _ := http.NewRequest("POST", e.srv.URL+"/help/de/", nil)
	if resp, err := c.Do(req); err != nil || resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("post: %v %v", resp, err)
	}
}

func TestHelpLanguage(t *testing.T) {
	for in, want := range map[string]string{"de": "de", "DE-at": "de", "en-US,de": "en", "it, de;q=0.3": "de", "xx": "en"} {
		if got := helpLanguage(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
