package server

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

var testPNG = append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)

// putLogo schickt eine Datei als Körper wie die Oberfläche.
func (e *testEnv) putLogo(data []byte) (int, string) {
	e.t.Helper()
	req, _ := http.NewRequest("PUT", e.srv.URL+"/api/admin/settings/logo", bytes.NewReader(data))
	req.Header.Set(csrfHeader, "1")
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestDetectLogoType(t *testing.T) {
	webp := append([]byte("RIFF\x00\x00\x00\x00WEBP"), make([]byte, 16)...)
	cases := []struct {
		name string
		data string
		typ  string
		err  error
	}{
		{"png", string(testPNG), "image/png", nil},
		{"jpeg", "\xff\xd8\xff\xe0rest", "image/jpeg", nil},
		{"webp", string(webp), "image/webp", nil},
		{"svg", `<?xml version="1.0"?><!-- logo --><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><rect width="10" height="10" fill="#f80"/></svg>`, "image/svg+xml", nil},
		{"text als png getarnt", "hallo welt", "", errLogoType},
		{"html", "<html><body>x</body></html>", "", errLogoType},
		{"gif", "GIF89a....", "", errLogoType},
		{"svg mit skript", `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`, "", errLogoUnsafe},
		{"svg mit onload", `<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"></svg>`, "", errLogoUnsafe},
		{"svg mit javascript-link", `<svg xmlns="http://www.w3.org/2000/svg"><a href="javascript:alert(1)"><rect/></a></svg>`, "", errLogoUnsafe},
		{"svg mit foreignObject", `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><div/></foreignObject></svg>`, "", errLogoUnsafe},
		{"svg mit externem bild", `<svg xmlns="http://www.w3.org/2000/svg"><image href="https://evil.example/x.png"/></svg>`, "", errLogoUnsafe},
		{"svg mit entity", `<!DOCTYPE svg [<!ENTITY x "y">]><svg xmlns="http://www.w3.org/2000/svg">&x;</svg>`, "", errLogoUnsafe},
		{"svg mit css-url", `<svg xmlns="http://www.w3.org/2000/svg"><style>rect{fill:url(https://evil.example/a)}</style></svg>`, "", errLogoUnsafe},
	}
	for _, c := range cases {
		typ, err := detectLogoType([]byte(c.data))
		if typ != c.typ || err != c.err {
			t.Errorf("%s: %q %v, want %q %v", c.name, typ, err, c.typ, c.err)
		}
	}
}

func TestLogoRoutes(t *testing.T) {
	e, _ := newSettingsEnv(t)
	if code, _ := e.call("GET", "/api/instance/logo", nil); code != 404 {
		t.Fatalf("without logo: %d", code)
	}
	if _, body := e.call("GET", "/api/instance", nil); body["logo"] != "" {
		t.Fatalf("instance logo: %v", body["logo"])
	}
	if code, _ := e.putLogo(testPNG); code != 401 {
		t.Fatalf("anonymous put: %d", code)
	}
	secret := e.setupAdminWithTOTP()

	if code, body := e.putLogo([]byte("kein bild")); code != 400 || !strings.Contains(body, "logo_type") {
		t.Fatalf("wrong type: %d %s", code, body)
	}
	if code, body := e.putLogo([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>x</script></svg>`)); code != 400 || !strings.Contains(body, "logo_unsafe") {
		t.Fatalf("unsafe svg: %d %s", code, body)
	}
	big := append(append([]byte{}, testPNG...), make([]byte, logoMaxSize)...)
	if code, body := e.putLogo(big); code != http.StatusRequestEntityTooLarge || !strings.Contains(body, "logo_too_large") {
		t.Fatalf("too large: %d %s", code, body)
	}
	if code, body := e.putLogo(testPNG); code != 200 || !strings.Contains(body, `"logo":"`) {
		t.Fatalf("put: %d %s", code, body)
	}
	_, inst := e.call("GET", "/api/instance", nil)
	version, _ := inst["logo"].(string)
	if len(version) != 16 {
		t.Fatalf("version: %q", version)
	}

	// Auslieferung ohne Anmeldung, mit Typ, Schutz-Kopfzeilen und ETag.
	resp, err := http.Get(e.srv.URL + "/api/instance/logo?v=" + version)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	h := resp.Header
	if resp.StatusCode != 200 || !bytes.Equal(data, testPNG) || h.Get("Content-Type") != "image/png" ||
		!strings.Contains(h.Get("Content-Security-Policy"), "sandbox") || h.Get("X-Content-Type-Options") != "nosniff" ||
		!strings.Contains(h.Get("Cache-Control"), "immutable") || h.Get("ETag") != `"`+version+`"` {
		t.Fatalf("get: %d %v", resp.StatusCode, h)
	}
	req, _ := http.NewRequest("GET", e.srv.URL+"/api/instance/logo", nil)
	req.Header.Set("If-None-Match", `"`+version+`"`)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotModified || resp.Header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("etag: %d %s", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}

	// Ein neues Logo bekommt eine neue Version.
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 4"><circle cx="2" cy="2" r="2"/></svg>`)
	if code, _ := e.putLogo(svg); code != 200 {
		t.Fatalf("put svg: %d", code)
	}
	if _, inst := e.call("GET", "/api/instance", nil); inst["logo"] == version || inst["logo"] == "" {
		t.Fatalf("new version: %v", inst["logo"])
	}

	// Ein gewöhnliches Konto darf weder setzen noch entfernen.
	e.users.Create(context.Background(), "gast", "kennwort-1234", false)
	e.call("POST", "/api/logout", nil)
	e.call("POST", "/api/login", credentials{Username: "gast", Password: "kennwort-1234"})
	if code, _ := e.putLogo(testPNG); code != 403 {
		t.Fatalf("guest put: %d", code)
	}
	if code, _ := e.call("DELETE", "/api/admin/settings/logo", nil); code != 403 {
		t.Fatalf("guest delete: %d", code)
	}

	e.call("POST", "/api/logout", nil)
	// Neuer Zeitschritt, sonst gilt der Code als schon benutzt.
	e.now = e.now.Add(time.Minute)
	if code, _ := e.call("POST", "/api/login", credentials{Username: "admin", Password: "kennwort-1234", Code: e.code(secret)}); code != 200 {
		t.Fatalf("admin login: %d", code)
	}
	if code, _ := e.call("DELETE", "/api/admin/settings/logo", nil); code != 200 {
		t.Fatalf("delete: %d", code)
	}
	if code, _ := e.call("GET", "/api/instance/logo", nil); code != 404 {
		t.Fatalf("after delete: %d", code)
	}
	if _, body := e.call("GET", "/api/instance", nil); body["logo"] != "" {
		t.Fatalf("instance after delete: %v", body["logo"])
	}
}
