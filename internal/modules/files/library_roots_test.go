package files

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// bookRootsOf liefert die Ansicht eines Kontos auf seine Bücherordner samt Zuweisungen.
func (e *env) bookRootsOf(t *testing.T, u auth.User) (out struct {
	Roots    []bookRootView     `json:"roots"`
	Assigned []AssignedRootView `json:"assigned"`
}) {
	t.Helper()
	r := e.do(u, "GET", "/books/roots", nil)
	if r.code != 200 {
		t.Fatalf("book roots: %d %s", r.code, r.body)
	}
	r.json(t, &out)
	return out
}

func TestLibraryRootsAssignment(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	var area adminArea
	e.do(e.admin, "POST", "/admin/areas", map[string]string{"name": "Medien", "kind": KindShared}).json(t, &area)
	e.upload(e.admin, area.ID, "Bücher", "hobbit.epub", string(makeEPUB(t, "Der Hobbit", "Tolkien", "", "", nil)))
	e.upload(e.admin, area.ID, "Andere", "x.epub", string(makeEPUB(t, "Anders", "", "", "", nil)))

	body := map[string]any{"kind": "books", "area": area.ID, "path": "Bücher", "all": true}
	// Nur Administratoren.
	if r := e.do(e.anna, "POST", "/admin/libroots", body); r.code != http.StatusForbidden {
		t.Fatalf("anna creates: %d", r.code)
	}
	if r := e.do(e.anna, "GET", "/admin/libroots", nil); r.code != http.StatusForbidden {
		t.Fatalf("anna lists: %d", r.code)
	}
	if r := e.do(e.admin, "POST", "/admin/libroots", map[string]any{"kind": "video", "area": area.ID, "path": "Bücher"}); r.code != 400 {
		t.Fatalf("bad kind: %d", r.code)
	}
	var root libRootView
	r := e.do(e.admin, "POST", "/admin/libroots", body)
	if r.code != http.StatusCreated {
		t.Fatalf("create: %d %s", r.code, r.body)
	}
	r.json(t, &root)
	// Gilt für drei Konten; Anna und Ben fehlt das Leserecht.
	if root.Accounts != 3 || len(root.Missing) != 2 || root.Missing[0].Name != "anna" || !root.Exists {
		t.Fatalf("view: %+v", root)
	}
	if r := e.do(e.admin, "POST", "/admin/libroots", body); r.code != http.StatusConflict {
		t.Fatalf("duplicate: %d", r.code)
	}

	// Ohne Leserecht zählt die Zuweisung nicht, wird aber angezeigt.
	if lib := e.books(t, "", false); len(lib.Items) != 0 {
		t.Fatalf("anna without right: %+v", lib.Items)
	}
	if v := e.bookRootsOf(t, e.anna); len(v.Assigned) != 1 || v.Assigned[0].OK || v.Assigned[0].AreaName != "Medien" {
		t.Fatalf("anna assigned: %+v", v)
	}
	// Eine nicht lesbare Zuweisung zählt auch nicht als "Ordner gewählt".
	rootsSet := func() any {
		var raw map[string]any
		e.do(e.anna, "GET", "/books", nil).json(t, &raw)
		return raw["rootsSet"]
	}
	if rootsSet() != false {
		t.Fatalf("rootsSet without right")
	}
	// Mit Leserecht erscheint das Buch; Rechte setzt die Zuweisung nie.
	e.do(e.admin, "POST", "/acl", aclReq{Area: area.ID, PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Read})
	if rootsSet() != true {
		t.Fatalf("rootsSet with right")
	}
	if lib := e.books(t, "", false); len(lib.Items) != 1 || lib.Items[0].Title != "Der Hobbit" {
		t.Fatalf("anna with right: %+v", lib.Items)
	}
	list := struct {
		Roots []libRootView `json:"roots"`
	}{}
	e.do(e.admin, "GET", "/admin/libroots?kind=books", nil).json(t, &list)
	if len(list.Roots) != 1 {
		t.Fatalf("list: %+v", list)
	}
	one := list.Roots[0]
	if len(one.Missing) != 1 || one.Missing[0].Name != "ben" {
		t.Fatalf("missing after grant: %+v", one)
	}

	// Ausblenden je Konto.
	if r := e.do(e.anna, "PUT", "/books/roots", map[string]any{"roots": []any{}, "hidden": []int64{root.ID, 9999}}); r.code != 200 {
		t.Fatalf("hide: %d %s", r.code, r.body)
	}
	if lib := e.books(t, "", false); len(lib.Items) != 0 {
		t.Fatalf("hidden still counts: %+v", lib.Items)
	}
	if rootsSet() != false {
		t.Fatalf("rootsSet while hidden")
	}
	l, _ := e.m.loadBookRootList(ctx, e.anna)
	if fmt.Sprint(l.Hidden) != fmt.Sprint([]int64{root.ID}) {
		t.Fatalf("unknown ids kept: %v", l.Hidden)
	}
	// Ohne hidden bleibt die Ausblendung.
	e.do(e.anna, "PUT", "/books/roots", map[string]any{"roots": []any{}})
	if v := e.bookRootsOf(t, e.anna); !v.Assigned[0].Hidden {
		t.Fatalf("hidden lost: %+v", v)
	}
	e.do(e.anna, "PUT", "/books/roots", map[string]any{"roots": []any{}, "hidden": []int64{}})
	if lib := e.books(t, "", false); len(lib.Items) != 1 {
		t.Fatalf("shown again: %+v", lib.Items)
	}

	// Nur für eine Gruppe: neue Mitglieder bekommen den Ordner sofort.
	g, err := e.groups.Create(ctx, "Familie")
	if err != nil {
		t.Fatal(err)
	}
	if r := e.do(e.admin, "PUT", fmt.Sprintf("/admin/libroots/%d", root.ID), map[string]any{"groups": []int64{g.ID}}); r.code != 200 {
		t.Fatalf("update: %d %s", r.code, r.body)
	}
	if got, _ := e.m.AssignedRoots(ctx, e.anna, LibraryBooks); len(got) != 0 {
		t.Fatalf("anna not in group: %+v", got)
	}
	if places, _ := e.m.AllAssignedRoots(ctx, LibraryBooks); len(places) != 1 {
		t.Fatalf("all assigned: %+v", places)
	}
	e.groups.SetMember(ctx, g.ID, e.anna.ID, true)
	if got, _ := e.m.AssignedRoots(ctx, e.anna, LibraryBooks); len(got) != 1 {
		t.Fatalf("anna in group: %+v", got)
	}
	// Gruppe gelöscht: das Ziel fällt weg, die Zuweisung gilt für niemanden.
	if err := e.groups.Delete(ctx, g.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := e.m.AssignedRoots(ctx, e.anna, LibraryBooks); len(got) != 0 {
		t.Fatalf("after group delete: %+v", got)
	}
	if places, _ := e.m.AllAssignedRoots(ctx, LibraryBooks); len(places) != 0 {
		t.Fatalf("all assigned without targets: %+v", places)
	}

	// Einzelnes Konto; Konto gelöscht räumt das Ziel ab.
	if r := e.do(e.admin, "PUT", fmt.Sprintf("/admin/libroots/%d", root.ID), map[string]any{"users": []int64{e.ben.ID, e.ben.ID}}); r.code != 200 {
		t.Fatalf("update user: %d %s", r.code, r.body)
	}
	if got, _ := e.m.AssignedRoots(ctx, e.ben, LibraryBooks); len(got) != 1 {
		t.Fatalf("ben: %+v", got)
	}
	if r := e.do(e.admin, "PUT", fmt.Sprintf("/admin/libroots/%d", root.ID), map[string]any{"users": []int64{424242}}); r.code != 400 {
		t.Fatalf("unknown user: %d", r.code)
	}
	if err := e.users.Delete(ctx, e.ben.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	e.db.QueryRow("SELECT count(*) FROM library_root_targets").Scan(&n)
	if n != 0 {
		t.Fatalf("targets after user delete: %d", n)
	}

	// Umbenennen zieht mit, Löschen räumt ab.
	if r := e.do(e.admin, "POST", "/rename", locReq{Area: area.ID, Path: "Bücher", Name: "Bibliothek"}); r.code != 200 {
		t.Fatalf("rename: %d %s", r.code, r.body)
	}
	var p string
	e.db.QueryRow("SELECT path FROM library_roots WHERE id = ?", root.ID).Scan(&p)
	if p != "Bibliothek" {
		t.Fatalf("path after rename: %q", p)
	}
	if r := e.do(e.admin, "POST", "/delete", deleteReq{Area: area.ID, Paths: []string{"Bibliothek"}}); r.code != 200 {
		t.Fatalf("delete: %d %s", r.code, r.body)
	}
	e.db.QueryRow("SELECT count(*) FROM library_roots").Scan(&n)
	if n != 0 {
		t.Fatalf("roots after delete: %d", n)
	}
}

func TestLibraryRootsDeleteAndAdminOnly(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Musik", "x.txt", "1")
	// Der Administrator kann Annas persönlichen Ordner nicht zuweisen (er darf ihn nicht lesen).
	if r := e.do(e.admin, "POST", "/admin/libroots", map[string]any{"kind": "music", "area": a.ID, "path": "Musik", "all": true}); r.code != http.StatusNotFound {
		t.Fatalf("foreign personal: %d", r.code)
	}
	var area adminArea
	e.do(e.admin, "POST", "/admin/areas", map[string]string{"name": "Musik", "kind": KindShared}).json(t, &area)
	var root libRootView
	r := e.do(e.admin, "POST", "/admin/libroots", map[string]any{"kind": "music", "area": area.ID, "path": "", "users": []int64{e.anna.ID}})
	if r.code != http.StatusCreated {
		t.Fatalf("create: %d %s", r.code, r.body)
	}
	r.json(t, &root)
	if root.Accounts != 1 || len(root.Users) != 1 || root.Users[0].Name != "anna" {
		t.Fatalf("view: %+v", root)
	}
	if r := e.do(e.anna, "DELETE", fmt.Sprintf("/admin/libroots/%d", root.ID), nil); r.code != http.StatusForbidden {
		t.Fatalf("anna deletes: %d", r.code)
	}
	if r := e.do(e.anna, "PUT", fmt.Sprintf("/admin/libroots/%d", root.ID), map[string]any{"all": true}); r.code != http.StatusForbidden {
		t.Fatalf("anna updates: %d", r.code)
	}
	if r := e.do(e.admin, "DELETE", fmt.Sprintf("/admin/libroots/%d", root.ID), nil); r.code != 200 {
		t.Fatalf("delete: %d", r.code)
	}
	if r := e.do(e.admin, "DELETE", fmt.Sprintf("/admin/libroots/%d", root.ID), nil); r.code != 404 {
		t.Fatalf("delete again: %d", r.code)
	}
	// Bereich gelöscht: Zuweisungen fallen über den Fremdschlüssel weg.
	e.do(e.admin, "POST", "/admin/libroots", map[string]any{"kind": "music", "area": area.ID, "path": "", "all": true})
	e.do(e.admin, "DELETE", fmt.Sprintf("/admin/areas/%d", area.ID), nil)
	var n int
	e.db.QueryRow("SELECT count(*) FROM library_roots").Scan(&n)
	if n != 0 {
		t.Fatalf("roots after area delete: %d", n)
	}
}

// TestLibraryRootsTrash: Löschen parkt die Zuweisung samt Zielen am Papierkorbeintrag,
// Wiederherstellen bringt sie mit alter Nummer zurück (Ausblendungen gelten weiter), endgültiges
// Löschen räumt die geparkten Zeilen ab.
func TestLibraryRootsTrash(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	var area adminArea
	e.do(e.admin, "POST", "/admin/areas", map[string]string{"name": "Medien", "kind": KindShared}).json(t, &area)
	e.upload(e.admin, area.ID, "Musik/Album", "a.txt", "1")
	e.do(e.admin, "POST", "/acl", aclReq{Area: area.ID, PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Read})
	g, _ := e.groups.Create(ctx, "Familie")
	e.groups.SetMember(ctx, g.ID, e.ben.ID, true)
	var root libRootView
	r := e.do(e.admin, "POST", "/admin/libroots", map[string]any{"kind": "music", "area": area.ID, "path": "Musik/Album",
		"users": []int64{e.anna.ID}, "groups": []int64{g.ID}})
	if r.code != http.StatusCreated {
		t.Fatalf("create: %d %s", r.code, r.body)
	}
	r.json(t, &root)
	// Eine Zuweisung auf einem anderen Ordner bleibt unberührt.
	e.upload(e.admin, area.ID, "Andere", "b.txt", "2")
	e.do(e.admin, "POST", "/admin/libroots", map[string]any{"kind": "books", "area": area.ID, "path": "Andere", "all": true})

	if r := e.do(e.admin, "POST", "/delete", deleteReq{Area: area.ID, Paths: []string{"Musik"}}); r.code != 200 {
		t.Fatalf("delete: %d %s", r.code, r.body)
	}
	if got, _ := e.m.AssignedRoots(ctx, e.anna, LibraryMusic); len(got) != 0 {
		t.Fatalf("active while in trash: %+v", got)
	}
	if n := e.count(t, "SELECT COUNT(*) FROM trash_library_roots"); n != 1 {
		t.Fatalf("parked roots: %d", n)
	}
	if n := e.count(t, "SELECT COUNT(*) FROM trash_library_root_targets"); n != 2 {
		t.Fatalf("parked targets: %d", n)
	}

	var items []trashItem
	e.do(e.admin, "GET", fmt.Sprintf("/trash?area=%d", area.ID), nil).json(t, &items)
	if len(items) != 1 {
		t.Fatalf("trash: %+v", items)
	}
	if r := e.do(e.admin, "POST", fmt.Sprintf("/trash/%d/restore", items[0].ID), nil); r.code != 200 {
		t.Fatalf("restore: %d %s", r.code, r.body)
	}
	got, _ := e.m.AssignedRoots(ctx, e.anna, LibraryMusic)
	if len(got) != 1 || got[0].ID != root.ID || got[0].Path != "Musik/Album" {
		t.Fatalf("anna after restore: %+v", got)
	}
	if got, _ := e.m.AssignedRoots(ctx, e.ben, LibraryMusic); len(got) != 1 {
		t.Fatalf("ben (group) after restore: %+v", got)
	}
	if n := e.count(t, "SELECT COUNT(*) FROM trash_library_roots"); n != 0 {
		t.Fatalf("parked rows left after restore: %d", n)
	}

	// Endgültig löschen räumt die geparkten Zeilen ab.
	e.do(e.admin, "POST", "/delete", deleteReq{Area: area.ID, Paths: []string{"Musik"}})
	items = nil
	e.do(e.admin, "GET", fmt.Sprintf("/trash?area=%d", area.ID), nil).json(t, &items)
	if r := e.do(e.admin, "DELETE", fmt.Sprintf("/trash/%d", items[0].ID), nil); r.code != 200 {
		t.Fatalf("purge: %d", r.code)
	}
	if n := e.count(t, "SELECT COUNT(*) FROM trash_library_roots") + e.count(t, "SELECT COUNT(*) FROM trash_library_root_targets"); n != 0 {
		t.Fatalf("parked rows after purge: %d", n)
	}
	if n := e.count(t, "SELECT COUNT(*) FROM library_roots"); n != 1 {
		t.Fatalf("other assignment lost: %d", n)
	}
}
