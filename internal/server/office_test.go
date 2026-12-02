package server

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// TestOfficePageGetsWasmOnlyThere: nur die Seite des Office-Editors darf WebAssembly übersetzen
// ('wasm-unsafe-eval'); die App, veröffentlichte Seiten und alle übrigen Antworten nicht.
func TestOfficePageGetsWasmOnlyThere(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html":  {Data: []byte("APP")},
		"site.html":   {Data: []byte("SITE")},
		"office.html": {Data: []byte("OFFICE")},
	}
	h := securityHeaders(spaHandler(fsys))
	for p, want := range map[string]string{"/office/edit": "OFFICE", "/office": "OFFICE", "/": "APP", "/m/files": "APP", "/officex": "APP", "/p/doku": "SITE"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		csp := rec.Header().Get("Content-Security-Policy")
		if rec.Body.String() != want {
			t.Errorf("%s: got %q, want %q", p, rec.Body.String(), want)
		}
		wasm := strings.Contains(csp, "wasm-unsafe-eval")
		if wasm != (want == "OFFICE") {
			t.Errorf("%s: wasm-unsafe-eval=%v in %q", p, wasm, csp)
		}
		if strings.Contains(csp, "'unsafe-eval'") || !strings.Contains(csp, "script-src 'self'") {
			t.Errorf("%s: csp %q", p, csp)
		}
	}
	// Ohne office.html im Bau: die App mit ihrer strengen Richtlinie.
	h = securityHeaders(spaHandler(fstest.MapFS{"index.html": {Data: []byte("APP")}}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/office/edit", nil))
	if rec.Body.String() != "APP" || strings.Contains(rec.Header().Get("Content-Security-Policy"), "wasm") {
		t.Errorf("without office.html: %q %q", rec.Body.String(), rec.Header().Get("Content-Security-Policy"))
	}
}

// TestAppCSPHasNoWasm: die Richtlinie der App selbst bleibt ohne WebAssembly.
func TestAppCSPHasNoWasm(t *testing.T) {
	e := newEnv(t)
	for _, p := range []string{"/", "/m/files", "/api/me", "/p/irgendwas"} {
		resp, err := e.client.Get(e.srv.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if csp := resp.Header.Get("Content-Security-Policy"); strings.Contains(csp, "wasm") || !strings.Contains(csp, "script-src 'self';") {
			t.Errorf("%s: %q", p, csp)
		}
	}
}
