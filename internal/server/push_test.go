package server

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/push"
	"github.com/Bitpainter75/FerrumCloud/internal/store"
)

func TestPushRoutes(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	users := auth.NewUsers(db)
	users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	users.Create(ctx, "ben", "kennwort-1234", false)

	s := New(Options{Users: users, Sessions: auth.NewSessions(db, time.Hour), Push: push.New(db, nil)})
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	call := func(method, path string, body any) (int, map[string]any) {
		var rd io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, ts.URL+path, rd)
		req.Header.Set(csrfHeader, "1")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	if st, _ := call("GET", "/api/push/key", nil); st != 401 {
		t.Fatalf("key without sign-in: %d", st)
	}
	if st, _ := call("POST", "/api/login", credentials{Username: "ben", Password: "kennwort-1234"}); st != 200 {
		t.Fatalf("login: %d", st)
	}
	st, body := call("GET", "/api/push/key", nil)
	key, _ := body["key"].(string)
	if raw, err := base64.RawURLEncoding.DecodeString(key); st != 200 || err != nil || len(raw) != 65 {
		t.Fatalf("key: %d %v", st, body)
	}

	ua, _ := ecdh.P256().GenerateKey(nil)
	sub := map[string]string{
		"endpoint": "https://push.example.com/send/abc",
		"p256dh":   base64.RawURLEncoding.EncodeToString(ua.PublicKey().Bytes()),
		"auth":     base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{1}, 16)),
		"lang":     "de-DE",
	}
	if st, _ := call("POST", "/api/push/subscribe", sub); st != 200 {
		t.Fatalf("subscribe: %d", st)
	}
	if _, body := call("POST", "/api/push/status", map[string]string{"endpoint": sub["endpoint"]}); body["subscribed"] != true {
		t.Fatalf("status: %v", body)
	}
	bad := map[string]string{"endpoint": "http://push.example.com/x", "p256dh": sub["p256dh"], "auth": sub["auth"]}
	if st, body := call("POST", "/api/push/subscribe", bad); st != 400 || body["error"] != "invalid_subscription" {
		t.Fatalf("bad subscription: %d %v", st, body)
	}
	if st, _ := call("POST", "/api/push/unsubscribe", map[string]string{"endpoint": sub["endpoint"]}); st != 200 {
		t.Fatalf("unsubscribe: %d", st)
	}
	if _, body := call("POST", "/api/push/status", map[string]string{"endpoint": sub["endpoint"]}); body["subscribed"] != false {
		t.Fatalf("status after unsubscribe: %v", body)
	}
	// Ohne Geräte sendet der Test nichts und meldet das.
	if st, body := call("POST", "/api/push/test", nil); st != 200 || body["sent"] != float64(0) {
		t.Fatalf("test: %d %v", st, body)
	}
	// Ohne CSRF-Kopfzeile nimmt der Server kein Abo an.
	req, _ := http.NewRequest("POST", ts.URL+"/api/push/subscribe", bytes.NewReader([]byte("{}")))
	resp, _ := client.Do(req)
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatalf("subscribe without csrf header: %d", resp.StatusCode)
	}
}
