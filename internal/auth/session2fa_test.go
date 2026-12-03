package auth

import (
	"context"
	"errors"
	"testing"
)

// TestSessionsSecondFactor: für ein Konto mit zweitem Faktor gilt nur eine Sitzung, die mit ihm
// bestätigt wurde. Einrichten bestätigt die eigene Sitzung und beendet alle anderen.
func TestSessionsSecondFactor(t *testing.T) {
	users, sessions := newTestDB(t)
	ctx := context.Background()
	u, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	mine, _ := sessions.Create(ctx, u.ID)
	other, _ := sessions.Create(ctx, u.ID)
	if _, err := sessions.Lookup(ctx, other); err != nil {
		t.Fatalf("session without second factor before enabling: %v", err)
	}
	users.SetPendingTOTP(ctx, u.ID, "GEZDGNBVGY3TQOJQ")
	if err := users.EnableTOTP(ctx, u.ID, 1, mine); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.Lookup(ctx, mine); err != nil {
		t.Fatalf("enabling session ended: %v", err)
	}
	if _, err := sessions.Lookup(ctx, other); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other session survived: %v", err)
	}
	// Eine neue Sitzung ohne Bestätigung gilt nicht, eine bestätigte schon.
	plain, _ := sessions.Create(ctx, u.ID)
	if _, err := sessions.Lookup(ctx, plain); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unconfirmed session accepted: %v", err)
	}
	confirmed, _ := sessions.CreateWithTTL(ctx, u.ID, 0, true)
	if _, err := sessions.Lookup(ctx, confirmed); err != nil {
		t.Fatalf("confirmed session rejected: %v", err)
	}
	// Zurücksetzen beendet alle Sitzungen.
	if err := users.ResetTOTP(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	for _, tok := range []string{mine, confirmed} {
		if _, err := sessions.Lookup(ctx, tok); !errors.Is(err, ErrNotFound) {
			t.Fatalf("session survived totp reset: %v", err)
		}
	}
}
