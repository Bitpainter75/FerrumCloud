package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumNix/internal/auth"
	"github.com/Bitpainter75/FerrumNix/internal/secrets"
)

// restart baut den Server neu auf derselben Datenbank auf, mit einer frischen Box aus demselben
// Schlüssel, wie nach einem Neustart des Containers. Cookies bleiben im Browser.
func (e *testEnv) restart(key []byte) {
	e.t.Helper()
	box, err := secrets.New(key)
	if err != nil {
		e.t.Fatal(err)
	}
	users := auth.NewUsers(e.db)
	users.SetSecrets(box)
	if _, err := users.SealPlainTOTP(e.t.Context()); err != nil {
		e.t.Fatal(err)
	}
	e.users = users
	s := New(Options{
		Users:    users,
		Sessions: auth.NewSessions(e.db, time.Hour),
		Limiter:  auth.NewLimiter(5, time.Minute),
		Modules:  e.s.o.Modules,
		Notify:   e.notify,
		Static:   e.s.o.Static,
		Now:      func() time.Time { return e.now },
		Diag:     e.diag,
	})
	e.s = s
	e.srv.Close()
	e.srv = httptest.NewServer(s.Handler())
	e.t.Cleanup(e.srv.Close)
}

// Der ganze Ablauf, wie ihn ein Konto erlebt: einrichten, bestätigen, abmelden, mit Code und mit
// Wiederherstellungscode anmelden, Kennwort ändern, Server neu starten. Jeder richtige Code muss
// durchgehen, jeder schon verbrauchte nicht.
func TestSecondFactorFullFlow(t *testing.T) {
	e := newEnv(t)
	key := []byte("0123456789abcdef0123456789abcdef")
	secret, codes := e.setupWithCodes()
	pw := "kennwort-1234"

	login := func(step, password, code string, want int) map[string]any {
		t.Helper()
		e.call("POST", "/api/logout", nil)
		st, body := e.call("POST", "/api/login", credentials{Username: "admin", Password: password, Code: code})
		if st != want {
			t.Fatalf("%s: %d %v", step, st, body)
		}
		return body
	}
	next := func() { e.now = e.now.Add(30 * time.Second) }

	// Ohne Code meldet der Server, dass er einen braucht.
	if body := login("password only", pw, "", 401); body["error"] != "totp_required" {
		t.Fatalf("password only: %v", body)
	}
	next()
	login("totp", pw, e.code(secret), 200)
	// Derselbe Code im selben Fenster gilt nicht noch einmal, der nächste schon.
	if body := login("totp reused", pw, e.code(secret), 401); body["error"] != "invalid_code" {
		t.Fatalf("reused: %v", body)
	}
	next()
	login("totp next window", pw, e.code(secret), 200)
	login("recovery", pw, codes[0], 200)

	// Kennwort ändern (bestätigt mit einem Code), danach mit neuem Kennwort und Code.
	next()
	if st, body := e.call("POST", "/api/me/password", map[string]any{
		"oldPassword": pw, "newPassword": "neues-kennwort-5678", "code": e.code(secret),
	}); st != 200 {
		t.Fatalf("change password: %d %v", st, body)
	}
	pw = "neues-kennwort-5678"
	next()
	login("totp after password change", pw, e.code(secret), 200)
	login("recovery after password change", pw, codes[1], 200)

	// Neustart: frische Box aus demselben Schlüssel.
	e.restart(key)
	next()
	login("totp after restart", pw, e.code(secret), 200)
	login("recovery after restart", pw, codes[2], 200)
	if body := login("recovery reused after restart", pw, codes[0], 401); body["error"] != "invalid_code" {
		t.Fatalf("recovery reused: %v", body)
	}
	// Eine Uhr, die ein Fenster nachgeht oder vorgeht, sperrt nicht aus.
	next()
	c, _ := auth.TOTPCode(secret, e.now.Add(30*time.Second))
	login("totp clock ahead", pw, c, 200)
	next()
	next()
	next()
	c, _ = auth.TOTPCode(secret, e.now.Add(-30*time.Second))
	login("totp clock behind", pw, c, 200)

	// Danach gilt die Sitzung (bestätigt mit dem zweiten Faktor).
	if st, _ := e.call("GET", "/api/me", nil); st != http.StatusOK {
		t.Fatalf("me after login: %d", st)
	}
}
