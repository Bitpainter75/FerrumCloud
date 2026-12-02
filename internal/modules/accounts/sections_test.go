package accounts

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"
)

func TestSectionsOfAccounts(t *testing.T) {
	e := newEnv(t)
	a := &e.admin
	// Vorgabe der Installation für neue Konten: ohne Musik und Passwörter.
	m := New(e.users, e.groups, nil)
	m.SetDefaultSections(func(context.Context) []string { return []string{"music", "vault"} })
	e.h = m.Routes()

	st, body := e.do(a, "POST", "/users", `{"username":"gast","password":"kennwort-1234"}`)
	if st != http.StatusCreated {
		t.Fatalf("create: %d %s", st, body)
	}
	var created userResponse
	json.Unmarshal([]byte(body), &created)
	if !slices.Equal(created.DisabledSections, []string{"music", "vault"}) || slices.Contains(created.EnabledSections, "music") {
		t.Fatalf("new user sections: %+v", created)
	}

	path := "/users/" + itoa(created.ID) + "/sections"
	st, body = e.do(a, "PUT", path, `{"disabled":["files"]}`)
	if st != http.StatusOK {
		t.Fatalf("put: %d %s", st, body)
	}
	var got sectionsResponse
	json.Unmarshal([]byte(body), &got)
	if !slices.Equal(got.Disabled, []string{"files"}) || slices.Contains(got.Enabled, "docs") || !slices.Contains(got.Enabled, "music") {
		t.Fatalf("sections: %+v", got)
	}
	if st, body := e.do(a, "PUT", path, `{"disabled":["admin"]}`); st != http.StatusBadRequest || errorCode(body) != "invalid_sections" {
		t.Fatalf("invalid: %d %s", st, body)
	}
	if st, _ := e.do(a, "GET", "/users/999/sections", ""); st != http.StatusNotFound {
		t.Fatalf("unknown user: %d", st)
	}
	// Das eigene Konto lässt sich genauso einstellen; Verwaltung ist kein Bereich.
	if st, body := e.do(a, "PUT", "/users/"+itoa(a.ID)+"/sections", `{"disabled":["overview","files"]}`); st != http.StatusOK {
		t.Fatalf("own: %d %s", st, body)
	}
	if st, body := e.do(a, "GET", "/users/"+itoa(a.ID)+"/sections", ""); st != http.StatusOK || !json.Valid([]byte(body)) {
		t.Fatalf("own get: %d %s", st, body)
	}
	// Nicht-Administratoren dürfen nichts davon.
	guest, _ := e.users.ByID(context.Background(), created.ID)
	if st, _ := e.do(&guest, "PUT", path, `{"disabled":[]}`); st != http.StatusForbidden {
		t.Fatalf("guest: %d", st)
	}
}
