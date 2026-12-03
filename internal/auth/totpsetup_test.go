package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumNix/internal/secrets"
)

// TestConfirmTOTPOnlyActivatesCheckedSecret: zwei Sitzungen starten die Einrichtung. Die erste
// kann danach weder ihr eigenes noch das fremde Geheimnis gültig machen; die zweite ihr eigenes.
// Gültig wird nur genau das Geheimnis, dessen Code geprüft wurde.
func TestConfirmTOTPOnlyActivatesCheckedSecret(t *testing.T) {
	users, sessions := newTestDB(t)
	box, _ := secrets.New([]byte("0123456789abcdef0123456789abcdef"))
	users.SetSecrets(box)
	ctx := context.Background()
	now := time.Unix(1_800_000_000, 0)
	u, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	a, _ := sessions.Create(ctx, u.ID)
	b, _ := sessions.Create(ctx, u.ID)
	const secretA, secretB = "GEZDGNBVGY3TQOJQ", "MFRGGZDFMZTWQ2LK"
	idA, err := users.BeginTOTPSetup(ctx, u.ID, secretA, a)
	if err != nil {
		t.Fatal(err)
	}
	idB, _ := users.BeginTOTPSetup(ctx, u.ID, secretB, b)
	if idA == idB {
		t.Fatal("setup ids must differ")
	}
	codeA, _ := TOTPCode(secretA, now)
	codeB, _ := TOTPCode(secretB, now)
	for _, c := range []struct{ id, token, code string }{
		{idA, a, codeA}, {idA, a, codeB}, {idB, a, codeB}, {"", a, codeB}, {idB, "", codeB},
	} {
		if err := users.ConfirmTOTP(ctx, u.ID, c.id, c.token, c.code, now); !errors.Is(err, ErrTOTPSetupSuperseded) {
			t.Fatalf("confirm %+v: %v", c, err)
		}
	}
	if err := users.ConfirmTOTP(ctx, u.ID, idB, b, "000000", now); !errors.Is(err, ErrTOTPInvalidCode) {
		t.Fatalf("wrong code: %v", err)
	}
	if err := users.ConfirmTOTP(ctx, u.ID, idB, b, codeB, now); err != nil {
		t.Fatal(err)
	}
	got, _ := users.ByID(ctx, u.ID)
	if plain, err := users.OpenTOTP(got.TOTPSecret); err != nil || plain != secretB || !got.TOTPEnabled {
		t.Fatalf("enabled secret: %q %v", plain, err)
	}
	if _, err := sessions.Lookup(ctx, b); err != nil {
		t.Fatalf("confirming session must stay: %v", err)
	}
	if _, err := sessions.Lookup(ctx, a); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other session must end: %v", err)
	}
	if err := users.ConfirmTOTP(ctx, u.ID, idB, b, codeB, now); !errors.Is(err, ErrTOTPAlreadyEnabled) {
		t.Fatalf("again: %v", err)
	}
}

// TestChangePasswordRequiresCheckedHash: hat eine andere Sitzung das Kennwort inzwischen
// geändert, ändert eine Anfrage, die noch gegen das alte geprüft hat, nichts.
func TestChangePasswordRequiresCheckedHash(t *testing.T) {
	users, _ := newTestDB(t)
	ctx := context.Background()
	u, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	if err := users.ChangePassword(ctx, u.ID, u.PasswordHash, "kennwort-5678", "", false, nil); err != nil {
		t.Fatal(err)
	}
	if err := users.ChangePassword(ctx, u.ID, u.PasswordHash, "kennwort-9999", "", false, nil); !errors.Is(err, ErrPasswordChanged) {
		t.Fatalf("stale change: %v", err)
	}
	if got, _ := users.ByID(ctx, u.ID); !VerifyPassword("kennwort-5678", got.PasswordHash) {
		t.Fatal("first change must stay")
	}
}

// TestEnablePendingRequiresCheckedValue: das Gültigmachen verlangt genau den Wert, der geprüft
// wurde. Ersetzt eine andere Sitzung das vorgemerkte Geheimnis zwischen Prüfen und Schreiben,
// wird nichts gültig (früher wurde dann das fremde Geheimnis gültig).
func TestEnablePendingRequiresCheckedValue(t *testing.T) {
	users, _ := newTestDB(t)
	ctx := context.Background()
	u, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	users.SetPendingTOTP(ctx, u.ID, "GEZDGNBVGY3TQOJQ")
	checked, _ := users.ByID(ctx, u.ID)
	users.SetPendingTOTP(ctx, u.ID, "MFRGGZDFMZTWQ2LK")
	tx, err := users.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	err = enablePendingTx(ctx, tx, u.ID, checked.TOTPPending, 1, "")
	tx.Rollback()
	if !errors.Is(err, ErrTOTPSetupSuperseded) {
		t.Fatalf("stale pending value enabled: %v", err)
	}
	if got, _ := users.ByID(ctx, u.ID); got.TOTPEnabled {
		t.Fatal("no secret may be enabled")
	}
}
