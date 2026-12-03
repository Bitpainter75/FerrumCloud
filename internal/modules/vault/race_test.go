package vault

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Bitpainter75/FerrumNix/internal/auth"
)

// callAs ruft einen Handler direkt mit dem Konto u im Kontext auf, so wie es die Anmeldung beim
// Beginn der Anfrage geladen hat (also womöglich mit einem inzwischen alten Kennwort-Hash).
func callAs(h http.HandlerFunc, u auth.User, body any) (int, map[string]any) {
	b, _ := json.Marshal(body)
	r := httptest.NewRequest("POST", "/", bytes.NewReader(b))
	r = r.WithContext(auth.WithUser(r.Context(), u))
	w := httptest.NewRecorder()
	h(w, r)
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

// TestVaultWrapRequiresCheckedPassword: ändert eine andere Sitzung das Kennwort, während eine
// Anfrage es geprüft hat, speichern Einrichten und Neu-Verpacken keine Verpackung mit dem alten
// Kennwort (sonst öffnete sich der Tresor mit dem Anmeldekennwort nicht mehr).
func TestVaultWrapRequiresCheckedPassword(t *testing.T) {
	e := newEnv(t)
	anna := e.newUser("anna")
	stale, _ := e.users.ByID(context.Background(), anna.user.ID)
	if err := e.users.SetPassword(context.Background(), anna.user.ID, "anna-new-password-1"); err != nil {
		t.Fatal(err)
	}
	setup := map[string]any{"password": anna.pw, "kdf": kdf(), "passwordWrap": blob("pw"),
		"recoverySalt": "cmVjb3Zlcnlzb2x0c2FsdA", "recoveryWrap": blob("rec"), "publicKey": "pub", "privateWrap": blob("priv")}
	if st, out := callAs(e.m.handleSetup, stale, setup); st != http.StatusConflict || out["error"] != "password_changed" {
		t.Fatalf("setup with changed password: %d %v", st, out)
	}
	if _, ok, _ := e.m.loadKeys(httptest.NewRequest("GET", "/", nil), anna.user.ID); ok {
		t.Fatal("vault must not exist")
	}

	// Mit dem aktuellen Kennwort eingerichtet, dann ändert sich das Kennwort erneut.
	current, _ := e.users.ByID(context.Background(), anna.user.ID)
	setup["password"] = "anna-new-password-1"
	if st, out := callAs(e.m.handleSetup, current, setup); st != 200 {
		t.Fatalf("setup: %d %v", st, out)
	}
	if err := e.users.SetPassword(context.Background(), anna.user.ID, "anna-third-password-1"); err != nil {
		t.Fatal(err)
	}
	rewrap := map[string]any{"password": "anna-new-password-1", "kdf": kdf(), "passwordWrap": blob("pw2")}
	if st, out := callAs(e.m.handleRewrap, current, rewrap); st != http.StatusConflict || out["error"] != "password_changed" {
		t.Fatalf("rewrap with changed password: %d %v", st, out)
	}
	k, _, _ := e.m.loadKeys(httptest.NewRequest("GET", "/", nil), anna.user.ID)
	if k.PasswordWrap != blob("pw") || !k.Stale {
		t.Fatalf("wrap must stay and remain stale: %q %v", k.PasswordWrap, k.Stale)
	}
}
