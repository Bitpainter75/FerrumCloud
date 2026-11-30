package files

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// --- Linkparser ---

func targets(src string) []string {
	var out []string
	for _, r := range scanLinks(src) {
		out = append(out, r.raw)
	}
	return out
}

func TestScanLinks(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []string
	}{
		{"inline", "Siehe [A](a.md) und [B](sub/b.md#teil).", []string{"a.md", "sub/b.md#teil"}},
		{"image", "![Bild](bilder/x.png)", []string{"bilder/x.png"}},
		{"angle", "[A](<mit leer.md>)", []string{"mit leer.md"}},
		{"title", `[A](a.md "Titel") [B](b.md 'T') [C](c.md (T))`, []string{"a.md", "b.md", "c.md"}},
		{"parens in target", "[A](datei(1).md)", []string{"datei(1).md"}},
		{"inline code", "`[A](a.md)` aber [B](b.md) und ``x [C](c.md) ``", []string{"b.md"}},
		{"fenced code", "```\n[A](a.md)\n```\n[B](b.md)\n~~~go\n[C](c.md)\n~~~\n", []string{"b.md"}},
		{"indented fence", "   ```\n[A](a.md)\n   ```\n", nil},
		{"escapes", `\[A](a.md) [B\]](b.md)`, []string{"b.md"}},
		{"image in link", "[![x](i.png)](z.md)", []string{"z.md", "i.png"}},
		{"not a link", "[A] (a.md) [B]", nil},
		{"external kept in scan", "[x](https://example.org) [y](/abs.md) [z](#anker)", []string{"https://example.org", "/abs.md", "#anker"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := targets(c.src)
			if strings.Join(got, "|") != strings.Join(c.want, "|") {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestResolveLink(t *testing.T) {
	cases := []struct {
		dir, raw, want string
		ok             bool
	}{
		{"", "a.md", "a.md", true},
		{"docs", "a.md", "docs/a.md", true},
		{"docs/x", "../a.md#h", "docs/a.md", true},
		{"docs", "./b%20c.md", "docs/b c.md", true},
		{"docs", "sub/", "docs/sub", true},
		{"docs", "../../a.md", "", false},
		{"", "https://x.org/a.md", "", false},
		{"", "mailto:a@b.c", "", false},
		{"", "/a.md", "", false},
		{"", "#anker", "", false},
		{"", "..", "", false},
		{"docs", `a\_b.md`, "docs/a_b.md", true},
	}
	for _, c := range cases {
		got, ok := resolveLink(c.dir, c.raw)
		if ok != c.ok || got != c.want {
			t.Errorf("resolveLink(%q, %q) = %q, %v; want %q, %v", c.dir, c.raw, got, ok, c.want, c.ok)
		}
	}
	if got := extractLinks("[a](b.md) [a2](b.md) [c](https://x) ![i](../i.png)", "docs/x.md"); strings.Join(got, ",") != "docs/b.md,i.png" {
		t.Fatalf("extractLinks = %v", got)
	}
}

func TestRelativeTarget(t *testing.T) {
	cases := map[[2]string]string{
		{"", "a.md"}:              "a.md",
		{"docs", "docs/a.md"}:     "a.md",
		{"docs", "a.md"}:          "../a.md",
		{"docs/x", "docs/y/a.md"}: "../y/a.md",
		{"", "docs/a.md"}:         "docs/a.md",
		{"a/b", "a/b/c/d.md"}:     "c/d.md",
	}
	for in, want := range cases {
		if got := relativeTarget(in[0], in[1]); got != want {
			t.Errorf("relativeTarget(%q, %q) = %q, want %q", in[0], in[1], got, want)
		}
	}
}

func TestRelinkContentKeepsStyle(t *testing.T) {
	src := "[a](./alt.md#x) [b](<alt.md>) [c](alt.md?v=1) [d](anders.md) [e](https://x/alt.md)\n```\n[f](alt.md)\n```\n"
	got := relinkContent(src, "", "", "alt.md", "neu name.md")
	want := "[a](./neu%20name.md#x) [b](<neu name.md>) [c](neu%20name.md?v=1) [d](anders.md) [e](https://x/alt.md)\n```\n[f](alt.md)\n```\n"
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// --- Text lesen und schreiben ---

func (e *env) putText(u auth.User, area int64, p, etag, content string, create bool) resp {
	e.t.Helper()
	q := url.Values{"area": {fmt.Sprint(area)}, "path": {p}, "etag": {etag}}
	if create {
		q.Set("create", "1")
	}
	return e.do(u, "PUT", "/text?"+q.Encode(), []byte(content))
}

func (e *env) getText(u auth.User, area int64, p string) (resp, map[string]any) {
	e.t.Helper()
	q := url.Values{"area": {fmt.Sprint(area)}, "path": {p}}
	r := e.do(u, "GET", "/text?"+q.Encode(), nil)
	var out map[string]any
	if r.code == 200 {
		r.json(e.t, &out)
	}
	return r, out
}

func (e *env) readDisk(a Area, p string) string {
	e.t.Helper()
	data, err := os.ReadFile(filepath.Join(e.m.areas.AbsRoot(a), filepath.FromSlash(p)))
	if err != nil {
		e.t.Fatal(err)
	}
	return string(data)
}

func (e *env) versions(u auth.User, area int64, p string) []versionInfo {
	e.t.Helper()
	var out []versionInfo
	q := url.Values{"area": {fmt.Sprint(area)}, "path": {p}}
	e.do(u, "GET", "/versions?"+q.Encode(), nil).json(e.t, &out)
	return out
}

func TestTextReadWriteConflict(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)

	// Neu anlegen geht nur mit create=1.
	if r := e.putText(e.anna, a.ID, "Notizen/neu.md", "", "x", false); r.code != 404 {
		t.Fatalf("put without create: %d", r.code)
	}
	if r := e.putText(e.anna, a.ID, "neu.md", "", "# Hallo", true); r.code != 200 {
		t.Fatalf("create: %d %s", r.code, r.body)
	}
	r, got := e.getText(e.anna, a.ID, "neu.md")
	if r.code != 200 || got["content"] != "# Hallo" || got["etag"] != textETag([]byte("# Hallo")) || got["level"].(float64) != float64(Manage) {
		t.Fatalf("get: %d %v", r.code, got)
	}
	etag := got["etag"].(string)

	r = e.putText(e.anna, a.ID, "neu.md", etag, "# Hallo Welt", false)
	var res textResult
	r.json(t, &res)
	if r.code != 200 || res.ETag != textETag([]byte("# Hallo Welt")) || e.readDisk(a, "neu.md") != "# Hallo Welt" {
		t.Fatalf("save: %d %s", r.code, r.body)
	}
	// Mit dem alten etag: Konflikt samt aktuellem Stand.
	r = e.putText(e.anna, a.ID, "neu.md", etag, "überschrieben", false)
	var conflict map[string]string
	r.json(t, &conflict)
	if r.code != 409 || conflict["error"] != "conflict" || conflict["etag"] != res.ETag {
		t.Fatalf("conflict: %d %s", r.code, r.body)
	}
	if e.readDisk(a, "neu.md") != "# Hallo Welt" {
		t.Fatal("conflicting save was written")
	}
	// Keine Zwischendateien übrig.
	if left, _ := os.ReadDir(filepath.Join(e.m.areas.AbsRoot(a), internalDir, "tmp")); len(left) != 0 {
		t.Fatalf("%d temporary files left", len(left))
	}
}

func TestTextLimits(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "bild.jpg", "jpg")
	if r, _ := e.getText(e.anna, a.ID, "bild.jpg"); r.code != 415 || r.errCode() != "not_text" {
		t.Fatalf("not text: %d %s", r.code, r.body)
	}
	if r := e.putText(e.anna, a.ID, "x.exe", "", "x", true); r.code != 415 {
		t.Fatalf("put not text: %d", r.code)
	}
	big := strings.Repeat("x", maxTextFile+1)
	os.WriteFile(filepath.Join(e.m.areas.AbsRoot(a), "gross.txt"), []byte(big), 0o644)
	if r, _ := e.getText(e.anna, a.ID, "gross.txt"); r.code != 413 || r.errCode() != "too_large" {
		t.Fatalf("too large: %d %s", r.code, r.body)
	}
	if r := e.putText(e.anna, a.ID, "neu.txt", "", big, true); r.code != 400 {
		t.Fatalf("put too large: %d", r.code)
	}
	if r := e.putText(e.anna, a.ID, "neu.txt", "", "\xff\xfe", true); r.code != 400 {
		t.Fatalf("put invalid utf-8: %d", r.code)
	}
	if r, _ := e.getText(e.anna, a.ID, "fehlt.md"); r.code != 404 {
		t.Fatalf("missing: %d", r.code)
	}
}

func TestTextRights(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.putText(e.anna, a.ID, "Familie/plan.md", "", "", true) // Ordner fehlt: 404
	e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Name: "Familie"})
	if r := e.putText(e.anna, a.ID, "Familie/plan.md", "", "Plan", true); r.code != 200 {
		t.Fatalf("create in folder: %d %s", r.code, r.body)
	}
	if r, _ := e.getText(e.ben, a.ID, "Familie/plan.md"); r.code != 404 {
		t.Fatalf("foreign read: %d", r.code)
	}
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Familie", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	r, got := e.getText(e.ben, a.ID, "Familie/plan.md")
	if r.code != 200 {
		t.Fatalf("read with right: %d", r.code)
	}
	if r := e.putText(e.ben, a.ID, "Familie/plan.md", got["etag"].(string), "Bens Plan", false); r.code != 403 {
		t.Fatalf("write with read right: %d", r.code)
	}
	var vs []versionInfo
	q := url.Values{"area": {fmt.Sprint(a.ID)}, "path": {"Familie/plan.md"}}
	if r := e.do(e.ben, "GET", "/versions?"+q.Encode(), nil); r.code != 200 {
		t.Fatalf("versions with read right: %d", r.code)
	} else {
		r.json(t, &vs)
	}
}

func TestVersionsCoalesceLimitRestore(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	now := time.Unix(1_800_000_000, 0)
	e.m.now = func() time.Time { return now }

	etag := func() string {
		_, got := e.getText(e.anna, a.ID, "seite.md")
		return got["etag"].(string)
	}
	e.putText(e.anna, a.ID, "seite.md", "", "v1", true)
	e.putText(e.anna, a.ID, "seite.md", etag(), "v2", false) // Version v1
	now = now.Add(time.Minute)
	e.putText(e.anna, a.ID, "seite.md", etag(), "v3", false) // zusammengefasst: keine neue
	if vs := e.versions(e.anna, a.ID, "seite.md"); len(vs) != 1 || vs[0].Author != "anna" {
		t.Fatalf("after coalesce: %+v", vs)
	}
	// Unveränderter Inhalt legt keine Version an.
	now = now.Add(time.Hour)
	e.putText(e.anna, a.ID, "seite.md", etag(), "v3", false)
	if vs := e.versions(e.anna, a.ID, "seite.md"); len(vs) != 1 {
		t.Fatalf("same content created a version: %d", len(vs))
	}
	e.putText(e.anna, a.ID, "seite.md", etag(), "v4", false) // nach einer Stunde: Version v3
	vs := e.versions(e.anna, a.ID, "seite.md")
	if len(vs) != 2 {
		t.Fatalf("versions: %+v", vs)
	}

	var first versionInfo
	e.do(e.anna, "GET", fmt.Sprintf("/versions/%d", vs[1].ID), nil).json(t, &first)
	if first.Content != "v1" || first.Path != "seite.md" {
		t.Fatalf("version content: %+v", first)
	}
	if r := e.do(e.ben, "GET", fmt.Sprintf("/versions/%d", vs[1].ID), nil); r.code != 404 {
		t.Fatalf("foreign version: %d", r.code)
	}

	// Zurückholen: mit falschem etag Konflikt, mit richtigem neuer Stand und Notiz.
	if r := e.do(e.anna, "POST", fmt.Sprintf("/versions/%d/restore", vs[1].ID), map[string]string{"etag": "falsch"}); r.code != 409 {
		t.Fatalf("restore with wrong etag: %d", r.code)
	}
	if r := e.do(e.anna, "POST", fmt.Sprintf("/versions/%d/restore", vs[1].ID), map[string]string{"etag": etag()}); r.code != 200 {
		t.Fatalf("restore: %d %s", r.code, r.body)
	}
	if e.readDisk(a, "seite.md") != "v1" {
		t.Fatal("restore did not write")
	}
	vs = e.versions(e.anna, a.ID, "seite.md")
	if len(vs) != 3 || vs[0].Note != "restored" {
		t.Fatalf("after restore: %+v", vs)
	}
	if r := e.do(e.ben, "POST", fmt.Sprintf("/versions/%d/restore", vs[0].ID), map[string]string{"etag": etag()}); r.code != 404 {
		t.Fatalf("foreign restore: %d", r.code)
	}

	// Obergrenze: höchstens maxVersions, die ältesten fallen weg.
	for i := 0; i < maxVersions+5; i++ {
		e.m.saveVersion(context.Background(), a.ID, "seite.md", []byte(fmt.Sprint(i)), "", e.anna.ID, false)
	}
	vs = e.versions(e.anna, a.ID, "seite.md")
	if len(vs) != maxVersions {
		t.Fatalf("%d versions kept", len(vs))
	}
}

// --- Linkgraph und Mitziehen ---

func (e *env) backlinks(u auth.User, area int64, p string) []string {
	e.t.Helper()
	var out []backlink
	q := url.Values{"area": {fmt.Sprint(area)}, "path": {p}}
	e.do(u, "GET", "/backlinks?"+q.Encode(), nil).json(e.t, &out)
	var paths []string
	for _, b := range out {
		paths = append(paths, b.Path)
	}
	return paths
}

func TestBacklinks(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.personal(e.anna)
	e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Name: "Privat"})
	e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Name: "Offen"})
	e.putText(e.anna, a.ID, "ziel.md", "", "Ziel", true)
	e.putText(e.anna, a.ID, "Privat/geheim.md", "", "[z](../ziel.md)", true)
	e.putText(e.anna, a.ID, "Offen/info.md", "", "[z](../ziel.md) `[nicht](../ziel.md)`", true)
	// Von außen angelegt: der Indexer liest Links beim Abgleich.
	os.WriteFile(filepath.Join(e.m.areas.AbsRoot(a), "extern.md"), []byte("[z](ziel.md)"), 0o644)
	if _, err := e.m.index.ScanAll(ctx); err != nil {
		t.Fatal(err)
	}

	if got := e.backlinks(e.anna, a.ID, "ziel.md"); strings.Join(got, ",") != "Offen/info.md,Privat/geheim.md,extern.md" {
		t.Fatalf("backlinks: %v", got)
	}
	// Ben darf ziel.md und Offen lesen, aber nicht Privat.
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "ziel.md", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Offen", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	if got := e.backlinks(e.ben, a.ID, "ziel.md"); strings.Join(got, ",") != "Offen/info.md" {
		t.Fatalf("ben's backlinks: %v", got)
	}
	// Gelöschte Quelle verschwindet aus dem Graph.
	e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"extern.md"}})
	if got := e.backlinks(e.anna, a.ID, "ziel.md"); len(got) != 2 {
		t.Fatalf("after delete: %v", got)
	}
}

func TestRenameUpdatesLinks(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Name: "Docs"})
	e.putText(e.anna, a.ID, "Docs/alt.md", "", "Alt", true)
	e.putText(e.anna, a.ID, "index.md", "", "Start [Alt](Docs/alt.md#oben) und ![B](Docs/bild.png)", true)
	e.putText(e.anna, a.ID, "Docs/nachbar.md", "", "[x](./alt.md)", true)

	if r := e.do(e.anna, "POST", "/rename", locReq{Area: a.ID, Path: "Docs/alt.md", Name: "neu.md"}); r.code != 200 {
		t.Fatalf("rename: %d %s", r.code, r.body)
	}
	if got := e.readDisk(a, "index.md"); got != "Start [Alt](Docs/neu.md#oben) und ![B](Docs/bild.png)" {
		t.Fatalf("index.md: %q", got)
	}
	if got := e.readDisk(a, "Docs/nachbar.md"); got != "[x](./neu.md)" {
		t.Fatalf("nachbar.md: %q", got)
	}
	vs := e.versions(e.anna, a.ID, "index.md")
	if len(vs) == 0 || vs[0].Note != "links updated" {
		t.Fatalf("versions of index.md: %+v", vs)
	}
	if got := e.backlinks(e.anna, a.ID, "Docs/neu.md"); len(got) != 2 {
		t.Fatalf("backlinks after rename: %v", got)
	}
	if got := e.backlinks(e.anna, a.ID, "Docs/alt.md"); len(got) != 0 {
		t.Fatalf("old backlinks left: %v", got)
	}
}

func TestMoveFolderUpdatesLinksBothWays(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	for _, d := range []string{"Projekt", "Archiv"} {
		e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Name: d})
	}
	e.putText(e.anna, a.ID, "start.md", "", "[P](Projekt/plan.md)", true)
	e.putText(e.anna, a.ID, "Projekt/plan.md", "", "[S](../start.md) [N](notiz.md)", true)
	e.putText(e.anna, a.ID, "Projekt/notiz.md", "", "Notiz", true)
	// Versionen der verschobenen Datei sollen mitwandern.
	now := time.Unix(1_800_000_000, 0)
	e.m.now = func() time.Time { return now }
	_, got := e.getText(e.anna, a.ID, "Projekt/notiz.md")
	e.putText(e.anna, a.ID, "Projekt/notiz.md", got["etag"].(string), "Notiz 2", false)

	r := e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"Projekt"}, ToArea: a.ID, ToPath: "Archiv"})
	var res struct {
		Done int `json:"done"`
	}
	r.json(t, &res)
	if res.Done != 1 {
		t.Fatalf("move: %s", r.body)
	}
	if got := e.readDisk(a, "start.md"); got != "[P](Archiv/Projekt/plan.md)" {
		t.Fatalf("link from outside: %q", got)
	}
	if got := e.readDisk(a, "Archiv/Projekt/plan.md"); got != "[S](../../start.md) [N](notiz.md)" {
		t.Fatalf("links inside: %q", got)
	}
	if vs := e.versions(e.anna, a.ID, "Archiv/Projekt/notiz.md"); len(vs) != 1 {
		t.Fatalf("versions did not follow: %+v", vs)
	}
	if got := e.backlinks(e.anna, a.ID, "start.md"); strings.Join(got, ",") != "Archiv/Projekt/plan.md" {
		t.Fatalf("backlinks of start.md: %v", got)
	}
}

func TestVersionsGoWithFinalDelete(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.putText(e.anna, a.ID, "weg.md", "", "eins", true)
	_, got := e.getText(e.anna, a.ID, "weg.md")
	e.putText(e.anna, a.ID, "weg.md", got["etag"].(string), "zwei", false)
	count := func() int {
		var n int
		e.db.QueryRow("SELECT COUNT(*) FROM file_versions WHERE area_id = ?", a.ID).Scan(&n)
		return n
	}
	if count() != 1 {
		t.Fatalf("versions before: %d", count())
	}
	e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"weg.md"}})
	if count() != 1 {
		t.Fatal("versions removed while in trash")
	}
	var items []trashItem
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", a.ID), nil).json(t, &items)
	e.do(e.anna, "DELETE", fmt.Sprintf("/trash/%d", items[0].ID), nil)
	if count() != 0 {
		t.Fatalf("versions left after final delete: %d", count())
	}
}
