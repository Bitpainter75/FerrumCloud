package accounts

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestPasswordPolicyFromSettings(t *testing.T) {
	e := newEnv(t)
	m := New(e.users, e.groups, nil)
	m.SetPasswordPolicy(func(context.Context) int { return 16 })
	e.h = m.Routes()

	st, body := e.do(&e.admin, "POST", "/users", `{"username":"anna","password":"kennwort-1234","isAdmin":false}`)
	if st != http.StatusBadRequest || errorCode(body) != "weak_password" {
		t.Fatalf("short password: %d %s", st, body)
	}
	st, _ = e.do(&e.admin, "POST", "/users", `{"username":"anna","password":"ein-sehr-langes-kennwort","isAdmin":false}`)
	if st != http.StatusCreated {
		t.Fatalf("long password: %d", st)
	}
	u, _ := e.users.ByName(context.Background(), "anna")
	st, body = e.do(&e.admin, "POST", fmt.Sprintf("/users/%d/password", u.ID), `{"password":"kurz-123456"}`)
	if st != http.StatusBadRequest || errorCode(body) != "weak_password" {
		t.Fatalf("short new password: %d %s", st, body)
	}
}
