package server

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Bitpainter75/FerrumNix/internal/auth"
)

// TestLoginSuccessKeepsOtherFailures: eine erfolgreiche Anmeldung mit dem eigenen Konto setzt
// Fehlversuche desselben Absenders gegen andere Konten nicht zurück.
func TestLoginSuccessKeepsOtherFailures(t *testing.T) {
	e := newEnv(t)
	e.call("POST", "/api/setup", credentials{Username: "admin", Password: "kennwort-1234"})
	if _, err := e.users.Create(t.Context(), "gast", "gast-kennwort-1", false); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		e.call("POST", "/api/login", credentials{Username: "admin", Password: "falsch-falsch"})
	}
	if st, _ := e.call("POST", "/api/login", credentials{Username: "gast", Password: "gast-kennwort-1"}); st != http.StatusOK {
		t.Fatalf("own login: %d", st)
	}
	e.call("POST", "/api/logout", nil)
	e.call("POST", "/api/login", credentials{Username: "admin", Password: "falsch-falsch"})
	if st, body := e.call("POST", "/api/login", credentials{Username: "admin", Password: "kennwort-1234"}); st != 429 || body["error"] != "too_many_attempts" {
		t.Fatalf("after five failures with a success in between: %d %v", st, body)
	}
}

// TestLoginAccountLimitAcrossSenders: Fehlversuche gegen ein Konto aus vielen Absendern sperren
// das Konto eine Zeit lang, auch wenn jeder Absender unter seiner Grenze bleibt. Andere Konten
// bleiben erreichbar.
func TestLoginAccountLimitAcrossSenders(t *testing.T) {
	e := newEnv(t)
	e.s.o.TrustProxy = true
	e.call("POST", "/api/setup", credentials{Username: "admin", Password: "kennwort-1234"})
	if _, err := e.users.Create(t.Context(), "gast", "gast-kennwort-1", false); err != nil {
		t.Fatal(err)
	}
	login := func(ip, user, pw string) int {
		e.from = ip
		defer func() { e.from = "" }()
		st, _ := e.call("POST", "/api/login", credentials{Username: user, Password: pw})
		return st
	}
	// Grenze je Konto ist ein Vielfaches der Grenze je Absender (5 im Test).
	for i := 0; i < 5*auth.AccountLimitFactor; i++ {
		if st := login(fmt.Sprintf("10.0.0.%d", 1+i/4), "ADMIN", "falsch-falsch"); st != 401 {
			t.Fatalf("attempt %d: %d", i, st)
		}
	}
	if st := login("10.9.9.9", "admin", "kennwort-1234"); st != 429 {
		t.Fatalf("account not limited: %d", st)
	}
	if st := login("10.9.9.9", "gast", "gast-kennwort-1"); st != 200 {
		t.Fatalf("other account blocked: %d", st)
	}
}
