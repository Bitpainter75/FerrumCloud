package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/Bitpainter75/FerrumNix/internal/store"
)

func newGroupsDB(t *testing.T) (*Users, *Sessions, *Groups) {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return NewUsers(db), NewSessions(db, DefaultSessionTTL), NewGroups(db)
}

func TestListUsersSorted(t *testing.T) {
	users, _, _ := newGroupsDB(t)
	ctx := context.Background()
	users.CreateFirstAdmin(ctx, "zora", "kennwort-1234")
	users.Create(ctx, "Anna", "kennwort-1234", false)
	users.Create(ctx, "bert", "kennwort-1234", false)
	list, err := users.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 || list[0].Username != "Anna" || list[1].Username != "bert" || list[2].Username != "zora" {
		t.Fatalf("unexpected order: %+v", list)
	}
}

func TestDeleteKeepsLastAdmin(t *testing.T) {
	users, _, _ := newGroupsDB(t)
	ctx := context.Background()
	admin, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	guest, _ := users.Create(ctx, "gast", "kennwort-1234", false)

	if err := users.Delete(ctx, admin.ID); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("deleting the last admin: got %v", err)
	}
	if err := users.Delete(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleting a missing user: got %v", err)
	}
	if err := users.Delete(ctx, guest.ID); err != nil {
		t.Fatal(err)
	}
	second, _ := users.Create(ctx, "zweiter", "kennwort-1234", true)
	if err := users.Delete(ctx, admin.ID); err != nil {
		t.Fatalf("deleting one of two admins: %v", err)
	}
	if err := users.Delete(ctx, second.ID); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("deleting the remaining admin: got %v", err)
	}
}

func TestSetAdminKeepsLastAdmin(t *testing.T) {
	users, _, _ := newGroupsDB(t)
	ctx := context.Background()
	admin, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	guest, _ := users.Create(ctx, "gast", "kennwort-1234", false)

	if err := users.SetAdmin(ctx, admin.ID, false); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("revoking the last admin: got %v", err)
	}
	if err := users.SetAdmin(ctx, guest.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := users.SetAdmin(ctx, admin.ID, false); err != nil {
		t.Fatalf("revoking one of two admins: %v", err)
	}
	if u, _ := users.ByID(ctx, admin.ID); u.IsAdmin {
		t.Fatal("admin flag still set")
	}
	if err := users.SetAdmin(ctx, 999, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing user: got %v", err)
	}
	if err := users.SetAdmin(ctx, 999, false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing user: got %v", err)
	}
}

func TestSetPasswordEndsSessions(t *testing.T) {
	users, sessions, _ := newGroupsDB(t)
	ctx := context.Background()
	u, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	token, _ := sessions.Create(ctx, u.ID)

	if err := users.SetPassword(ctx, u.ID, "kurz"); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("weak password: got %v", err)
	}
	if _, err := sessions.Lookup(ctx, token); err != nil {
		t.Fatal("session ended by a rejected password change")
	}
	if err := users.SetPassword(ctx, u.ID, "neues-kennwort-5678"); err != nil {
		t.Fatal(err)
	}
	u, _ = users.ByID(ctx, u.ID)
	if !VerifyPassword("neues-kennwort-5678", u.PasswordHash) {
		t.Fatal("new password not stored")
	}
	if _, err := sessions.Lookup(ctx, token); !errors.Is(err, ErrNotFound) {
		t.Fatal("session survived the password change")
	}
	if err := users.SetPassword(ctx, 999, "neues-kennwort-5678"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing user: got %v", err)
	}
}

func TestResetTOTP(t *testing.T) {
	users, _, _ := newGroupsDB(t)
	ctx := context.Background()
	u, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	users.SetPendingTOTP(ctx, u.ID, "GEZDGNBVGY3TQOJQ")
	users.EnableTOTP(ctx, u.ID, 5, "")

	if err := users.ResetTOTP(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	u, _ = users.ByID(ctx, u.ID)
	if u.TOTPEnabled || u.TOTPSecret != "" || u.TOTPPending != "" || u.TOTPLastCounter != 0 || !u.TOTPRequired() {
		t.Fatalf("TOTP not reset: %+v", u)
	}
	if err := users.ResetTOTP(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing user: got %v", err)
	}
}

func TestGroups(t *testing.T) {
	users, _, groups := newGroupsDB(t)
	ctx := context.Background()
	anna, _ := users.CreateFirstAdmin(ctx, "anna", "kennwort-1234")
	bert, _ := users.Create(ctx, "bert", "kennwort-1234", false)

	for _, bad := range []string{"", " Familie", "Familie ", "a\tb", string(make([]rune, 65))} {
		if _, err := groups.Create(ctx, bad); !errors.Is(err, ErrInvalidGroupName) {
			t.Fatalf("invalid name %q: got %v", bad, err)
		}
	}
	fam, err := groups.Create(ctx, "Familie")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := groups.Create(ctx, "familie"); !errors.Is(err, ErrGroupNameTaken) {
		t.Fatalf("duplicate ignoring case: got %v", err)
	}
	friends, _ := groups.Create(ctx, "Freunde und Nachbarn")

	if err := groups.SetMember(ctx, fam.ID, anna.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := groups.SetMember(ctx, fam.ID, anna.ID, true); err != nil {
		t.Fatalf("adding twice: %v", err)
	}
	groups.SetMember(ctx, fam.ID, bert.ID, true)
	groups.SetMember(ctx, friends.ID, bert.ID, true)
	if err := groups.SetMember(ctx, fam.ID, 999, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing user: got %v", err)
	}
	if err := groups.SetMember(ctx, 999, anna.ID, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing group: got %v", err)
	}

	list, err := groups.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Name != "Familie" || len(list[0].MemberIDs) != 2 || len(list[1].MemberIDs) != 1 {
		t.Fatalf("list: %+v", list)
	}
	if ids, _ := groups.GroupIDsOf(ctx, bert.ID); len(ids) != 2 {
		t.Fatalf("groups of bert: %v", ids)
	}

	groups.SetMember(ctx, fam.ID, bert.ID, false)
	if ids, _ := groups.GroupIDsOf(ctx, bert.ID); len(ids) != 1 || ids[0] != friends.ID {
		t.Fatalf("after removal: %v", ids)
	}

	// Ein gelöschtes Konto verschwindet aus allen Gruppen.
	if err := users.Delete(ctx, bert.ID); err != nil {
		t.Fatal(err)
	}
	if ids, _ := groups.GroupIDsOf(ctx, bert.ID); len(ids) != 0 {
		t.Fatalf("deleted user still member: %v", ids)
	}

	if err := groups.Delete(ctx, fam.ID); err != nil {
		t.Fatal(err)
	}
	if err := groups.Delete(ctx, fam.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleting twice: got %v", err)
	}
	if ids, _ := groups.GroupIDsOf(ctx, anna.ID); len(ids) != 0 {
		t.Fatalf("membership of deleted group remains: %v", ids)
	}
}
