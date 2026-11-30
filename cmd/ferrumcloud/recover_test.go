package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/store"
)

func TestRecoverResetsPasswordAndTOTP(t *testing.T) {
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "ferrumnix.db"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	users := auth.NewUsers(db)
	u, _ := users.CreateFirstAdmin(ctx, "admin", "altes-kennwort-123")
	users.SetPendingTOTP(ctx, u.ID, "GEZDGNBVGY3TQOJQ")
	users.EnableTOTP(ctx, u.ID, 1)
	sessions := auth.NewSessions(db, auth.DefaultSessionTTL)
	token, _ := sessions.Create(ctx, u.ID)
	db.Close()

	var out strings.Builder
	env := func(string) string { return "" }
	if err := runRecover([]string{"ADMIN", "-data", dir}, env, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Fields(out.String())
	var password string
	for _, f := range lines {
		if len(f) == 20 && !strings.ContainsAny(f, "\"'.") {
			password = f
		}
	}
	if password == "" {
		t.Fatalf("no password in output: %s", out.String())
	}

	db, err = store.Open(filepath.Join(dir, "ferrumnix.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	users = auth.NewUsers(db)
	u, _ = users.ByID(ctx, u.ID)
	if !auth.VerifyPassword(password, u.PasswordHash) {
		t.Fatal("new password does not work")
	}
	if u.TOTPEnabled || !u.TOTPRequired() {
		t.Fatalf("TOTP not reset: %+v", u)
	}
	if _, err := auth.NewSessions(db, auth.DefaultSessionTTL).Lookup(ctx, token); err == nil {
		t.Fatal("old session still valid")
	}
}

func TestRecoverErrors(t *testing.T) {
	env := func(string) string { return "" }
	var out strings.Builder
	if err := runRecover(nil, env, &out); err == nil {
		t.Fatal("missing user accepted")
	}
	if err := runRecover([]string{"admin", "-data", t.TempDir()}, env, &out); err == nil || !strings.Contains(err.Error(), "no FerrumCloud database") {
		t.Fatalf("missing database: %v", err)
	}
	dir := t.TempDir()
	db, _ := store.Open(filepath.Join(dir, "ferrumnix.db"))
	db.Close()
	if err := runRecover([]string{"niemand", "-data", dir}, env, &out); err == nil {
		t.Fatal("unknown user accepted")
	}
}

func TestRandomPassword(t *testing.T) {
	a, _ := randomPassword(20)
	b, _ := randomPassword(20)
	if len(a) != 20 || a == b || strings.ContainsAny(a, "0O1lI") {
		t.Fatalf("bad passwords %q %q", a, b)
	}
}
