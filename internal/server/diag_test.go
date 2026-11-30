package server

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func (e *testEnv) get(path string) (int, string) {
	e.t.Helper()
	resp, err := e.client.Get(e.srv.URL + path)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(data)
}

func TestDiagRoutes(t *testing.T) {
	e := newEnv(t)
	dir := e.diag.Dir()
	os.WriteFile(filepath.Join(dir, "hang-20261129-120000.txt"), []byte("stapel"), 0o640)
	os.WriteFile(filepath.Join(dir, "anderes.txt"), []byte("nicht zeigen"), 0o640)

	// Ohne Anmeldung nichts.
	if code, _ := e.get("/api/admin/diag"); code != 401 {
		t.Fatalf("anonymous: %d", code)
	}

	e.setupAdminWithTOTP()
	code, body := e.call("GET", "/api/admin/diag", nil)
	if code != 200 {
		t.Fatalf("diag: %d", code)
	}
	files, _ := body["files"].([]any)
	if len(files) != 1 || files[0].(map[string]any)["name"] != "hang-20261129-120000.txt" {
		t.Fatalf("files %v", body["files"])
	}
	if code, text := e.get("/api/admin/diag/file?name=hang-20261129-120000.txt"); code != 200 || text != "stapel" {
		t.Fatalf("download: %d %q", code, text)
	}
	for _, bad := range []string{"anderes.txt", "../ferrumnix.db", "..%2Fsecret.key", "/etc/passwd"} {
		if code, _ := e.get("/api/admin/diag/file?name=" + bad); code != 404 {
			t.Fatalf("download %q: %d", bad, code)
		}
	}
	if code, text := e.get("/api/admin/diag/stacks"); code != 200 || !strings.Contains(text, "goroutine") {
		t.Fatalf("stacks: %d", code)
	}
	code, body = e.call("POST", "/api/admin/diag/stacks", nil)
	if code != 200 || !strings.HasPrefix(body["name"].(string), "hang-") {
		t.Fatalf("dump: %d %v", code, body)
	}
	if code, _ := e.call("DELETE", "/api/admin/diag/file?name=hang-20261129-120000.txt", nil); code != 200 {
		t.Fatalf("delete: %d", code)
	}
	if code, _ := e.call("DELETE", "/api/admin/diag/file?name=anderes.txt", nil); code != 404 {
		t.Fatalf("delete other: %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "anderes.txt")); err != nil {
		t.Fatal("other file removed")
	}

	// Ein gewöhnliches Konto bekommt 403.
	e.users.Create(t.Context(), "gast", "kennwort-1234", false)
	e.call("POST", "/api/logout", nil)
	e.call("POST", "/api/login", credentials{Username: "gast", Password: "kennwort-1234"})
	for _, p := range []string{"/api/admin/diag", "/api/admin/diag/stacks", "/api/admin/diag/file?name=crash.txt"} {
		if code, _ := e.get(p); code != http.StatusForbidden {
			t.Fatalf("guest %s: %d", p, code)
		}
	}
}
