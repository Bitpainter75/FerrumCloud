package accounts

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Bitpainter75/FerrumNix/internal/auth"
	"github.com/Bitpainter75/FerrumNix/internal/store"
)

type env struct {
	t      *testing.T
	h      http.Handler
	users  *auth.Users
	groups *auth.Groups
	admin  auth.User
}

func newEnv(t *testing.T) *env {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	users, groups := auth.NewUsers(db), auth.NewGroups(db)
	admin, err := users.CreateFirstAdmin(context.Background(), "admin", "kennwort-1234")
	if err != nil {
		t.Fatal(err)
	}
	return &env{t: t, h: New(users, groups, nil).Routes(), users: users, groups: groups, admin: admin}
}

// do ruft eine Route als das angegebene Konto auf und gibt Status und Körper zurück.
func (e *env) do(as *auth.User, method, path, body string) (int, string) {
	e.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if as != nil {
		req = req.WithContext(auth.WithUser(req.Context(), *as))
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func errorCode(body string) string {
	var m map[string]string
	json.Unmarshal([]byte(body), &m)
	return m["error"]
}

func TestNonAdminIsRejected(t *testing.T) {
	e := newEnv(t)
	guest := &auth.User{ID: 99}
	if st, _ := e.do(guest, "GET", "/users", ""); st != http.StatusForbidden {
		t.Fatalf("guest: %d", st)
	}
	if st, _ := e.do(nil, "GET", "/groups", ""); st != http.StatusForbidden {
		t.Fatalf("anonymous: %d", st)
	}
}

func TestUserLifecycle(t *testing.T) {
	e := newEnv(t)
	a := &e.admin

	st, body := e.do(a, "POST", "/users", `{"username":"gast","password":"kennwort-1234","isAdmin":false}`)
	if st != http.StatusCreated {
		t.Fatalf("create: %d %s", st, body)
	}
	var created userResponse
	json.Unmarshal([]byte(body), &created)
	if created.Username != "gast" || created.IsAdmin || created.GroupIDs == nil {
		t.Fatalf("created: %+v", created)
	}

	if st, body := e.do(a, "POST", "/users", `{"username":"GAST","password":"kennwort-1234"}`); st != http.StatusConflict || errorCode(body) != "username_taken" {
		t.Fatalf("duplicate: %d %s", st, body)
	}
	if st, body := e.do(a, "POST", "/users", `{"username":"neu","password":"kurz"}`); st != http.StatusBadRequest || errorCode(body) != "weak_password" {
		t.Fatalf("weak password: %d %s", st, body)
	}
	if st, body := e.do(a, "POST", "/users", `{"username":"mit leer","password":"kennwort-1234"}`); st != http.StatusBadRequest || errorCode(body) != "invalid_username" {
		t.Fatalf("invalid username: %d %s", st, body)
	}
	if st, _ := e.do(a, "POST", "/users", `{"username":"x","password":"kennwort-1234","role":"admin"}`); st != http.StatusBadRequest {
		t.Fatalf("unknown field: %d", st)
	}

	id := itoa(created.ID)
	if st, _ := e.do(a, "POST", "/users/"+id+"/admin", `{"isAdmin":true}`); st != http.StatusOK {
		t.Fatalf("make admin: %d", st)
	}
	if st, _ := e.do(a, "POST", "/users/"+id+"/password", `{"password":"anderes-kennwort"}`); st != http.StatusOK {
		t.Fatalf("set password: %d", st)
	}
	u, _ := e.users.ByID(context.Background(), created.ID)
	if !u.IsAdmin || !auth.VerifyPassword("anderes-kennwort", u.PasswordHash) {
		t.Fatalf("changes not stored: %+v", u)
	}
	if st, body := e.do(a, "POST", "/users/"+id+"/password", `{"password":"kurz"}`); st != http.StatusBadRequest || errorCode(body) != "weak_password" {
		t.Fatalf("weak new password: %d %s", st, body)
	}
	if st, _ := e.do(a, "POST", "/users/"+id+"/totp-reset", ""); st != http.StatusOK {
		t.Fatalf("totp reset: %d", st)
	}

	st, body = e.do(a, "GET", "/users", "")
	var list []userResponse
	json.Unmarshal([]byte(body), &list)
	if st != http.StatusOK || len(list) != 2 || list[0].Username != "admin" || list[1].Username != "gast" {
		t.Fatalf("list: %d %s", st, body)
	}

	if st, _ := e.do(a, "DELETE", "/users/"+id, ""); st != http.StatusOK {
		t.Fatalf("delete: %d", st)
	}
	if st, body := e.do(a, "DELETE", "/users/"+id, ""); st != http.StatusNotFound || errorCode(body) != "not_found" {
		t.Fatalf("delete twice: %d %s", st, body)
	}
	if st, _ := e.do(a, "DELETE", "/users/abc", ""); st != http.StatusBadRequest {
		t.Fatalf("bad id: %d", st)
	}
}

func TestSelfProtection(t *testing.T) {
	e := newEnv(t)
	a := &e.admin
	id := itoa(a.ID)
	if st, body := e.do(a, "DELETE", "/users/"+id, ""); st != http.StatusConflict || errorCode(body) != "cannot_change_self" {
		t.Fatalf("delete self: %d %s", st, body)
	}
	if st, body := e.do(a, "POST", "/users/"+id+"/admin", `{"isAdmin":false}`); st != http.StatusConflict || errorCode(body) != "cannot_change_self" {
		t.Fatalf("revoke self: %d %s", st, body)
	}

	// Ein zweiter Administrator darf den ersten nicht zum letzten machen und dann entfernen.
	other, _ := e.users.Create(context.Background(), "zweiter", "kennwort-1234", true)
	if st, _ := e.do(&other, "POST", "/users/"+id+"/admin", `{"isAdmin":false}`); st != http.StatusOK {
		t.Fatalf("revoke other admin: %d", st)
	}
	if st, body := e.do(a, "POST", "/users/"+itoa(other.ID)+"/admin", `{"isAdmin":false}`); st != http.StatusConflict || errorCode(body) != "last_admin" {
		t.Fatalf("revoke last admin: %d %s", st, body)
	}
}

func TestGroupLifecycle(t *testing.T) {
	e := newEnv(t)
	a := &e.admin

	st, body := e.do(a, "POST", "/groups", `{"name":"Familie"}`)
	if st != http.StatusCreated {
		t.Fatalf("create: %d %s", st, body)
	}
	var g groupResponse
	json.Unmarshal([]byte(body), &g)
	if st, body := e.do(a, "POST", "/groups", `{"name":"familie"}`); st != http.StatusConflict || errorCode(body) != "group_name_taken" {
		t.Fatalf("duplicate: %d %s", st, body)
	}
	if st, body := e.do(a, "POST", "/groups", `{"name":""}`); st != http.StatusBadRequest || errorCode(body) != "invalid_group_name" {
		t.Fatalf("empty: %d %s", st, body)
	}

	gid := itoa(g.ID)
	if st, _ := e.do(a, "POST", "/groups/"+gid+"/members", `{"userId":`+itoa(a.ID)+`,"member":true}`); st != http.StatusOK {
		t.Fatalf("add member: %d", st)
	}
	if st, _ := e.do(a, "POST", "/groups/"+gid+"/members", `{"userId":999,"member":true}`); st != http.StatusNotFound {
		t.Fatalf("missing user: %d", st)
	}

	_, body = e.do(a, "GET", "/groups", "")
	var groups []groupResponse
	json.Unmarshal([]byte(body), &groups)
	if len(groups) != 1 || len(groups[0].MemberIDs) != 1 || groups[0].MemberIDs[0] != a.ID {
		t.Fatalf("groups: %s", body)
	}
	_, body = e.do(a, "GET", "/users", "")
	var users []userResponse
	json.Unmarshal([]byte(body), &users)
	if len(users) != 1 || len(users[0].GroupIDs) != 1 || users[0].GroupIDs[0] != g.ID {
		t.Fatalf("users with groups: %s", body)
	}

	if st, _ := e.do(a, "POST", "/groups/"+gid+"/members", `{"userId":`+itoa(a.ID)+`,"member":false}`); st != http.StatusOK {
		t.Fatalf("remove member: %d", st)
	}
	if st, _ := e.do(a, "DELETE", "/groups/"+gid, ""); st != http.StatusOK {
		t.Fatalf("delete: %d", st)
	}
	if st, _ := e.do(a, "DELETE", "/groups/"+gid, ""); st != http.StatusNotFound {
		t.Fatalf("delete twice: %d", st)
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// TestSessionsEndedReportsSelf prüft das Feld loggedOut: nur wenn die Aktion das eigene Konto
// trifft, endet auch die Sitzung der Anfrage, und die Oberfläche muss zur Anmeldung wechseln.
func TestSessionsEndedReportsSelf(t *testing.T) {
	e := newEnv(t)
	a := &e.admin
	st, body := e.do(a, "POST", "/users", `{"username":"gast","password":"kennwort-1234"}`)
	if st != http.StatusCreated {
		t.Fatalf("create: %d %s", st, body)
	}
	var created userResponse
	json.Unmarshal([]byte(body), &created)
	other := itoa(created.ID)
	self := itoa(a.ID)

	cases := []struct {
		path, body string
		want       bool
	}{
		{"/users/" + other + "/totp-reset", "", false},
		{"/users/" + self + "/totp-reset", "", true},
		{"/users/" + other + "/password", `{"password":"anderes-kennwort"}`, false},
		{"/users/" + self + "/password", `{"password":"anderes-kennwort"}`, true},
	}
	for _, c := range cases {
		st, body := e.do(a, "POST", c.path, c.body)
		var res struct {
			OK        bool  `json:"ok"`
			LoggedOut *bool `json:"loggedOut"`
		}
		json.Unmarshal([]byte(body), &res)
		if st != http.StatusOK || !res.OK || res.LoggedOut == nil || *res.LoggedOut != c.want {
			t.Fatalf("%s: %d %s", c.path, st, body)
		}
	}
}
