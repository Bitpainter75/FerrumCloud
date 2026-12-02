package vault

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"sort"
	"testing"
)

// --- kleiner CBOR-Schreiber und Software-Authenticator für die Tests ---

func cborHead(major byte, n uint64) []byte {
	switch {
	case n < 24:
		return []byte{major<<5 | byte(n)}
	case n < 256:
		return []byte{major<<5 | 24, byte(n)}
	case n < 65536:
		return []byte{major<<5 | 25, byte(n >> 8), byte(n)}
	}
	b := []byte{major<<5 | 26, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(b[1:], uint32(n))
	return b
}

func cborEnc(v any) []byte {
	switch x := v.(type) {
	case int:
		if x >= 0 {
			return cborHead(0, uint64(x))
		}
		return cborHead(1, uint64(-1-x))
	case []byte:
		return append(cborHead(2, uint64(len(x))), x...)
	case string:
		return append(cborHead(3, uint64(len(x))), x...)
	case map[any]any:
		keys := make([]any, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return fmt.Sprint(keys[i]) < fmt.Sprint(keys[j]) })
		out := cborHead(5, uint64(len(x)))
		for _, k := range keys {
			out = append(out, cborEnc(k)...)
			out = append(out, cborEnc(x[k])...)
		}
		return out
	}
	panic(fmt.Sprintf("cbor %T", v))
}

type softAuth struct {
	key    *ecdsa.PrivateKey
	credID []byte
	rpID   string
	origin string
	count  uint32
	noUV   bool
}

func newSoftAuth(t *testing.T) *softAuth {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := make([]byte, 32)
	rand.Read(id)
	return &softAuth{key: k, credID: id, rpID: "localhost", origin: "http://localhost:5173"}
}

func (a *softAuth) flags(extra byte) byte {
	f := byte(flagUP) | extra
	if !a.noUV {
		f |= flagUV
	}
	return f
}

func (a *softAuth) authData(attested bool) []byte {
	h := sha256.Sum256([]byte(a.rpID))
	out := append([]byte(nil), h[:]...)
	var ext byte
	if attested {
		ext = flagAT
	}
	out = append(out, a.flags(ext))
	c := make([]byte, 4)
	binary.BigEndian.PutUint32(c, a.count)
	out = append(out, c...)
	if attested {
		out = append(out, make([]byte, 16)...)
		l := make([]byte, 2)
		binary.BigEndian.PutUint16(l, uint16(len(a.credID)))
		out = append(out, l...)
		out = append(out, a.credID...)
		x := a.key.PublicKey.X.FillBytes(make([]byte, 32))
		y := a.key.PublicKey.Y.FillBytes(make([]byte, 32))
		out = append(out, cborEnc(map[any]any{1: 2, 3: -7, -1: 1, -2: x, -3: y})...)
	}
	return out
}

func (a *softAuth) clientData(typ, challenge string) []byte {
	b, _ := json.Marshal(map[string]any{"type": typ, "challenge": challenge, "origin": a.origin, "crossOrigin": false})
	return b
}

func (a *softAuth) create(challenge string) (cdj, att []byte) {
	cdj = a.clientData("webauthn.create", challenge)
	att = cborEnc(map[any]any{"fmt": "none", "attStmt": map[any]any{}, "authData": a.authData(true)})
	return
}

func (a *softAuth) get(challenge string) map[string]string {
	a.count++
	cdj := a.clientData("webauthn.get", challenge)
	ad := a.authData(false)
	h := sha256.Sum256(cdj)
	d := sha256.Sum256(append(append([]byte(nil), ad...), h[:]...))
	sig, _ := ecdsa.SignASN1(rand.Reader, a.key, d[:])
	return map[string]string{"credentialId": b64.EncodeToString(a.credID), "clientDataJSON": b64.EncodeToString(cdj),
		"authenticatorData": b64.EncodeToString(ad), "signature": b64.EncodeToString(sig)}
}

func (c *client) registerPasskey(a *softAuth, label string) (int, map[string]any) {
	c.e.t.Helper()
	st, out := c.v("POST", "/passkeys/register/begin", map[string]any{})
	if st != 200 {
		return st, out
	}
	cdj, att := a.create(out["challenge"].(string))
	return c.v("POST", "/passkeys", map[string]any{"password": c.pw, "rpId": a.rpID, "label": label,
		"clientDataJSON": b64.EncodeToString(cdj), "attestationObject": b64.EncodeToString(att),
		"credentialId": b64.EncodeToString(a.credID), "prfSalt": "cHJmc2FsdHByZnNhbHQ", "wrap": blob("pk")})
}

func (c *client) passkeyUnlock(a *softAuth) (int, map[string]any) {
	c.e.t.Helper()
	st, out := c.v("POST", "/passkeys/unlock/begin", map[string]any{"rpId": a.rpID})
	if st != 200 {
		return st, out
	}
	return c.v("POST", "/passkeys/unlock", a.get(out["challenge"].(string)))
}

func TestPasskeyRegisterAndUnlock(t *testing.T) {
	e := newEnv(t)
	anna := e.newUser("anna")
	ben := e.newUser("ben")
	a := newSoftAuth(t)
	if st, _ := anna.registerPasskey(a, "Handy"); st != 404 {
		t.Fatalf("passkey without vault: %d", st)
	}
	anna.setup()
	ben.setup()

	// Falsches Kennwort.
	st, out := anna.v("POST", "/passkeys/register/begin", map[string]any{})
	cdj, att := a.create(out["challenge"].(string))
	st, out = anna.v("POST", "/passkeys", map[string]any{"password": "wrong", "rpId": a.rpID, "label": "x",
		"clientDataJSON": b64.EncodeToString(cdj), "attestationObject": b64.EncodeToString(att), "prfSalt": "cHJmc2FsdHByZnNhbHQ", "wrap": blob("pk")})
	if st != 401 {
		t.Fatalf("wrong password: %d %v", st, out)
	}
	// Ohne Nutzerprüfung abgewiesen.
	a.noUV = true
	if st, _ := anna.registerPasskey(a, "Handy"); st != 400 {
		t.Fatalf("without uv: %d", st)
	}
	a.noUV = false
	// Fremde Herkunft abgewiesen.
	a.origin = "https://evil.example"
	if st, _ := anna.registerPasskey(a, "Handy"); st != 400 {
		t.Fatalf("foreign origin: %d", st)
	}
	a.origin = "http://localhost:5173"
	// Challenge nur einmal: die Registrierung ohne neue Challenge scheitert.
	st, out = anna.v("POST", "/passkeys", map[string]any{"password": anna.pw, "rpId": a.rpID, "label": "x",
		"clientDataJSON": b64.EncodeToString(cdj), "attestationObject": b64.EncodeToString(att), "prfSalt": "cHJmc2FsdHByZnNhbHQ", "wrap": blob("pk")})
	if st != 400 {
		t.Fatalf("stale challenge: %d %v", st, out)
	}
	if st, out := anna.registerPasskey(a, "Handy"); st != 200 || out["label"] != "Handy" {
		t.Fatalf("register: %d %v", st, out)
	}
	if st, out := anna.registerPasskey(a, "Handy"); st != 409 || out["error"] != "passkey_exists" {
		t.Fatalf("duplicate: %d %v", st, out)
	}
	_, out = anna.v("GET", "/passkeys", nil)
	list := out["passkeys"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["rpId"] != "localhost" {
		t.Fatalf("list: %v", out)
	}
	pkID := int(list[0].(map[string]any)["id"].(float64))

	// Entsperren gibt Verpackungen und die des Passkeys heraus.
	st, out = anna.passkeyUnlock(a)
	if st != 200 || out["passkey"].(map[string]any)["wrap"] != blob("pk") || out["material"].(map[string]any)["passwordWrap"] != blob("pw") {
		t.Fatalf("unlock: %d %v", st, out)
	}
	_, out = anna.v("GET", "/passkeys", nil)
	if out["passkeys"].([]any)[0].(map[string]any)["lastUsedAt"] == float64(0) {
		t.Fatal("last used not set")
	}
	// Wiederholte Antwort: Challenge verbraucht.
	_, begin := anna.v("POST", "/passkeys/unlock/begin", map[string]any{"rpId": a.rpID})
	resp := a.get(begin["challenge"].(string))
	if st, _ := anna.v("POST", "/passkeys/unlock", resp); st != 200 {
		t.Fatalf("unlock 2: %d", st)
	}
	if st, _ := anna.v("POST", "/passkeys/unlock", resp); st != 401 {
		t.Fatalf("replay: %d", st)
	}
	// Falsche Signatur.
	_, begin = anna.v("POST", "/passkeys/unlock/begin", map[string]any{"rpId": a.rpID})
	resp = a.get(begin["challenge"].(string))
	resp["signature"] = b64.EncodeToString([]byte("nope"))
	if st, _ := anna.v("POST", "/passkeys/unlock", resp); st != 401 {
		t.Fatalf("bad signature: %d", st)
	}
	// Zähler fällt zurück: kopierter Schlüssel.
	a.count = 1
	if st, _ := anna.passkeyUnlock(a); st != 401 {
		t.Fatalf("sign count regression: %d", st)
	}
	a.count = 100
	// Ein Kennwort vom Administrator ändert nichts am Passkey.
	if err := e.users.SetPassword(t.Context(), anna.user.ID, "admin-set-password-1"); err != nil {
		t.Fatal(err)
	}
	if u, err := e.users.ByID(t.Context(), anna.user.ID); err == nil {
		anna = e.login(u, "admin-set-password-1")
	}
	if st, out := anna.passkeyUnlock(a); st != 200 || out["material"].(map[string]any)["passwordStale"] != true {
		t.Fatalf("after admin reset: %d %v", st, out)
	}

	// Die Hürde mit dem Code gilt für Passkeys nicht.
	enableTOTP(t, e, anna.user.ID)
	if st, _ := anna.v("PUT", "/settings", map[string]any{"requireTotp": true}); st != 200 {
		t.Fatal("require totp")
	}
	if st, _ := anna.v("POST", "/unlock", map[string]string{}); st != 401 {
		t.Fatal("password unlock without code")
	}
	if st, _ := anna.passkeyUnlock(a); st != 200 {
		t.Fatalf("passkey with totp gate: %d", st)
	}
	// Fremde: ben kennt annas Passkey nicht, darf ihn nicht löschen.
	_, begin = ben.v("POST", "/passkeys/unlock/begin", map[string]any{})
	if begin["error"] != "no_passkey" {
		t.Fatalf("ben begin: %v", begin)
	}
	if st, _ := ben.v("DELETE", fmt.Sprintf("/passkeys/%d", pkID), nil); st != 404 {
		t.Fatalf("foreign delete: %d", st)
	}
	bb := newSoftAuth(t)
	if st, _ := ben.registerPasskey(bb, "Ben"); st != 200 {
		t.Fatal("ben register")
	}
	_, begin = ben.v("POST", "/passkeys/unlock/begin", map[string]any{})
	if st, out := ben.v("POST", "/passkeys/unlock", a.get(begin["challenge"].(string))); st != 404 || out["error"] != "passkey_unknown" {
		t.Fatalf("anna's passkey for ben: %d %v", st, out)
	}
	if st, _ := anna.v("DELETE", fmt.Sprintf("/passkeys/%d", pkID), nil); st != 200 {
		t.Fatal("delete")
	}
	if st, _ := anna.v("POST", "/passkeys/unlock/begin", map[string]any{}); st != 404 {
		t.Fatal("after delete")
	}
}

func TestPasskeyLimitAndVaultDelete(t *testing.T) {
	e := newEnv(t)
	anna := e.newUser("anna")
	anna.setup()
	for i := 0; i < MaxPasskeys; i++ {
		if st, out := anna.registerPasskey(newSoftAuth(t), fmt.Sprintf("Gerät %d", i)); st != 200 {
			t.Fatalf("register %d: %d %v", i, st, out)
		}
	}
	if st, out := anna.v("POST", "/passkeys/register/begin", map[string]any{}); st != 409 || out["error"] != "too_many_passkeys" {
		t.Fatalf("limit: %d %v", st, out)
	}
	if ok, err := e.m.ResetVault(t.Context(), anna.user.ID); !ok || err != nil {
		t.Fatal("reset", err)
	}
	var n int
	e.db.QueryRow("SELECT COUNT(*) FROM vault_passkeys").Scan(&n)
	if n != 0 {
		t.Fatalf("passkeys left after vault delete: %d", n)
	}
	// Konto löschen räumt über den Tresor ab.
	anna.setup()
	anna.registerPasskey(newSoftAuth(t), "x")
	if err := e.users.Delete(t.Context(), anna.user.ID); err != nil {
		t.Fatal(err)
	}
	e.db.QueryRow("SELECT COUNT(*) FROM vault_passkeys").Scan(&n)
	if n != 0 {
		t.Fatalf("passkeys left after account delete: %d", n)
	}
}

func TestOriginAllowed(t *testing.T) {
	for _, c := range []struct {
		origin, rp string
		ok         bool
	}{
		{"https://cloud.example.org", "cloud.example.org", true},
		{"https://cloud.example.org:8443", "cloud.example.org", true},
		{"https://a.cloud.example.org", "cloud.example.org", true},
		{"https://evilcloud.example.org", "cloud.example.org", false},
		{"http://cloud.example.org", "cloud.example.org", false},
		{"http://localhost:8080", "localhost", true},
		{"https://cloud.example.org/x", "cloud.example.org", false},
	} {
		if got := originAllowed(c.origin, c.rp); got != c.ok {
			t.Errorf("%s %s: %v", c.origin, c.rp, got)
		}
	}
}
