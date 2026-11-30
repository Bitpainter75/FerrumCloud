package accounts

import (
	"context"
	"net/http"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/store"
)

// fakeFiles merkt sich, wie RetireUser aufgerufen wurde, und löscht das Konto wirklich.
type fakeFiles struct {
	calls []struct {
		id   int64
		name string
		keep bool
	}
}

func (f *fakeFiles) RetireUser(ctx context.Context, id int64, name string, keep bool, del func(context.Context) error) error {
	f.calls = append(f.calls, struct {
		id   int64
		name string
		keep bool
	}{id, name, keep})
	return del(ctx)
}

func TestDeleteUserChoosesFiles(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	users, groups := auth.NewUsers(db), auth.NewGroups(db)
	ctx := context.Background()
	admin, _ := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	anna, _ := users.Create(ctx, "anna", "kennwort-1234", false)
	ben, _ := users.Create(ctx, "ben", "kennwort-1234", false)
	carl, _ := users.Create(ctx, "carl", "kennwort-1234", false)
	m := New(users, groups, nil)
	files := &fakeFiles{}
	m.SetUserFiles(files)
	e := &env{t: t, h: m.Routes(), users: users, groups: groups, admin: admin}

	if st, _ := e.do(&admin, "DELETE", "/users/"+itoa(anna.ID), ""); st != http.StatusOK {
		t.Fatalf("default: %d", st)
	}
	if st, _ := e.do(&admin, "DELETE", "/users/"+itoa(ben.ID)+"?files=delete", ""); st != http.StatusOK {
		t.Fatalf("delete: %d", st)
	}
	if st, body := e.do(&admin, "DELETE", "/users/"+itoa(carl.ID)+"?files=quatsch", ""); st != http.StatusBadRequest {
		t.Fatalf("invalid: %d %s", st, body)
	}
	if len(files.calls) != 2 || !files.calls[0].keep || files.calls[0].name != "anna" || files.calls[1].keep || files.calls[1].name != "ben" {
		t.Fatalf("calls: %+v", files.calls)
	}
	if _, err := users.ByID(ctx, carl.ID); err != nil {
		t.Fatal("carl deleted despite invalid choice")
	}
	if st, _ := e.do(&admin, "DELETE", "/users/9999", ""); st != http.StatusNotFound {
		t.Fatalf("unknown: %d", st)
	}
}
