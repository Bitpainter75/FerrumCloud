package server

import (
	"net/http"
	"net/http/cookiejar"
	"testing"
)

// withClient führt fn mit einem anderen Browser (eigene Sitzung) aus; danach gilt e.client wieder.
func (e *testEnv) withClient(c *http.Client, fn func()) {
	old := e.client
	e.client = c
	defer func() { e.client = old }()
	fn()
}

func newClient() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}
}

// TestTOTPEnableEndsSessionsWithoutSecondFactor: eine Sitzung, die nur mit Kennwort entstand,
// wird nicht dadurch voll gültig, dass in einer anderen Sitzung der zweite Faktor eingerichtet
// wird. Die einrichtende Sitzung gilt als bestätigt, alle anderen enden.
func TestTOTPEnableEndsSessionsWithoutSecondFactor(t *testing.T) {
	e := newEnv(t)
	e.call("POST", "/api/setup", credentials{Username: "admin", Password: "kennwort-1234"})
	other := newClient()
	e.withClient(other, func() {
		if st, _ := e.call("POST", "/api/login", credentials{Username: "admin", Password: "kennwort-1234"}); st != 200 {
			t.Fatalf("login other: %d", st)
		}
		if st, body := e.call("GET", "/api/modules", nil); st != 403 || body["error"] != "totp_setup_required" {
			t.Fatalf("other before totp: %d %v", st, body)
		}
	})

	e.setupAdminWithTOTPAgain()
	if st, _ := e.call("GET", "/api/modules", nil); st != 200 {
		t.Fatalf("enabling session: %d", st)
	}
	e.withClient(other, func() {
		if st, _ := e.call("GET", "/api/modules", nil); st != 401 {
			t.Fatalf("other session after totp enabled elsewhere: %d", st)
		}
		if st, _ := e.call("GET", "/api/me", nil); st != 401 {
			t.Fatalf("other session /api/me: %d", st)
		}
	})
}

// TestResetTOTPEndsSessions: wird der zweite Faktor zurückgesetzt (Verlust des Telefons), enden
// alle Sitzungen des Kontos.
func TestResetTOTPEndsSessions(t *testing.T) {
	e := newEnv(t)
	e.setupAdminWithTOTP()
	u, err := e.users.ByName(t.Context(), "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.users.ResetTOTP(t.Context(), u.ID); err != nil {
		t.Fatal(err)
	}
	if st, _ := e.call("GET", "/api/me", nil); st != 401 {
		t.Fatalf("session after totp reset: %d", st)
	}
}
