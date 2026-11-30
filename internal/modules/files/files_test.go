package files

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/store"
)

// --- Pfade ---

func TestCleanRel(t *testing.T) {
	good := map[string]string{"": "", "/": "", "a": "a", "/a/b/": "a/b", "a b/c.d": "a b/c.d", ".hidden": ".hidden"}
	for in, want := range good {
		got, err := cleanRel(in)
		if err != nil || got != want {
			t.Errorf("cleanRel(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"..", "a/../b", "a//b", "./a", ".ferrumnix", ".ferrumnix/trash", "a\x00b", "\xff"} {
		if _, err := cleanRel(bad); err == nil {
			t.Errorf("cleanRel(%q) accepted", bad)
		}
	}
	// Nur auf oberster Ebene ist der interne Name reserviert.
	if _, err := cleanRel("a/.ferrumnix"); err != nil {
		t.Error("nested .ferrumnix rejected")
	}
}

func TestValidName(t *testing.T) {
	for _, ok := range []string{"a", "Bericht 2026.pdf", "ä ö ü", ".bashrc"} {
		if validName(ok) != nil {
			t.Errorf("%q rejected", ok)
		}
	}
	for _, bad := range []string{"", ".", "..", "a/b", ".ferrumnix", "  ", strings.Repeat("x", 256), "a\x00"} {
		if validName(bad) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestPathHelpers(t *testing.T) {
	if parentOf("a") != "" || parentOf("a/b/c") != "a/b" {
		t.Error("parentOf")
	}
	if !isWithin("a/b", "a") || !isWithin("a", "a") || !isWithin("x", "") || isWithin("ab", "a") {
		t.Error("isWithin")
	}
	if rebase("a/b/c", "a/b", "x") != "x/c" || rebase("a/b", "a/b", "x/y") != "x/y" || rebase("c", "", "x") != "x/c" {
		t.Error("rebase")
	}
	taken := map[string]bool{"a.txt": true, "a (2).txt": true, "noext": true}
	has := func(n string) bool { return taken[n] }
	if got := uniqueName("a.txt", has); got != "a (3).txt" {
		t.Errorf("uniqueName = %q", got)
	}
	if got := uniqueName("noext", has); got != "noext (2)" {
		t.Errorf("uniqueName = %q", got)
	}
	if got := uniqueName(".bashrc", has); got != ".bashrc" {
		t.Errorf("uniqueName = %q", got)
	}
}

func TestFTSQuery(t *testing.T) {
	if got := ftsQuery(`Rechnung "2026" OR x*`); got != `"Rechnung"* "2026"* "OR"* "x"*` {
		t.Errorf("ftsQuery = %s", got)
	}
	if ftsQuery(` ** "" `) != "" {
		t.Error("empty input should give empty query")
	}
}

// --- Umgebung für die Ablage ---

type env struct {
	t       *testing.T
	db      *sql.DB
	m       *Module
	dataDir string
	users   *auth.Users
	groups  *auth.Groups
	admin   auth.User
	anna    auth.User
	ben     auth.User
}

func newEnv(t *testing.T) *env {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	e := &env{t: t, db: db, dataDir: t.TempDir(), users: auth.NewUsers(db), groups: auth.NewGroups(db)}
	e.m = New(db, e.dataDir, nil)
	ctx := context.Background()
	e.admin, _ = e.users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	e.anna, _ = e.users.Create(ctx, "anna", "kennwort-1234", false)
	e.ben, _ = e.users.Create(ctx, "ben", "kennwort-1234", false)
	return e
}

type resp struct {
	code   int
	body   []byte
	header http.Header
}

func (r resp) json(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.body, v); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
}

func (r resp) errCode() string {
	var m map[string]string
	json.Unmarshal(r.body, &m)
	return m["error"]
}

func (e *env) do(u auth.User, method, target string, body any) resp {
	e.t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case []byte:
		rd = bytes.NewReader(b)
	default:
		data, _ := json.Marshal(b)
		rd = bytes.NewReader(data)
	}
	req := httptest.NewRequest(method, target, rd)
	req = req.WithContext(auth.WithUser(req.Context(), u))
	rec := httptest.NewRecorder()
	e.m.Routes().ServeHTTP(rec, req)
	return resp{code: rec.Code, body: rec.Body.Bytes(), header: rec.Header()}
}

func (e *env) personal(u auth.User) Area {
	e.t.Helper()
	a, err := e.m.areas.EnsurePersonal(context.Background(), u.ID, u.Username)
	if err != nil {
		e.t.Fatal(err)
	}
	return a
}

func (e *env) upload(u auth.User, area int64, dir, name, content string) resp {
	e.t.Helper()
	q := url.Values{"area": {fmt.Sprint(area)}, "path": {dir}, "name": {name}}
	return e.do(u, "PUT", "/upload?"+q.Encode(), []byte(content))
}

func (e *env) list(u auth.User, area int64, dir string) (resp, []Entry) {
	e.t.Helper()
	q := url.Values{"area": {fmt.Sprint(area)}, "path": {dir}}
	r := e.do(u, "GET", "/list?"+q.Encode(), nil)
	var out struct {
		Entries []Entry `json:"entries"`
	}
	if r.code == 200 {
		r.json(e.t, &out)
	}
	return r, out.Entries
}

func names(entries []Entry) string {
	var n []string
	for _, e := range entries {
		n = append(n, e.Name)
	}
	return strings.Join(n, ",")
}

// --- Tests über die API ---

func TestAreasListShowsOwnPersonalArea(t *testing.T) {
	e := newEnv(t)
	r := e.do(e.anna, "GET", "/areas", nil)
	var areas []areaView
	r.json(t, &areas)
	if r.code != 200 || len(areas) != 1 || !areas[0].Own || areas[0].Kind != KindPersonal || areas[0].RootLevel != Manage {
		t.Fatalf("areas: %d %+v", r.code, areas)
	}
	if _, err := os.Stat(e.m.areas.AbsRoot(e.personal(e.anna))); err != nil {
		t.Fatalf("personal folder missing: %v", err)
	}
	if !strings.HasPrefix(e.personal(e.anna).Root, fmt.Sprintf("users/%d-", e.anna.ID)) {
		t.Fatalf("personal folder without random part: %s", e.personal(e.anna).Root)
	}
	// Ein zweiter Aufruf legt nichts doppelt an.
	e.do(e.anna, "GET", "/areas", nil)
	var n int
	e.db.QueryRow("SELECT COUNT(*) FROM areas WHERE owner_id = ?", e.anna.ID).Scan(&n)
	if n != 1 {
		t.Fatalf("%d personal areas", n)
	}
}

func TestUploadListDownload(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)

	if r := e.upload(e.anna, a.ID, "", "notiz.md", "# Hallo"); r.code != 201 {
		t.Fatalf("upload: %d %s", r.code, r.body)
	}
	// Gleicher Name: freier Name statt Überschreiben.
	r := e.upload(e.anna, a.ID, "", "notiz.md", "zweite")
	var out map[string]string
	r.json(t, &out)
	if out["path"] != "notiz (2).md" {
		t.Fatalf("second upload went to %q", out["path"])
	}
	// Mit overwrite=1 wird überschrieben.
	q := url.Values{"area": {fmt.Sprint(a.ID)}, "name": {"notiz.md"}, "overwrite": {"1"}}
	e.do(e.anna, "PUT", "/upload?"+q.Encode(), []byte("neu"))
	// Ordner beim Hochladen ganzer Verzeichnisse.
	if r := e.upload(e.anna, a.ID, "", "Urlaub/Tag 1/bild.jpg", "jpg"); r.code != 201 {
		t.Fatalf("upload with folders: %d %s", r.code, r.body)
	}

	_, entries := e.list(e.anna, a.ID, "")
	if names(entries) != "Urlaub,notiz (2).md,notiz.md" {
		t.Fatalf("list: %s", names(entries))
	}

	r = e.do(e.anna, "GET", fmt.Sprintf("/file?area=%d&path=notiz.md", a.ID), nil)
	if r.code != 200 || string(r.body) != "neu" || !strings.HasPrefix(r.header.Get("Content-Type"), "text/plain") ||
		!strings.HasPrefix(r.header.Get("Content-Disposition"), "inline") {
		t.Fatalf("download: %d %q %v", r.code, r.body, r.header)
	}
	r = e.do(e.anna, "GET", fmt.Sprintf("/file?area=%d&path=notiz.md&download=1", a.ID), nil)
	if !strings.HasPrefix(r.header.Get("Content-Disposition"), "attachment") || r.header.Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("forced download: %v", r.header)
	}
}

func TestDangerousFilesAreNotRenderedAsPages(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "x.html", "<script>alert(1)</script>")
	e.upload(e.anna, a.ID, "", "x.svg", "<svg/>")
	e.upload(e.anna, a.ID, "", "x.exe", "MZ")

	r := e.do(e.anna, "GET", fmt.Sprintf("/file?area=%d&path=x.html", a.ID), nil)
	if !strings.HasPrefix(r.header.Get("Content-Type"), "text/plain") {
		t.Fatalf("html served as %s", r.header.Get("Content-Type"))
	}
	r = e.do(e.anna, "GET", fmt.Sprintf("/file?area=%d&path=x.svg", a.ID), nil)
	if !strings.Contains(r.header.Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("svg without sandbox: %v", r.header)
	}
	r = e.do(e.anna, "GET", fmt.Sprintf("/file?area=%d&path=x.exe", a.ID), nil)
	if !strings.HasPrefix(r.header.Get("Content-Disposition"), "attachment") {
		t.Fatalf("exe not forced to download: %v", r.header)
	}
}

func TestRangeRequests(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "v.mp4", "0123456789")
	req := httptest.NewRequest("GET", fmt.Sprintf("/file?area=%d&path=v.mp4", a.ID), nil)
	req.Header.Set("Range", "bytes=2-4")
	req = req.WithContext(auth.WithUser(req.Context(), e.anna))
	rec := httptest.NewRecorder()
	e.m.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "234" {
		t.Fatalf("range: %d %q", rec.Code, rec.Body.String())
	}
}

func TestInvalidPathsAndNames(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	for _, name := range []string{"../x", "a/../../x", ".ferrumnix"} {
		if r := e.upload(e.anna, a.ID, "", name, "x"); r.code != 400 {
			t.Errorf("upload %q: %d", name, r.code)
		}
	}
	if r, _ := e.list(e.anna, a.ID, "../.."); r.code != 400 {
		t.Errorf("list ..: %d", r.code)
	}
	if r, _ := e.list(e.anna, a.ID, ".ferrumnix"); r.code != 400 {
		t.Errorf("list internal: %d", r.code)
	}
	if r := e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Name: "a/b"}); r.code != 400 {
		t.Errorf("mkdir with slash: %d", r.code)
	}
}

func TestSymlinksDoNotEscape(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	outside := filepath.Join(t.TempDir(), "secret.txt")
	os.WriteFile(outside, []byte("geheim"), 0o600)
	if err := os.Symlink(outside, filepath.Join(e.m.areas.AbsRoot(a), "link.txt")); err != nil {
		t.Skip("symlinks not supported:", err)
	}
	_, entries := e.list(e.anna, a.ID, "")
	if names(entries) != "" {
		t.Fatalf("symlink listed: %s", names(entries))
	}
	r := e.do(e.anna, "GET", fmt.Sprintf("/file?area=%d&path=link.txt", a.ID), nil)
	if r.code == 200 || strings.Contains(string(r.body), "geheim") {
		t.Fatalf("symlink escaped: %d %q", r.code, r.body)
	}
}

func TestPersonalAreaIsPrivate(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "privat.txt", "x")

	// Weder ein anderes Konto noch der Administrator sieht den persönlichen Bereich.
	for _, u := range []auth.User{e.ben, e.admin} {
		if r, _ := e.list(u, a.ID, ""); r.code != 404 {
			t.Errorf("%s lists anna's area: %d", u.Username, r.code)
		}
		var areas []areaView
		e.do(u, "GET", "/areas", nil).json(t, &areas)
		for _, av := range areas {
			if av.ID == a.ID {
				t.Errorf("%s sees anna's area in the list", u.Username)
			}
		}
	}
}

func TestGrantsAndInheritance(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Familie/Rezepte", "kuchen.md", "Zucker")
	e.upload(e.anna, a.ID, "Steuer", "2026.pdf", "%PDF")

	// Anna gibt Ben den Ordner Familie zum Lesen.
	if r := e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Familie", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read}); r.code != 200 {
		t.Fatalf("grant: %d %s", r.code, r.body)
	}

	var areas []areaView
	e.do(e.ben, "GET", "/areas", nil).json(t, &areas)
	var shared *areaView
	for i := range areas {
		if areas[i].ID == a.ID {
			shared = &areas[i]
		}
	}
	if shared == nil || len(shared.EntryPoints) != 1 || shared.EntryPoints[0] != "Familie" || shared.RootLevel != None {
		t.Fatalf("ben's view of anna's area: %+v", shared)
	}
	// Geerbt nach unten, aber nicht nach oben oder zur Seite.
	if r, entries := e.list(e.ben, a.ID, "Familie/Rezepte"); r.code != 200 || names(entries) != "kuchen.md" {
		t.Fatalf("ben lists Rezepte: %d %s", r.code, names(entries))
	}
	if r, _ := e.list(e.ben, a.ID, ""); r.code != 404 {
		t.Fatalf("ben lists root: %d", r.code)
	}
	if r, _ := e.list(e.ben, a.ID, "Steuer"); r.code != 404 {
		t.Fatalf("ben lists Steuer: %d", r.code)
	}
	// Lesen ja, Schreiben nein.
	if r := e.upload(e.ben, a.ID, "Familie", "x.txt", "x"); r.code != 403 {
		t.Fatalf("ben uploads with read right: %d", r.code)
	}
	// Rechte vergeben darf Ben nicht.
	if r := e.do(e.ben, "GET", fmt.Sprintf("/acl?area=%d&path=Familie", a.ID), nil); r.code != 403 {
		t.Fatalf("ben reads acl: %d", r.code)
	}

	// Über eine Gruppe: Schreibrecht für alle in "Familie".
	g, err := e.groups.Create(ctx, "Familie")
	if err != nil {
		t.Fatal(err)
	}
	e.groups.SetMember(ctx, g.ID, e.ben.ID, true)
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Familie", PrincipalType: PrincipalGroup, PrincipalID: g.ID, Level: Write})
	if r := e.upload(e.ben, a.ID, "Familie", "x.txt", "x"); r.code != 201 {
		t.Fatalf("ben uploads with group write right: %d %s", r.code, r.body)
	}

	// Die Liste der Rechte zeigt eigene und geerbte Einträge mit Namen.
	r := e.do(e.anna, "GET", fmt.Sprintf("/acl?area=%d&path=Familie/Rezepte", a.ID), nil)
	var acl struct {
		Entries []ACLEntry `json:"entries"`
	}
	r.json(t, &acl)
	if len(acl.Entries) != 2 || !acl.Entries[0].Inherited || acl.Entries[0].Name == "" {
		t.Fatalf("acl entries: %+v", acl.Entries)
	}

	// Recht entziehen.
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Familie", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: None})
	e.groups.SetMember(ctx, g.ID, e.ben.ID, false)
	if r, _ := e.list(e.ben, a.ID, "Familie"); r.code != 404 {
		t.Fatalf("ben still lists after revoke: %d", r.code)
	}
}

func TestACLRejectsUnknownPrincipal(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	r := e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, PrincipalType: PrincipalUser, PrincipalID: 999, Level: Read})
	if r.code != 400 || r.errCode() != "invalid_principal" {
		t.Fatalf("unknown user: %d %s", r.code, r.body)
	}
	r = e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, PrincipalType: "robot", PrincipalID: e.ben.ID, Level: Read})
	if r.code != 400 {
		t.Fatalf("unknown principal type: %d", r.code)
	}
}

func TestAdminManagesSharedAreas(t *testing.T) {
	e := newEnv(t)
	r := e.do(e.anna, "POST", "/admin/areas", map[string]string{"name": "Haushalt", "kind": KindShared})
	if r.code != 403 {
		t.Fatalf("non-admin creates area: %d", r.code)
	}
	r = e.do(e.admin, "POST", "/admin/areas", map[string]string{"name": "Haushalt", "kind": KindShared})
	var created adminArea
	r.json(t, &created)
	if r.code != 201 || created.Kind != KindShared {
		t.Fatalf("create shared: %d %s", r.code, r.body)
	}
	// Der Administrator darf darin alles, Anna erst mit Recht.
	if r := e.upload(e.admin, created.ID, "", "liste.txt", "Milch"); r.code != 201 {
		t.Fatalf("admin upload: %d", r.code)
	}
	if r, _ := e.list(e.anna, created.ID, ""); r.code != 404 {
		t.Fatalf("anna without right: %d", r.code)
	}
	e.do(e.admin, "POST", "/acl", aclReq{Area: created.ID, PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Write})
	if r, entries := e.list(e.anna, created.ID, ""); r.code != 200 || names(entries) != "liste.txt" {
		t.Fatalf("anna with right: %d %s", r.code, names(entries))
	}

	if r := e.do(e.admin, "POST", fmt.Sprintf("/admin/areas/%d/rename", created.ID), map[string]string{"name": "Zuhause"}); r.code != 200 {
		t.Fatalf("rename area: %d", r.code)
	}
	if r := e.do(e.admin, "DELETE", fmt.Sprintf("/admin/areas/%d", created.ID), nil); r.code != 200 {
		t.Fatalf("delete area: %d", r.code)
	}
	// Die Dateien bleiben auf der Platte.
	if _, err := os.Stat(filepath.Join(created.Path, "liste.txt")); err != nil {
		t.Fatalf("files removed with area: %v", err)
	}
}

func TestMountAreaValidation(t *testing.T) {
	e := newEnv(t)
	nas := t.TempDir()
	os.WriteFile(filepath.Join(nas, "film.mp4"), []byte("x"), 0o644)

	for _, bad := range []map[string]string{
		{"name": "NAS", "kind": KindMount, "root": "relativ/pfad"},
		{"name": "NAS", "kind": KindMount, "root": filepath.Join(nas, "fehlt")},
		{"name": "NAS", "kind": KindMount, "root": filepath.Join(nas, "film.mp4")},
		{"name": "Daten", "kind": KindMount, "root": e.dataDir},
		{"name": "", "kind": KindMount, "root": nas},
		{"name": "X", "kind": "cloud"},
	} {
		if r := e.do(e.admin, "POST", "/admin/areas", bad); r.code != 400 {
			t.Errorf("accepted %v: %d", bad, r.code)
		}
	}
	r := e.do(e.admin, "POST", "/admin/areas", map[string]string{"name": "NAS", "kind": KindMount, "root": nas})
	var created adminArea
	r.json(t, &created)
	if r, entries := e.list(e.admin, created.ID, ""); r.code != 200 || names(entries) != "film.mp4" {
		t.Fatalf("mount list: %d %s", r.code, names(entries))
	}
}

func TestMkdirRenameKeepsRights(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	if r := e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Name: "Projekte"}); r.code != 201 {
		t.Fatalf("mkdir: %d", r.code)
	}
	if r := e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Name: "Projekte"}); r.code != 409 {
		t.Fatalf("mkdir twice: %d", r.code)
	}
	e.upload(e.anna, a.ID, "Projekte/Alt", "plan.md", "x")
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Projekte/Alt", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})

	if r := e.do(e.anna, "POST", "/rename", locReq{Area: a.ID, Path: "Projekte", Name: "Arbeit"}); r.code != 200 {
		t.Fatalf("rename: %d %s", r.code, r.body)
	}
	if r, entries := e.list(e.ben, a.ID, "Arbeit/Alt"); r.code != 200 || names(entries) != "plan.md" {
		t.Fatalf("right did not follow rename: %d %s", r.code, names(entries))
	}
	e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Name: "Andere"})
	if r := e.do(e.anna, "POST", "/rename", locReq{Area: a.ID, Path: "Andere", Name: "Arbeit"}); r.code != 409 {
		t.Fatalf("rename onto existing: %d", r.code)
	}
	if r := e.do(e.anna, "POST", "/rename", locReq{Area: a.ID, Path: "", Name: "x"}); r.code != 400 {
		t.Fatalf("rename root: %d", r.code)
	}
}

func TestMoveAndCopy(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Eingang", "a.txt", "A")
	e.upload(e.anna, a.ID, "Eingang", "b.txt", "B")
	e.upload(e.anna, a.ID, "Archiv", "a.txt", "alt")

	r := e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"Eingang/a.txt", "Eingang/b.txt", "fehlt.txt"}, ToArea: a.ID, ToPath: "Archiv"})
	var res struct {
		Done   int         `json:"done"`
		Errors []itemError `json:"errors"`
	}
	r.json(t, &res)
	if res.Done != 2 || len(res.Errors) != 1 || res.Errors[0].Error != "not_found" {
		t.Fatalf("move: %+v", res)
	}
	if _, entries := e.list(e.anna, a.ID, "Archiv"); names(entries) != "a (2).txt,a.txt,b.txt" {
		t.Fatalf("archive: %s", names(entries))
	}

	// In sich selbst verschieben geht nicht.
	r = e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"Archiv"}, ToArea: a.ID, ToPath: "Archiv"})
	r.json(t, &res)
	if res.Done != 0 || res.Errors[0].Error != "into_self" {
		t.Fatalf("move into self: %+v", res)
	}

	// Zwischen Bereichen: in einen gemeinsamen Bereich kopieren, dann verschieben.
	shared, _ := e.m.areas.CreateShared(context.Background(), "Familie")
	e.do(e.admin, "POST", "/acl", aclReq{Area: shared.ID, PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Write})
	r = e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"Archiv"}, ToArea: shared.ID, Copy: true})
	r.json(t, &res)
	if res.Done != 1 {
		t.Fatalf("copy across areas: %+v", res)
	}
	if _, entries := e.list(e.anna, shared.ID, "Archiv"); names(entries) != "a (2).txt,a.txt,b.txt" {
		t.Fatalf("copied folder: %s", names(entries))
	}
	r = e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"Archiv/b.txt"}, ToArea: shared.ID})
	r.json(t, &res)
	if res.Done != 1 {
		t.Fatalf("move across areas: %+v", res)
	}
	if _, entries := e.list(e.anna, a.ID, "Archiv"); names(entries) != "a (2).txt,a.txt" {
		t.Fatalf("source after move: %s", names(entries))
	}

	// Ohne Schreibrecht am Ziel geht nichts.
	r = e.do(e.ben, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"Eingang"}, ToArea: shared.ID})
	if r.code != 404 {
		t.Fatalf("ben moves into foreign area: %d", r.code)
	}
}

func TestTrash(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Ordner", "a.txt", "12345")
	e.upload(e.anna, a.ID, "", "b.txt", "x")
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Ordner", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})

	r := e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"Ordner", "b.txt"}})
	var res struct {
		Done int `json:"done"`
	}
	r.json(t, &res)
	if res.Done != 2 {
		t.Fatalf("delete: %s", r.body)
	}
	if _, entries := e.list(e.anna, a.ID, ""); names(entries) != "" {
		t.Fatalf("still listed: %s", names(entries))
	}
	// Rechte am gelöschten Ort sind weg; ein neuer Ordner gleichen Namens erbt sie nicht.
	var n int
	e.db.QueryRow("SELECT COUNT(*) FROM acl WHERE area_id = ?", a.ID).Scan(&n)
	if n != 0 {
		t.Fatalf("%d acl rows left after delete", n)
	}

	var items []trashItem
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", a.ID), nil).json(t, &items)
	if len(items) != 2 {
		t.Fatalf("trash: %+v", items)
	}
	var folder trashItem
	for _, it := range items {
		if it.OrigPath == "Ordner" {
			folder = it
		}
	}
	if !folder.IsDir || folder.Size != 5 || folder.DeletedBy != "anna" {
		t.Fatalf("trash item: %+v", folder)
	}
	// Ben sieht Annas Papierkorb nicht.
	var benItems []trashItem
	e.do(e.ben, "GET", fmt.Sprintf("/trash?area=%d", a.ID), nil).json(t, &benItems)
	if len(benItems) != 0 {
		t.Fatalf("ben sees trash: %+v", benItems)
	}

	// Wiederherstellen, auch wenn der Name inzwischen belegt ist.
	e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Name: "Ordner"})
	r = e.do(e.anna, "POST", fmt.Sprintf("/trash/%d/restore", folder.ID), nil)
	var restored map[string]string
	r.json(t, &restored)
	if r.code != 200 || restored["path"] != "Ordner (2)" {
		t.Fatalf("restore: %d %s", r.code, r.body)
	}
	if _, entries := e.list(e.anna, a.ID, "Ordner (2)"); names(entries) != "a.txt" {
		t.Fatalf("restored content: %s", names(entries))
	}

	// Endgültig löschen und automatisch leeren.
	for _, it := range items {
		if it.OrigPath == "b.txt" {
			if r := e.do(e.anna, "DELETE", fmt.Sprintf("/trash/%d", it.ID), nil); r.code != 200 {
				t.Fatalf("delete forever: %d", r.code)
			}
		}
	}
	e.upload(e.anna, a.ID, "", "c.txt", "x")
	e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"c.txt"}})
	if n, err := e.m.purgeTrash(context.Background(), time.Now().Add(time.Hour)); err != nil || n != 1 {
		t.Fatalf("purge: %d %v", n, err)
	}
	trashDir := filepath.Join(e.m.areas.AbsRoot(a), internalDir, "trash")
	if left, _ := os.ReadDir(trashDir); len(left) != 0 {
		t.Fatalf("trash folder not empty: %d entries", len(left))
	}
}

func TestSearchRespectsRights(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Familie", "kuchen.md", "Ein Rezept mit viel Zucker und Äpfeln")
	e.upload(e.anna, a.ID, "Steuer", "zucker-rechnung_2026.txt", "Zuckerfabrik GmbH")
	b := e.personal(e.ben)
	e.upload(e.ben, b.ID, "", "einkauf.txt", "Zucker kaufen")

	if _, err := e.m.index.ScanAll(ctx); err != nil {
		t.Fatal(err)
	}
	search := func(u auth.User, q string) []SearchHit {
		var hits []SearchHit
		e.do(u, "GET", "/search?q="+url.QueryEscape(q), nil).json(t, &hits)
		return hits
	}
	paths := func(hits []SearchHit) string {
		var p []string
		for _, h := range hits {
			p = append(p, h.Path)
		}
		return strings.Join(p, ",")
	}

	if got := search(e.anna, "zucker"); len(got) != 2 {
		t.Fatalf("anna finds %s", paths(got))
	}
	// Umlaute und Akzente spielen keine Rolle, Teilwörter am Anfang genügen.
	if got := search(e.anna, "apfeln"); paths(got) != "Familie/kuchen.md" {
		t.Fatalf("diacritics: %s", paths(got))
	}
	if got := search(e.anna, "rechnung 2026"); paths(got) != "Steuer/zucker-rechnung_2026.txt" {
		t.Fatalf("file name parts: %s", paths(got))
	}
	hit := search(e.anna, "Rezept")[0]
	if !strings.Contains(hit.Snippet, markStart+"Rezept"+markEnd) {
		t.Fatalf("snippet without marks: %q", hit.Snippet)
	}

	if got := search(e.ben, "zucker"); paths(got) != "einkauf.txt" {
		t.Fatalf("ben finds %s", paths(got))
	}
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Familie", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	if got := search(e.ben, "zucker"); len(got) != 2 {
		t.Fatalf("ben with grant finds %s", paths(got))
	}

	// Änderungen von außen holt der Abgleich herein, Gelöschtes fliegt raus.
	root := e.m.areas.AbsRoot(a)
	os.WriteFile(filepath.Join(root, "Familie", "neu.txt"), []byte("Zucker von außen"), 0o644)
	os.Remove(filepath.Join(root, "Familie", "kuchen.md"))
	e.m.index.ScanAll(ctx)
	if got := search(e.ben, "zucker"); !strings.Contains(paths(got), "Familie/neu.txt") || strings.Contains(paths(got), "kuchen") {
		t.Fatalf("after external change: %s", paths(got))
	}
	if got := search(e.anna, `"`); len(got) != 0 {
		t.Fatalf("empty query: %+v", got)
	}
}

func TestZipDownload(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Fotos/Juni", "1.jpg", "eins")
	r := e.do(e.anna, "GET", fmt.Sprintf("/zip?area=%d&path=Fotos", a.ID), nil)
	if r.code != 200 || r.header.Get("Content-Type") != "application/zip" || !bytes.HasPrefix(r.body, []byte("PK")) {
		t.Fatalf("zip: %d %v", r.code, r.header)
	}
	if !bytes.Contains(r.body, []byte("Fotos/Juni/1.jpg")) {
		t.Fatal("zip lacks entry name")
	}
}

func TestSearchKindFilter(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Urlaub", "strand.jpg", "kein echtes Bild")
	e.upload(e.anna, a.ID, "Urlaub", "strand-notizen.md", "Strand und Meer")
	e.upload(e.anna, a.ID, "Urlaub", "strand.mp4", "kein echtes Video")
	if _, err := e.m.index.ScanAll(ctx); err != nil {
		t.Fatal(err)
	}
	search := func(query string) []string {
		var hits []SearchHit
		e.do(e.anna, "GET", "/search?"+query, nil).json(t, &hits)
		var p []string
		for _, h := range hits {
			p = append(p, h.Path)
		}
		slices.Sort(p)
		return p
	}
	if got := search("q=strand&kind=image"); strings.Join(got, ",") != "Urlaub/strand.jpg" {
		t.Fatalf("image: %v", got)
	}
	if got := search("q=strand&kind=document"); strings.Join(got, ",") != "Urlaub/strand-notizen.md" {
		t.Fatalf("document: %v", got)
	}
	// Ohne Suchwort: alle Einträge der Art, keine Ordner.
	if got := search("kind=video"); strings.Join(got, ",") != "Urlaub/strand.mp4" {
		t.Fatalf("video without query: %v", got)
	}
	if got := search("q=strand"); len(got) != 3 {
		t.Fatalf("without kind: %v", got)
	}
	if r := e.do(e.anna, "GET", "/search?q=strand&kind=exe", nil); r.code != http.StatusBadRequest {
		t.Fatalf("unknown kind: %d", r.code)
	}
}

// Die Seite "Bereiche" der Einstellungen liest und setzt Rechte an der Wurzel eines Bereichs:
// Administratoren dürfen das in gemeinsamen Bereichen, nicht in persönlichen Bereichen anderer.
func TestACLAreaRootForAdmins(t *testing.T) {
	e := newEnv(t)
	shared, err := e.m.areas.CreateShared(context.Background(), "Familie")
	if err != nil {
		t.Fatal(err)
	}
	if r := e.do(e.admin, "POST", "/acl", aclReq{Area: shared.ID, Path: "", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read}); r.code != 200 {
		t.Fatalf("grant root: %d %s", r.code, r.body)
	}
	var acl struct {
		Path     string     `json:"path"`
		AreaKind string     `json:"areaKind"`
		Entries  []ACLEntry `json:"entries"`
	}
	e.do(e.admin, "GET", fmt.Sprintf("/acl?area=%d&path=", shared.ID), nil).json(t, &acl)
	if acl.Path != "" || acl.AreaKind != "shared" || len(acl.Entries) != 1 || acl.Entries[0].Inherited || acl.Entries[0].Level != Read {
		t.Fatalf("root acl: %+v", acl)
	}
	if r, _ := e.list(e.ben, shared.ID, ""); r.code != 200 {
		t.Fatalf("ben lists shared root: %d", r.code)
	}
	// Ben darf die Rechte nicht sehen, der Administrator die des persönlichen Bereichs von Anna nicht.
	if r := e.do(e.ben, "GET", fmt.Sprintf("/acl?area=%d&path=", shared.ID), nil); r.code != 403 {
		t.Fatalf("ben reads root acl: %d", r.code)
	}
	a := e.personal(e.anna)
	if r := e.do(e.admin, "GET", fmt.Sprintf("/acl?area=%d&path=", a.ID), nil); r.code != 404 {
		t.Fatalf("admin reads anna's root acl: %d", r.code)
	}
}
