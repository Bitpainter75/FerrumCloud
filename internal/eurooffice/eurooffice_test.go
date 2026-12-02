package eurooffice

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func write(t *testing.T, p, s string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// setup legt Editor-Dateien und ein Datenverzeichnis an.
func setup(t *testing.T, ver string) (string, string) {
	t.Helper()
	d := t.TempDir()
	if ver != "" {
		write(t, filepath.Join(d, "VERSION"), ver+"\n")
	}
	write(t, filepath.Join(d, "sdkjs", "common", "sdk.js"), "plain")
	write(t, filepath.Join(d, "sdkjs", "common", "sdk.js.br"), "brotli")
	write(t, filepath.Join(d, "sdkjs", "common", "AllFonts.js"), "built list")
	write(t, filepath.Join(d, "fonts", "fonts", "a.ttf"), "font")
	t.Setenv("FERRUMCLOUD_EUROOFFICE", d)
	t.Setenv("FERRUMCLOUD_EUROOFFICE_FONTTOOL", filepath.Join(d, "tool"))
	once = sync.Once{}
	dir, version = "", ""
	data := t.TempDir()
	stateMu.Lock()
	dataDir, genDir, status, key, lastSig = data, "", FontStatus{}, "k", ""
	stateMu.Unlock()
	return d, data
}

func get(path, enc string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	if enc != "" {
		r.Header.Set("Accept-Encoding", enc)
	}
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, r)
	return w
}

func TestHandler(t *testing.T) {
	setup(t, "1.2")
	if Version() != "1.2" {
		t.Fatalf("version %q", Version())
	}
	w := get("/office/eo/1.2/k/sdkjs/common/sdk.js", "gzip, br")
	if w.Code != 200 || w.Body.String() != "brotli" || w.Header().Get("Content-Encoding") != "br" || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("br: %d %q %v", w.Code, w.Body.String(), w.Header())
	}
	csp := w.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "'unsafe-eval'") || !strings.Contains(csp, "sandbox allow-scripts allow-downloads allow-modals allow-popups") ||
		strings.Contains(csp, "allow-same-origin") || !strings.Contains(csp, "frame-ancestors 'self'") ||
		w.Header().Get("X-Frame-Options") != "SAMEORIGIN" || w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("headers: %v", w.Header())
	}
	// Keine Verbindungen nach außen: nur der eigene Server, blob: und data:.
	for _, d := range strings.Split(csp, ";") {
		if f := strings.Fields(d); len(f) > 0 && f[0] == "connect-src" && strings.Join(f[1:], " ") != "'self' blob: data:" {
			t.Errorf("connect-src: %q", d)
		}
	}
	if Base() != "/office/eo/1.2/k/" {
		t.Errorf("base %q", Base())
	}
	if w := get("/office/eo/1.2/k/sdkjs/common/sdk.js", ""); w.Body.String() != "plain" || w.Header().Get("Content-Encoding") != "" {
		t.Fatalf("plain: %q", w.Body.String())
	}
	// Die Schriftliste wird bei jedem Abruf geprüft (sie ändert sich mit eigenen Schriften).
	if w := get("/office/eo/1.2/k/sdkjs/common/AllFonts.js", "br"); w.Body.String() != "built list" || w.Header().Get("Cache-Control") != "private, no-cache" {
		t.Fatalf("list: %q %v", w.Body.String(), w.Header())
	}
	if w := get("/office/eo/1.2/k/fonts//fonts/a.ttf", ""); w.Code != 200 || w.Body.String() != "font" {
		t.Fatalf("font: %d", w.Code)
	}
	for _, p := range []string{"/office/eo/1.1/k/sdkjs/common/sdk.js", "/office/eo/1.2/k/VERSION", "/office/eo/1.2/k/sdkjs/common/sdk.js.br", "/office/eo/1.2/k/../VERSION", "/office/eo/1.2/k/", "/office/eo/1.2/k/sdkjs", "/office/eo/1.2/k/fonts/user/x.ttf", "/office/eo/1.2/x/sdkjs/common/sdk.js", "/office/eo/1.2/sdkjs/common/sdk.js"} {
		if w := get(p, "br"); w.Code != 404 {
			t.Errorf("%s: %d", p, w.Code)
		}
	}
}

func TestMissing(t *testing.T) {
	setup(t, "")
	if Version() != "" {
		t.Fatal("version without files")
	}
	if w := get("/office/eo/x/k/sdkjs/common/sdk.js", ""); w.Code != 404 {
		t.Fatalf("missing: %d", w.Code)
	}
}

func TestUserFonts(t *testing.T) {
	d, data := setup(t, "1.2")
	ctx := context.Background()
	// Ohne eigene Schriften gilt die Liste aus dem Bau, das Werkzeug läuft nicht.
	runFontGen = func(context.Context, string, string) error { t.Fatal("tool ran"); return nil }
	if err := ReloadFonts(ctx); err != nil || Fonts().GeneratedAt != 0 {
		t.Fatalf("empty: %v %+v", err, Fonts())
	}
	write(t, filepath.Join(data, "fonts", "sub", "Meine.TTF"), "user font")
	write(t, filepath.Join(data, "fonts", "readme.txt"), "x")
	// Ohne Werkzeug: Fehler, Liste bleibt.
	if err := ReloadFonts(ctx); err == nil || Fonts().UserFonts != 1 {
		t.Fatalf("no tool: %v %+v", err, Fonts())
	}
	write(t, filepath.Join(d, "tool", "allfontsgen"), "")
	var work string
	runFontGen = func(_ context.Context, w, out string) error {
		work = w
		if l, _ := os.Readlink(filepath.Join(w, "user")); l != filepath.Join(data, "fonts") {
			t.Errorf("user link %q", l)
		}
		write(t, filepath.Join(out, "AllFonts.js"), `"fonts/a.ttf","user/sub/Meine.TTF"`)
		write(t, filepath.Join(out, "images", "fonts_thumbnail.png"), "thumb")
		return nil
	}
	if err := ReloadFonts(ctx); err != nil {
		t.Fatal(err)
	}
	if s := Fonts(); s.UserFonts != 1 || s.GeneratedAt == 0 || s.Error != "" {
		t.Fatalf("status %+v", s)
	}
	if _, err := os.Stat(work); !os.IsNotExist(err) {
		t.Errorf("work dir left: %v", err)
	}
	if w := get("/office/eo/1.2/k/x2t/AllFonts.js", ""); !strings.Contains(w.Body.String(), "user/sub/Meine.TTF") {
		t.Fatalf("generated list: %q", w.Body.String())
	}
	if w := get("/office/eo/1.2/k/sdkjs/common/Images/fonts_thumbnail.png", ""); w.Body.String() != "thumb" {
		t.Fatalf("thumb: %q", w.Body.String())
	}
	if w := get("/office/eo/1.2/k/fonts/user/sub/Meine.TTF", ""); w.Code != 200 || w.Body.String() != "user font" || w.Header().Get("Cache-Control") != "private, no-cache" {
		t.Fatalf("user font: %d %v", w.Code, w.Header())
	}
	if w := get("/office/eo/1.2/k/fonts/user/readme.txt", ""); w.Code != 404 {
		t.Fatalf("non-font: %d", w.Code)
	}
	// Scheitert ein neuer Lauf, bleibt die letzte Liste.
	runFontGen = func(context.Context, string, string) error { return errors.New("boom") }
	if err := ReloadFonts(ctx); err == nil || Fonts().Error == "" {
		t.Fatal("error expected")
	}
	if w := get("/office/eo/1.2/k/x2t/AllFonts.js", ""); !strings.Contains(w.Body.String(), "Meine") {
		t.Fatal("previous list lost")
	}
	// Eigene Schriften weg: wieder die Liste aus dem Bau.
	os.RemoveAll(filepath.Join(data, "fonts"))
	if err := ReloadFonts(ctx); err != nil {
		t.Fatal(err)
	}
	if w := get("/office/eo/1.2/k/x2t/AllFonts.js", ""); w.Code != 404 {
		t.Fatalf("x2t list without generated one: %d", w.Code)
	}
	if w := get("/office/eo/1.2/k/sdkjs/common/AllFonts.js", ""); w.Body.String() != "built list" {
		t.Fatalf("built list: %q", w.Body.String())
	}
}
