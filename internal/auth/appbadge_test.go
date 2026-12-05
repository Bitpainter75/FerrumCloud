package auth

import (
	"context"
	"testing"
	"time"
)

func TestAppBadgeCount(t *testing.T) {
	users, _ := newTestDB(t)
	ctx := context.Background()
	u, err := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	if err != nil {
		t.Fatal(err)
	}
	seven := func(context.Context, int64) (int, bool) { return 7, true }
	unknown := func(context.Context, int64) (int, bool) { return 0, false }
	if n, ok := users.AppBadgeCount(ctx, u.ID, seven); !ok || n != 7 {
		t.Fatalf("count = %d %v", n, ok)
	}
	if _, ok := users.AppBadgeCount(ctx, u.ID, unknown); ok {
		t.Fatal("unknown gives a number")
	}
	if _, ok := users.AppBadgeCount(ctx, 999, seven); ok {
		t.Fatal("missing account gives a number")
	}
	// Bereich mail aus: 0, damit das Gerät die Zahl entfernt.
	if _, err := users.SetDisabledSections(ctx, u.ID, []string{SectionMail}); err != nil {
		t.Fatal(err)
	}
	if n, ok := users.AppBadgeCount(ctx, u.ID, seven); !ok || n != 0 {
		t.Fatalf("mail off = %d %v", n, ok)
	}
	// Abgeschaltet: keine Angabe.
	u, _ = users.ByID(ctx, u.ID)
	users.SetAppBadge(ctx, u, false)
	if _, ok := users.AppBadgeCount(ctx, u.ID, seven); ok {
		t.Fatal("disabled gives a number")
	}
}

func TestAppBadge(t *testing.T) {
	users, _ := newTestDB(t)
	ctx := context.Background()
	u, err := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	if err != nil {
		t.Fatal(err)
	}
	// Vorgabe an.
	if on, err := users.AppBadge(ctx, u); err != nil || !on {
		t.Fatalf("default = %v, %v", on, err)
	}
	if err := users.SetAppBadge(ctx, u, false); err != nil {
		t.Fatal(err)
	}
	if on, _ := users.AppBadge(ctx, u); on {
		t.Fatal("off not stored")
	}
	// Ein Eintrag eines früheren Kontos mit derselben Nummer gilt nicht.
	other := u
	other.CreatedAt = u.CreatedAt.Add(time.Minute)
	if on, _ := users.AppBadge(ctx, other); !on {
		t.Fatal("reused id inherits off")
	}
	if err := users.SetAppBadge(ctx, u, true); err != nil {
		t.Fatal(err)
	}
	if on, _ := users.AppBadge(ctx, u); !on {
		t.Fatal("on not stored")
	}
	var n int
	users.db.QueryRowContext(ctx, "SELECT count(*) FROM settings WHERE key = ?", appBadgeKey(u.ID)).Scan(&n)
	if n != 0 {
		t.Fatalf("on keeps entry: %d", n)
	}
}
