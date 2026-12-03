package auth

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/Bitpainter75/FerrumNix/internal/secrets"
)

func testBox(t *testing.T) *secrets.Box {
	t.Helper()
	box, err := secrets.New([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	return box
}

func rawTOTP(t *testing.T, users *Users, id int64) (secret, pending string) {
	t.Helper()
	if err := users.db.QueryRow("SELECT totp_secret, totp_pending FROM users WHERE id = ?", id).Scan(&secret, &pending); err != nil {
		t.Fatal(err)
	}
	return secret, pending
}

func TestTOTPSecretIsStoredSealed(t *testing.T) {
	users, _, _ := newGroupsDB(t)
	users.SetSecrets(testBox(t))
	ctx := context.Background()
	u, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	if err := users.SetPendingTOTP(ctx, u.ID, "GEZDGNBVGY3TQOJQ"); err != nil {
		t.Fatal(err)
	}
	_, pending := rawTOTP(t, users, u.ID)
	if !strings.HasPrefix(pending, "v1:") || strings.Contains(pending, "GEZDGNBVGY3TQOJQ") {
		t.Fatalf("pending secret stored in plain text: %q", pending)
	}
	if err := users.EnableTOTP(ctx, u.ID, 1, ""); err != nil {
		t.Fatal(err)
	}
	secret, _ := rawTOTP(t, users, u.ID)
	if !strings.HasPrefix(secret, "v1:") {
		t.Fatalf("secret stored in plain text: %q", secret)
	}
	u, _ = users.ByID(ctx, u.ID)
	plain, err := users.OpenTOTP(u.TOTPSecret)
	if err != nil || plain != "GEZDGNBVGY3TQOJQ" {
		t.Fatalf("open: %q %v", plain, err)
	}

	// Ohne Box (oder mit anderem Schlüssel) lässt sich der Wert nicht öffnen.
	other := NewUsers(users.db)
	if _, err := other.OpenTOTP(u.TOTPSecret); !errors.Is(err, ErrSecretUnavailable) {
		t.Fatalf("without box: %v", err)
	}
	wrong, _ := secrets.New([]byte("ffffffffffffffffffffffffffffffff"))
	other.SetSecrets(wrong)
	if _, err := other.OpenTOTP(u.TOTPSecret); !errors.Is(err, ErrSecretUnavailable) {
		t.Fatalf("wrong key: %v", err)
	}
}

func TestSealPlainTOTP(t *testing.T) {
	users, _, _ := newGroupsDB(t)
	ctx := context.Background()
	a, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	b, _ := users.Create(ctx, "bert", "kennwort-1234", false)
	c, _ := users.Create(ctx, "carla", "kennwort-1234", false)
	// Stand vor der Verschlüsselung: Klartext in der Datenbank.
	users.db.Exec("UPDATE users SET totp_secret = 'GEZDGNBVGY3TQOJQ', totp_enabled = 1 WHERE id = ?", a.ID)
	users.db.Exec("UPDATE users SET totp_pending = 'MFRGGZDFMZTWQ2LK' WHERE id = ?", b.ID)

	users.SetSecrets(testBox(t))
	n, err := users.SealPlainTOTP(ctx)
	if err != nil || n != 2 {
		t.Fatalf("seal: %d %v", n, err)
	}
	for id, want := range map[int64]string{a.ID: "GEZDGNBVGY3TQOJQ", b.ID: "MFRGGZDFMZTWQ2LK"} {
		secret, pending := rawTOTP(t, users, id)
		stored := secret
		if stored == "" {
			stored = pending
		}
		if !strings.HasPrefix(stored, "v1:") {
			t.Fatalf("account %d still plain: %q", id, stored)
		}
		if got, err := users.OpenTOTP(stored); err != nil || got != want {
			t.Fatalf("account %d: %q %v", id, got, err)
		}
	}
	if s, p := rawTOTP(t, users, c.ID); s != "" || p != "" {
		t.Fatalf("account without totp changed: %q %q", s, p)
	}
	// Ein zweiter Lauf ändert nichts mehr.
	if n, err := users.SealPlainTOTP(ctx); err != nil || n != 0 {
		t.Fatalf("second run: %d %v", n, err)
	}
	// Alte Klartextwerte gelten bis zum Umschlüsseln weiter.
	if got, _ := NewUsers(users.db).OpenTOTP("GEZDGNBVGY3TQOJQ"); got != "GEZDGNBVGY3TQOJQ" {
		t.Fatalf("plain value: %q", got)
	}
}

func TestNormalizeRecoveryCode(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"abcde-fghjk", "abcdefghjk", true},
		{"ABCDE-FGHJK", "abcdefghjk", true},
		{" abcde fghjk ", "abcdefghjk", true},
		{"abcdefghjk", "abcdefghjk", true},
		{"123456", "", false},
		{"abcde-fghj", "", false},
		{"abcde-fghjkm", "", false},
		{"abcde-fghj1", "", false}, // 1 ist nicht im Alphabet
		{"abcde-fghjo", "", false}, // o auch nicht
		{"", "", false},
	}
	for _, c := range cases {
		got, ok := NormalizeRecoveryCode(c.in)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("%q: got %q %v, want %q %v", c.in, got, ok, c.want, c.ok)
		}
	}
	if IsRecoveryCode("123456") {
		t.Fatal("a TOTP code must not look like a recovery code")
	}
}

func TestRecoveryCodes(t *testing.T) {
	users, _, _ := newGroupsDB(t)
	users.SetSecrets(testBox(t))
	ctx := context.Background()
	u, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	other, _ := users.Create(ctx, "bert", "kennwort-1234", false)

	if left, total, _ := users.RecoveryStatus(ctx, u.ID); left != 0 || total != 0 {
		t.Fatalf("fresh account: %d %d", left, total)
	}
	codes, err := users.NewRecoveryCodes(ctx, u.ID)
	if err != nil || len(codes) != RecoveryCodeCount {
		t.Fatalf("codes: %v %v", codes, err)
	}
	format := regexp.MustCompile(`^[abcdefghjkmnpqrstuvwxyz23456789]{5}-[abcdefghjkmnpqrstuvwxyz23456789]{5}$`)
	seen := map[string]bool{}
	for _, c := range codes {
		if !format.MatchString(c) || seen[c] {
			t.Fatalf("bad or duplicate code %q", c)
		}
		seen[c] = true
	}
	// Gespeichert ist kein Code im Klartext.
	var stored string
	users.db.QueryRow("SELECT group_concat(hash) FROM recovery_codes").Scan(&stored)
	for _, c := range codes {
		if n, _ := NormalizeRecoveryCode(c); strings.Contains(stored, n) {
			t.Fatal("code stored in plain text")
		}
	}

	// Ein Code gilt nur für sein Konto.
	if _, ok, _ := users.UseRecoveryCode(ctx, other.ID, codes[0]); ok {
		t.Fatal("code accepted for another account")
	}
	left, ok, err := users.UseRecoveryCode(ctx, u.ID, strings.ToUpper(strings.ReplaceAll(codes[0], "-", "")))
	if err != nil || !ok || left != RecoveryCodeCount-1 {
		t.Fatalf("use: %d %v %v", left, ok, err)
	}
	if _, ok, _ := users.UseRecoveryCode(ctx, u.ID, codes[0]); ok {
		t.Fatal("code accepted twice")
	}
	if _, ok, _ := users.UseRecoveryCode(ctx, u.ID, "aaaaa-aaaaa"); ok {
		t.Fatal("unknown code accepted")
	}

	// Gleichzeitig mit demselben Code: genau eine Anfrage kommt durch.
	var wg sync.WaitGroup
	var mu sync.Mutex
	wins := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, ok, err := users.UseRecoveryCode(ctx, u.ID, codes[1]); err == nil && ok {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("concurrent use: %d winners", wins)
	}

	// Neue Codes machen die alten ungültig.
	fresh, _ := users.NewRecoveryCodes(ctx, u.ID)
	if _, ok, _ := users.UseRecoveryCode(ctx, u.ID, codes[2]); ok {
		t.Fatal("old code still valid after renewal")
	}
	if left, total, _ := users.RecoveryStatus(ctx, u.ID); left != RecoveryCodeCount || total != RecoveryCodeCount {
		t.Fatalf("after renewal: %d %d", left, total)
	}

	// Zurücksetzen des zweiten Faktors löscht die Codes.
	users.SetPendingTOTP(ctx, u.ID, "GEZDGNBVGY3TQOJQ")
	users.EnableTOTP(ctx, u.ID, 1, "")
	if err := users.ResetTOTP(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, total, _ := users.RecoveryStatus(ctx, u.ID); total != 0 {
		t.Fatalf("codes survive reset: %d", total)
	}
	if _, ok, _ := users.UseRecoveryCode(ctx, u.ID, fresh[0]); ok {
		t.Fatal("code valid after reset")
	}

	// Konto löschen nimmt die Codes mit.
	users.NewRecoveryCodes(ctx, other.ID)
	if err := users.Delete(ctx, other.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	users.db.QueryRow("SELECT COUNT(*) FROM recovery_codes WHERE user_id = ?", other.ID).Scan(&n)
	if n != 0 {
		t.Fatalf("codes survive account deletion: %d", n)
	}
	if _, err := users.NewRecoveryCodes(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing account: %v", err)
	}
}

func TestRecoveryCodesWithoutBox(t *testing.T) {
	users, _, _ := newGroupsDB(t)
	ctx := context.Background()
	u, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	codes, _ := users.NewRecoveryCodes(ctx, u.ID)
	if _, ok, err := users.UseRecoveryCode(ctx, u.ID, codes[3]); err != nil || !ok {
		t.Fatalf("without box: %v %v", ok, err)
	}
}
