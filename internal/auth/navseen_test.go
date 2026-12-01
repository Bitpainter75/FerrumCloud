package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestNavSeen(t *testing.T) {
	users, _ := newTestDB(t)
	ctx := context.Background()
	now := time.Unix(1_800_000_000, 0)
	users.now = func() time.Time { return now }
	u, err := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	if err != nil {
		t.Fatal(err)
	}

	// Erster Aufruf: jeder Abschnitt gilt ab jetzt als besucht und bleibt so.
	seen, err := users.NavSeen(ctx, u)
	if err != nil {
		t.Fatal(err)
	}
	for _, sec := range NavSections {
		if seen[sec] != now.Unix() {
			t.Fatalf("first call %s = %d", sec, seen[sec])
		}
	}
	now = now.Add(time.Hour)
	if seen, _ := users.NavSeen(ctx, u); seen["mail"] != now.Add(-time.Hour).Unix() {
		t.Fatalf("not stored: %v", seen)
	}

	// Besuch setzt nur diesen Abschnitt.
	seen, err = users.MarkNavSeen(ctx, u, "mail")
	if err != nil {
		t.Fatal(err)
	}
	if seen["mail"] != now.Unix() || seen["docs"] != now.Add(-time.Hour).Unix() {
		t.Fatalf("after visit: %v", seen)
	}
	if _, err := users.MarkNavSeen(ctx, u, "files"); !errors.Is(err, ErrInvalidSection) {
		t.Fatalf("unknown section: %v", err)
	}

	// Ein Eintrag eines früheren Kontos mit derselben Nummer gilt nicht.
	other := u
	other.CreatedAt = u.CreatedAt.Add(time.Minute)
	now = now.Add(time.Hour)
	if seen, _ := users.NavSeen(ctx, other); seen["mail"] != now.Unix() || seen["docs"] != now.Unix() {
		t.Fatalf("reused id inherits: %v", seen)
	}
}
