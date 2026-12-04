package auth

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestNavLayout(t *testing.T) {
	users, _ := newTestDB(t)
	ctx := context.Background()
	u, err := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	if err != nil {
		t.Fatal(err)
	}

	l, err := users.NavLayout(ctx, u)
	if err != nil || len(l.Order) != 0 || len(l.Hidden) != 0 {
		t.Fatalf("default: %v %v", l, err)
	}

	want := NavLayout{Order: []string{"mail", "files", "overview"}, Hidden: []string{"watch", "books"}}
	if _, err := users.SetNavLayout(ctx, u, want); err != nil {
		t.Fatal(err)
	}
	got, err := users.NavLayout(ctx, u)
	if err != nil || !slices.Equal(got.Order, want.Order) || !slices.Equal(got.Hidden, want.Hidden) {
		t.Fatalf("stored: %v %v", got, err)
	}

	// Ungültig: unbekannt, doppelt, alles ausgeblendet.
	for _, bad := range []NavLayout{
		{Order: []string{"admin"}},
		{Order: []string{"mail", "mail"}},
		{Hidden: []string{"nope"}},
		{Hidden: slices.Clone(Sections)},
	} {
		if _, err := users.SetNavLayout(ctx, u, bad); !errors.Is(err, ErrInvalidNavLayout) {
			t.Fatalf("%v accepted: %v", bad, err)
		}
	}
	// Sichtbar bliebe nur ein abgeschalteter Bereich: zählt als alles ausgeblendet.
	restricted := u
	restricted.DisabledSections = []string{"mail"}
	hideAllButMail := []string{}
	for _, s := range Sections {
		if s != "mail" {
			hideAllButMail = append(hideAllButMail, s)
		}
	}
	if err := ValidateNavLayout(restricted, NavLayout{Hidden: hideAllButMail}); !errors.Is(err, ErrInvalidNavLayout) {
		t.Fatalf("all enabled hidden: %v", err)
	}
	if err := ValidateNavLayout(u, NavLayout{Hidden: hideAllButMail}); err != nil {
		t.Fatalf("mail visible: %v", err)
	}

	// Gespeicherte unbekannte Kennungen (spätere Fassung) fallen beim Lesen weg.
	raw := `{"owner":` + strconv.FormatInt(u.CreatedAt.Unix(), 10) + `,"layout":{"order":["future","mail"],"hidden":["x"]}}`
	if _, err := users.db.ExecContext(ctx, "UPDATE settings SET value = ? WHERE key = ?", raw, navLayoutKey(u.ID)); err != nil {
		t.Fatal(err)
	}
	if got, _ := users.NavLayout(ctx, u); !slices.Equal(got.Order, []string{"mail"}) || len(got.Hidden) != 0 {
		t.Fatalf("unknown ids kept: %v", got)
	}

	// Wiederverwendete Kontonummer erbt nichts.
	other := u
	other.CreatedAt = u.CreatedAt.Add(time.Minute)
	if got, _ := users.NavLayout(ctx, other); len(got.Order) != 0 {
		t.Fatalf("reused id inherits: %v", got)
	}

	// Leere Listen entfernen den Eintrag.
	if _, err := users.SetNavLayout(ctx, u, NavLayout{}); err != nil {
		t.Fatal(err)
	}
	var n int
	users.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM settings WHERE key = ?", navLayoutKey(u.ID)).Scan(&n)
	if n != 0 {
		t.Fatal("not removed")
	}
}
