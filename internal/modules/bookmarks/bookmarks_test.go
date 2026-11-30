package bookmarks

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/store"
)

type env struct {
	t    *testing.T
	db   *sql.DB
	m    *Module
	anna auth.User
	ben  auth.User
}

func newEnv(t *testing.T) *env {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	e := &env{t: t, db: db, m: New(db, nil)}
	e.m.now = func() time.Time { return time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC) }
	for i, name := range []string{"anna", "ben"} {
		res, err := db.Exec("INSERT INTO users(username, password_hash, is_admin, created_at) VALUES(?, 'x', ?, 0)", name, i == 1)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		u := auth.User{ID: id, Username: name, IsAdmin: i == 1}
		if i == 0 {
			e.anna = u
		} else {
			e.ben = u
		}
	}
	return e
}

type resp struct {
	code   int
	body   []byte
	header http.Header
}

func (r resp) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.body, v); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
}

func (r resp) errCode() string {
	var m map[string]any
	json.Unmarshal(r.body, &m)
	s, _ := m["error"].(string)
	return s
}

func (e *env) serve(u auth.User, req *http.Request) resp {
	req = req.WithContext(auth.WithUser(req.Context(), u))
	rec := httptest.NewRecorder()
	e.m.Routes().ServeHTTP(rec, req)
	return resp{rec.Code, rec.Body.Bytes(), rec.Header()}
}

func (e *env) do(u auth.User, method, target string, body any) resp {
	e.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	return e.serve(u, httptest.NewRequest(method, target, rd))
}

func (e *env) must(u auth.User, method, target string, body any, want int) resp {
	e.t.Helper()
	r := e.do(u, method, target, body)
	if r.code != want {
		e.t.Fatalf("%s %s: %d %s (want %d)", method, target, r.code, r.body, want)
	}
	return r
}

func (e *env) folder(u auth.User, name string, parent int64) Folder {
	e.t.Helper()
	var f Folder
	e.must(u, "POST", "/folders", map[string]any{"name": name, "parentId": parent}, 201).decode(e.t, &f)
	return f
}

func (e *env) bookmark(u auth.User, body map[string]any) withDuplicate {
	e.t.Helper()
	if _, ok := body["fetch"]; !ok {
		body["fetch"] = false
	}
	var b withDuplicate
	e.must(u, "POST", "/bookmarks", body, 201).decode(e.t, &b)
	return b
}

func (e *env) list(u auth.User, query string) ([]Bookmark, int64) {
	e.t.Helper()
	var out struct {
		Items []Bookmark `json:"items"`
		Total int64      `json:"total"`
	}
	e.must(u, "GET", "/bookmarks?"+query, nil, 200).decode(e.t, &out)
	return out.Items, out.Total
}

func titles(list []Bookmark) string {
	var s []string
	for _, b := range list {
		s = append(s, b.Title)
	}
	return strings.Join(s, ",")
}

func (e *env) count(table string) int {
	var n int
	if err := e.db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

// Jede Person sieht nur ihre eigenen Lesezeichen; fremde Nummern sind auf jedem Weg 404.
func TestForeignAccountGetsNotFound(t *testing.T) {
	e := newEnv(t)
	f := e.folder(e.anna, "Privat", 0)
	b := e.bookmark(e.anna, map[string]any{"url": "https://a.example/", "title": "A", "folderId": f.ID, "tags": []string{"geheim"}})
	var tags []Tag
	e.must(e.anna, "GET", "/tags", nil, 200).decode(t, &tags)
	if len(tags) != 1 {
		t.Fatalf("tags %+v", tags)
	}
	e.db.Exec("UPDATE bookmarks SET icon = ?, icon_type = 'image/png' WHERE id = ?", tinyPNG(t), b.ID)

	cases := []struct {
		method, target string
		body           any
	}{
		{"PUT", fmt.Sprintf("/folders/%d", f.ID), map[string]any{"name": "X"}},
		{"DELETE", fmt.Sprintf("/folders/%d", f.ID), nil},
		{"POST", "/folders", map[string]any{"name": "Unter", "parentId": f.ID}},
		{"PUT", fmt.Sprintf("/tags/%d", tags[0].ID), map[string]any{"name": "Y"}},
		{"DELETE", fmt.Sprintf("/tags/%d", tags[0].ID), nil},
		{"PUT", fmt.Sprintf("/bookmarks/%d", b.ID), map[string]any{"title": "gekapert"}},
		{"DELETE", fmt.Sprintf("/bookmarks/%d", b.ID), nil},
		{"POST", fmt.Sprintf("/bookmarks/%d/refresh", b.ID), nil},
		{"GET", fmt.Sprintf("/bookmarks/%d/icon", b.ID), nil},
		{"GET", fmt.Sprintf("/bookmarks/%d", b.ID), nil},
		{"POST", "/bookmarks", map[string]any{"url": "https://b.example/", "folderId": f.ID, "fetch": false}},
		{"PUT", "/bookmarks/999", map[string]any{"title": "x"}},
	}
	for _, c := range cases {
		r := e.do(e.ben, c.method, c.target, c.body)
		if r.code != 404 || r.errCode() != "not_found" {
			t.Errorf("%s %s: %d %s", c.method, c.target, r.code, r.body)
		}
	}
	// Liste, Ordner, Schlagworte, Export und Stapel zeigen nichts Fremdes.
	if items, total := e.list(e.ben, ""); len(items) != 0 || total != 0 {
		t.Fatalf("ben sees %+v", items)
	}
	if items, _ := e.list(e.ben, "q=A"); len(items) != 0 {
		t.Fatal("search leaks")
	}
	var folders []Folder
	e.must(e.ben, "GET", "/folders", nil, 200).decode(t, &folders)
	var btags []Tag
	e.must(e.ben, "GET", "/tags", nil, 200).decode(t, &btags)
	if len(folders) != 0 || len(btags) != 0 {
		t.Fatalf("ben sees folders %v tags %v", folders, btags)
	}
	if exp := e.must(e.ben, "GET", "/export", nil, 200); bytes.Contains(exp.body, []byte("a.example")) {
		t.Fatal("export leaks")
	}
	var res struct{ Count int }
	e.must(e.ben, "POST", "/bookmarks/batch", map[string]any{"ids": []int64{b.ID}, "action": "delete"}, 200).decode(t, &res)
	if res.Count != 0 {
		t.Fatal("batch touched foreign bookmark")
	}
	r := e.do(e.ben, "POST", "/bookmarks/batch", map[string]any{"ids": []int64{b.ID}, "action": "move", "folderId": f.ID})
	if r.code != 404 {
		t.Fatalf("batch move into foreign folder: %d", r.code)
	}
	// Anna hat noch alles.
	if items, _ := e.list(e.anna, ""); len(items) != 1 || items[0].Title != "A" {
		t.Fatalf("anna lost data: %+v", items)
	}
	// Ohne Anmeldung gar nichts.
	rec := httptest.NewRecorder()
	e.m.Routes().ServeHTTP(rec, httptest.NewRequest("GET", "/bookmarks", nil))
	if rec.Code != 401 {
		t.Fatalf("anonymous: %d", rec.Code)
	}
}

func TestFolderCycleAndDuplicates(t *testing.T) {
	e := newEnv(t)
	a := e.folder(e.anna, "A", 0)
	b := e.folder(e.anna, "B", a.ID)
	c := e.folder(e.anna, "C", b.ID)
	for _, target := range []int64{a.ID, b.ID, c.ID} {
		r := e.do(e.anna, "PUT", fmt.Sprintf("/folders/%d", a.ID), map[string]any{"parentId": target})
		if r.code != 400 || r.errCode() != "folder_cycle" {
			t.Fatalf("move A under %d: %d %s", target, r.code, r.body)
		}
	}
	// C nach oben: erlaubt.
	var moved Folder
	e.must(e.anna, "PUT", fmt.Sprintf("/folders/%d", c.ID), map[string]any{"parentId": 0}, 200).decode(t, &moved)
	if moved.ParentID != 0 {
		t.Fatalf("moved %+v", moved)
	}
	// Gleicher Name unter demselben Eltern: 409; unter anderem Eltern erlaubt.
	if r := e.do(e.anna, "POST", "/folders", map[string]any{"name": "A", "parentId": 0}); r.code != 409 || r.errCode() != "folder_exists" {
		t.Fatalf("duplicate: %d %s", r.code, r.body)
	}
	e.folder(e.anna, "A", b.ID)
	if r := e.do(e.anna, "PUT", fmt.Sprintf("/folders/%d", c.ID), map[string]any{"name": "A"}); r.code != 409 {
		t.Fatalf("rename onto existing: %d", r.code)
	}
	if r := e.do(e.anna, "POST", "/folders", map[string]any{"name": "  "}); r.code != 400 || r.errCode() != "invalid_name" {
		t.Fatalf("empty name: %d %s", r.code, r.body)
	}
	// Eine andere Person darf denselben Namen haben.
	e.folder(e.ben, "A", 0)
}

func TestDeleteFolderWithSubfolders(t *testing.T) {
	e := newEnv(t)
	a := e.folder(e.anna, "A", 0)
	b := e.folder(e.anna, "B", a.ID)
	keep := e.folder(e.anna, "Bleibt", 0)
	e.bookmark(e.anna, map[string]any{"url": "https://1.example/", "title": "eins", "folderId": a.ID, "tags": []string{"weg"}})
	e.bookmark(e.anna, map[string]any{"url": "https://2.example/", "title": "zwei", "folderId": b.ID, "tags": []string{"weg", "auch"}})
	e.bookmark(e.anna, map[string]any{"url": "https://3.example/", "title": "drei", "folderId": keep.ID, "tags": []string{"auch"}})

	var res struct {
		OK      bool  `json:"ok"`
		Deleted int64 `json:"deleted"`
	}
	e.must(e.anna, "DELETE", fmt.Sprintf("/folders/%d", a.ID), nil, 200).decode(t, &res)
	if !res.OK || res.Deleted != 2 {
		t.Fatalf("delete: %+v", res)
	}
	items, _ := e.list(e.anna, "")
	if titles(items) != "drei" {
		t.Fatalf("left: %s", titles(items))
	}
	if n := e.count("bookmark_folders"); n != 1 {
		t.Fatalf("folders left: %d", n)
	}
	// Suchindex und Schlagworte räumen mit auf.
	if n := e.count("bookmarks_fts"); n != 1 {
		t.Fatalf("fts rows: %d", n)
	}
	var tags []Tag
	e.must(e.anna, "GET", "/tags", nil, 200).decode(t, &tags)
	if len(tags) != 1 || tags[0].Name != "auch" || tags[0].Count != 1 {
		t.Fatalf("tags: %+v", tags)
	}
}

func TestTagsCleanupAndMerge(t *testing.T) {
	e := newEnv(t)
	b1 := e.bookmark(e.anna, map[string]any{"url": "https://1.example/", "title": "eins", "tags": []string{"Go", "go", " Rust ", "a,b"}})
	if strings.Join(b1.Tags, "|") != "a b|Go|Rust" {
		t.Fatalf("tags cleaned: %q", b1.Tags)
	}
	b2 := e.bookmark(e.anna, map[string]any{"url": "https://2.example/", "title": "zwei", "tags": []string{"GO", "Lang"}})
	if strings.Join(b2.Tags, "|") != "Go|Lang" {
		t.Fatalf("existing tag reused with its name: %q", b2.Tags)
	}
	tagID := func(name string) int64 {
		var tags []Tag
		e.must(e.anna, "GET", "/tags", nil, 200).decode(t, &tags)
		for _, tg := range tags {
			if tg.Name == name {
				return tg.ID
			}
		}
		t.Fatalf("tag %s missing in %+v", name, tags)
		return 0
	}
	// Rust umbenennen in "lang": wird mit Lang zusammengeführt.
	var merged Tag
	e.must(e.anna, "PUT", fmt.Sprintf("/tags/%d", tagID("Rust")), map[string]any{"name": "lang"}, 200).decode(t, &merged)
	if merged.Name != "lang" || merged.Count != 2 {
		t.Fatalf("merged: %+v", merged)
	}
	items, _ := e.list(e.anna, "tag=LANG")
	if len(items) != 2 {
		t.Fatalf("after merge: %s", titles(items))
	}
	// Suche findet den neuen Namen (Trigger beim Umbenennen).
	if items, _ := e.list(e.anna, "q=lang"); len(items) != 2 {
		t.Fatalf("fts after rename: %s", titles(items))
	}
	// Schlagworte eines Lesezeichens ersetzen räumt verwaiste auf.
	e.must(e.anna, "PUT", fmt.Sprintf("/bookmarks/%d", b1.ID), map[string]any{"tags": []string{}}, 200)
	var tags []Tag
	e.must(e.anna, "GET", "/tags", nil, 200).decode(t, &tags)
	var names []string
	for _, tg := range tags {
		names = append(names, fmt.Sprintf("%s:%d", tg.Name, tg.Count))
	}
	if strings.Join(names, ",") != "Go:1,lang:1" {
		t.Fatalf("after replace: %v", names)
	}
	// Schlagwort löschen nimmt es nur von den Lesezeichen.
	e.must(e.anna, "DELETE", fmt.Sprintf("/tags/%d", tagID("Go")), nil, 200)
	items, _ = e.list(e.anna, "")
	if len(items) != 2 {
		t.Fatal("bookmarks deleted with tag")
	}
	if items, _ := e.list(e.anna, "q=go"); len(items) != 0 {
		t.Fatalf("fts keeps deleted tag: %s", titles(items))
	}
	if r := e.do(e.anna, "PUT", fmt.Sprintf("/tags/%d", tagID("lang")), map[string]any{"name": " , "}); r.code != 400 {
		t.Fatalf("empty tag name: %d", r.code)
	}
}

func TestSearchFiltersSort(t *testing.T) {
	e := newEnv(t)
	f := e.folder(e.anna, "Arbeit", 0)
	clock := int64(1000)
	e.m.now = func() time.Time { clock += 10; return time.Unix(clock, 0) }
	e.bookmark(e.anna, map[string]any{"url": "https://go.dev/", "title": "Golang Seite", "tags": []string{"go", "doku"}, "folderId": f.ID})
	e.bookmark(e.anna, map[string]any{"url": "https://www.rust-lang.org/", "title": "rust", "note": "Über Speicher ohne Bereiniger", "tags": []string{"doku"}})
	e.bookmark(e.anna, map[string]any{"url": "https://zig.example/", "title": "Anderes", "description": "kleine Sprache", "folderId": f.ID})

	checks := []struct{ query, want string }{
		{"q=gol", "Golang Seite"},                  // Präfix
		{"q=uber", "rust"},                         // Notiz, ohne Umlaut
		{"q=SPEICHER%20bereini", "rust"},           // mehrere Wörter
		{"q=sprache", "Anderes"},                   // Beschreibung
		{"q=rust-lang", "rust"},                    // Adresse
		{"q=doku&sort=title", "Golang Seite,rust"}, // Schlagwort im Index
		{`q=%22`, ""},                              // Syntax wird nicht ausgewertet
		{"tag=doku&sort=title&order=desc", "rust,Golang Seite"},
		{"tag=doku&tag=go", "Golang Seite"},
		{"tag=fehlt", ""},
		{"folder=0", "rust"},
		{fmt.Sprintf("folder=%d&sort=title", f.ID), "Anderes,Golang Seite"},
		{"", "Anderes,rust,Golang Seite"}, // neueste zuerst
		{"sort=created&order=asc", "Golang Seite,rust,Anderes"},
		{"sort=url", "Golang Seite,rust,Anderes"},
		{"sort=title&limit=1&offset=1", "Golang Seite"},
	}
	for _, c := range checks {
		items, _ := e.list(e.anna, c.query)
		if got := titles(items); got != c.want {
			t.Errorf("%s: %q, want %q", c.query, got, c.want)
		}
	}
	if _, total := e.list(e.anna, "sort=title&limit=1"); total != 3 {
		t.Fatalf("total %d", total)
	}
	for _, bad := range []string{"sort=x", "order=up", "folder=-1", "folder=x", "limit=0", "offset=-3"} {
		if r := e.do(e.anna, "GET", "/bookmarks?"+bad, nil); r.code != 400 {
			t.Errorf("%s: %d", bad, r.code)
		}
	}
}

func TestBatch(t *testing.T) {
	e := newEnv(t)
	f := e.folder(e.anna, "Ziel", 0)
	b1 := e.bookmark(e.anna, map[string]any{"url": "https://1.example/", "title": "eins"})
	b2 := e.bookmark(e.anna, map[string]any{"url": "https://2.example/", "title": "zwei", "tags": []string{"alt"}})
	b3 := e.bookmark(e.anna, map[string]any{"url": "https://3.example/", "title": "drei"})
	ids := []int64{b1.ID, b2.ID}
	var res struct {
		Count int64 `json:"count"`
	}
	e.must(e.anna, "POST", "/bookmarks/batch", map[string]any{"ids": ids, "action": "move", "folderId": f.ID}, 200).decode(t, &res)
	if res.Count != 2 {
		t.Fatalf("move count %d", res.Count)
	}
	if items, _ := e.list(e.anna, fmt.Sprintf("folder=%d&sort=title", f.ID)); titles(items) != "eins,zwei" {
		t.Fatalf("moved: %s", titles(items))
	}
	e.must(e.anna, "POST", "/bookmarks/batch", map[string]any{"ids": ids, "action": "addTags", "tags": []string{"neu", "Alt"}}, 200)
	if items, _ := e.list(e.anna, "tag=neu&tag=alt&sort=title"); titles(items) != "eins,zwei" {
		t.Fatalf("addTags: %s", titles(items))
	}
	e.must(e.anna, "POST", "/bookmarks/batch", map[string]any{"ids": ids, "action": "removeTags", "tags": []string{"alt"}}, 200)
	if items, _ := e.list(e.anna, "tag=alt"); len(items) != 0 {
		t.Fatalf("removeTags: %s", titles(items))
	}
	var tags []Tag
	e.must(e.anna, "GET", "/tags", nil, 200).decode(t, &tags)
	if len(tags) != 1 || tags[0].Name != "neu" {
		t.Fatalf("tags after remove: %+v", tags)
	}
	e.must(e.anna, "POST", "/bookmarks/batch", map[string]any{"ids": []int64{b3.ID}, "action": "move", "folderId": 0}, 200)
	e.must(e.anna, "POST", "/bookmarks/batch", map[string]any{"ids": ids, "action": "delete"}, 200).decode(t, &res)
	if items, _ := e.list(e.anna, ""); titles(items) != "drei" || res.Count != 2 {
		t.Fatalf("delete: %s", titles(items))
	}
	for _, body := range []map[string]any{
		{"ids": []int64{}, "action": "delete"},
		{"ids": []int64{b3.ID}, "action": "explode"},
		{"ids": []int64{b3.ID}, "action": "move"},
		{"ids": []int64{b3.ID}, "action": "addTags"},
	} {
		if r := e.do(e.anna, "POST", "/bookmarks/batch", body); r.code != 400 {
			t.Errorf("%v: %d %s", body, r.code, r.body)
		}
	}
}

func TestCreateUpdateValidation(t *testing.T) {
	e := newEnv(t)
	for _, u := range []string{"", "ftp://a.example/", "javascript:alert(1)", "https://user:pw@a.example/", "https://user@a.example/",
		"//a.example/", "https:///nohost", "https://a.example/" + strings.Repeat("x", 5000), "mailto:a@b.example"} {
		r := e.do(e.anna, "POST", "/bookmarks", map[string]any{"url": u, "fetch": false})
		if r.code != 400 || r.errCode() != "invalid_url" {
			t.Errorf("%q: %d %s", u, r.code, r.body)
		}
	}
	b := e.bookmark(e.anna, map[string]any{"url": "HTTPS://Example.COM/Pfad?A=1#", "note": "Zeile 1\r\nZeile 2\x07"})
	if b.URL != "https://example.com/Pfad?A=1" {
		t.Fatalf("normalized %q", b.URL)
	}
	if b.Title != "example.com" {
		t.Fatalf("fallback title %q", b.Title)
	}
	if b.Note != "Zeile 1\nZeile 2" {
		t.Fatalf("note %q", b.Note)
	}
	if b.DuplicateOf != 0 {
		t.Fatal("duplicate on first")
	}
	dup := e.bookmark(e.anna, map[string]any{"url": "https://example.com/Pfad?A=1", "title": "Zweimal"})
	if dup.DuplicateOf != b.ID {
		t.Fatalf("duplicateOf %d", dup.DuplicateOf)
	}
	var got Bookmark
	e.must(e.anna, "GET", fmt.Sprintf("/bookmarks/%d", dup.DuplicateOf), nil, 200).decode(t, &got)
	if got.ID != b.ID || got.Note != b.Note {
		t.Fatalf("get %+v", got)
	}
	// Eine andere Person mit derselben Adresse ist kein Doppel.
	if other := e.bookmark(e.ben, map[string]any{"url": "https://example.com/Pfad?A=1"}); other.DuplicateOf != 0 {
		t.Fatal("duplicate across accounts")
	}
	// PUT ändert nur übergebene Felder.
	var up Bookmark
	e.must(e.anna, "PUT", fmt.Sprintf("/bookmarks/%d", b.ID), map[string]any{"title": "Neu"}, 200).decode(t, &up)
	if up.Title != "Neu" || up.URL != b.URL || up.Note != b.Note {
		t.Fatalf("partial update %+v", up)
	}
	if r := e.do(e.anna, "PUT", fmt.Sprintf("/bookmarks/%d", b.ID), map[string]any{"url": "https://u:p@x.example/"}); r.code != 400 {
		t.Fatalf("update with credentials: %d", r.code)
	}
	if r := e.do(e.anna, "POST", "/bookmarks", map[string]any{"url": "https://x.example/", "tags": make([]string, 0), "folderId": 77, "fetch": false}); r.code != 404 {
		t.Fatalf("unknown folder: %d", r.code)
	}
	e.must(e.anna, "DELETE", fmt.Sprintf("/bookmarks/%d", b.ID), nil, 200)
	e.must(e.anna, "DELETE", fmt.Sprintf("/bookmarks/%d", b.ID), nil, 404)
}

func TestNormalizeURL(t *testing.T) {
	cases := []struct{ in, want string }{
		{"https://a.example", "https://a.example"},
		{" http://A.Example:8080/x ", "http://a.example:8080/x"},
		{"https://a.example/#", "https://a.example/"},
		{"https://a.example/#anker", "https://a.example/#anker"},
		{"https://a.example/ä?q=ü", "https://a.example/%C3%A4?q=ü"},
		{"https://[FE80::1]/", "https://[fe80::1]/"},
	}
	for _, c := range cases {
		got, err := normalizeURL(c.in)
		if err != nil || got != c.want {
			t.Errorf("%q: %q %v, want %q", c.in, got, err, c.want)
		}
	}
}

// Konto löschen nimmt alles mit, auch den Suchindex.
func TestAccountDeleteCascades(t *testing.T) {
	e := newEnv(t)
	f := e.folder(e.anna, "A", 0)
	e.bookmark(e.anna, map[string]any{"url": "https://1.example/", "folderId": f.ID, "tags": []string{"x"}})
	e.bookmark(e.anna, map[string]any{"url": "https://2.example/"})
	e.bookmark(e.ben, map[string]any{"url": "https://3.example/", "tags": []string{"y"}})
	if _, err := e.db.Exec("DELETE FROM users WHERE id = ?", e.anna.ID); err != nil {
		t.Fatal(err)
	}
	for table, want := range map[string]int{"bookmarks": 1, "bookmark_folders": 0, "bookmark_tags": 1, "bookmark_tag_links": 1, "bookmarks_fts": 1} {
		if n := e.count(table); n != want {
			t.Errorf("%s: %d, want %d", table, n, want)
		}
	}
}

// --- Import und Export ---

func (e *env) importFile(u auth.User, query, content string) (resp, importResult) {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "bookmarks.html")
	fw.Write([]byte(content))
	mw.Close()
	req := httptest.NewRequest("POST", "/import"+query, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	r := e.serve(u, req)
	var res importResult
	if r.code == 200 {
		r.decode(e.t, &res)
	}
	return r, res
}

func firefoxSample(icon string) string {
	return `<!DOCTYPE NETSCAPE-Bookmark-file-1>
<!-- This is an automatically generated file.
     It will be read and overwritten.
     DO NOT EDIT! -->
<META HTTP-EQUIV="Content-Type" CONTENT="text/html; charset=UTF-8">
<meta http-equiv="Content-Security-Policy"
      content="default-src 'self'; script-src 'none'; img-src data: *; object-src 'none'"></meta>
<TITLE>Bookmarks</TITLE>
<H1>Bookmarks Menu</H1>

<DL><p>
    <DT><H3 ADD_DATE="1700000000" LAST_MODIFIED="1700000001">Mozilla Firefox</H3>
    <DL><p>
        <DT><A HREF="https://support.mozilla.org/products/firefox" ADD_DATE="1700000000" LAST_MODIFIED="1700000000" ICON_URI="https://support.mozilla.org/favicon.ico" ICON="` + icon + `">Get Help</A>
    </DL><p>
    <DT><A HREF="place:sort=8&amp;maxResults=10" ADD_DATE="1700000000">Recent Tags</A>
    <DT><H3 ADD_DATE="1700000000" LAST_MODIFIED="1700000002" PERSONAL_TOOLBAR_FOLDER="true">Bookmarks Toolbar</H3>
    <DL><p>
        <DT><A HREF="https://golang.org/" ADD_DATE="1700000100" LAST_MODIFIED="1700000100" TAGS="go,lang">The Go &amp; Programming Language</A>
        <DD>Notiz mit &lt;Klammern&gt;
        <DT><H3 ADD_DATE="1700000000">Tief</H3>
        <DL><p>
            <DT><A HREF="https://example.org/a?x=1&amp;y=2" ADD_DATE="1700000200000">Beispiel</A>
        </DL><p>
    </DL><p>
</DL>
`
}

const chromeSample = `<!DOCTYPE NETSCAPE-Bookmark-file-1>
<!-- This is an automatically generated file.
     It will be read and overwritten.
     DO NOT EDIT! -->
<META HTTP-EQUIV="Content-Type" CONTENT="text/html; charset=UTF-8">
<TITLE>Bookmarks</TITLE>
<H1>Bookmarks</H1>
<DL><p>
    <DT><H3 ADD_DATE="1700000000" LAST_MODIFIED="0" PERSONAL_TOOLBAR_FOLDER="true">Lesezeichenleiste</H3>
    <DL><p>
        <DT><A HREF="https://www.heise.de/" ADD_DATE="1700000000" ICON="data:image/svg+xml;base64,PHN2Zz48L3N2Zz4=">heise online</A>
        <DT><H3 ADD_DATE="1700000000" LAST_MODIFIED="0">Werkzeuge</H3>
        <DL><p>
            <DT><A HREF="https://github.com/" ADD_DATE="1700000000">GitHub</A>
            <DT><A HREF="https://github.com/" ADD_DATE="1700000001">GitHub</A>
        </DL><p>
    </DL><p>
    <DT><A HREF="javascript:alert(1)" ADD_DATE="1700000000">Bookmarklet</A>
    <DT><A HREF="https://ohne-titel.example/" ADD_DATE="0"></A>
</DL><p>
`

// Kaputtes Markup: fehlende End-Tags, Klein geschrieben, Attribute ohne Anführungszeichen.
const brokenSample = `<dl><dt><h3>Kaputt
<dl><p><dt><a href=https://a.example/>Ohne Ende
<dt><a href='https://b.example/' tags=x>B</a>
<dd>Notiz B<br>zweite Zeile
</dl>
<dt><a href="https://c.example/">C
<dt><h3>Leer</h3>
<dl></dl>
<dt><a href="https://d.example/">D</a>
`

type folderPath map[int64]Folder

func (e *env) pathsOf(u auth.User) (map[string]string, folderPath) {
	e.t.Helper()
	var folders []Folder
	e.must(u, "GET", "/folders", nil, 200).decode(e.t, &folders)
	byID := folderPath{}
	for _, f := range folders {
		byID[f.ID] = f
	}
	path := func(id int64) string {
		var parts []string
		for id != 0 {
			f := byID[id]
			parts = append([]string{f.Name}, parts...)
			id = f.ParentID
		}
		return strings.Join(parts, "/")
	}
	items, _ := e.list(u, "limit=500&sort=url")
	out := map[string]string{}
	for _, b := range items {
		out[b.Title+"|"+b.URL] = path(b.FolderID)
	}
	return out, byID
}

func TestImportFirefox(t *testing.T) {
	e := newEnv(t)
	icon := "data:image/png;base64," + b64(tinyPNG(t))
	r, res := e.importFile(e.anna, "", firefoxSample(icon))
	if r.code != 200 {
		t.Fatalf("import: %d %s", r.code, r.body)
	}
	if res.Bookmarks != 3 || res.Skipped != 1 || res.Folders != 4 {
		t.Fatalf("result %+v", res)
	}
	got, _ := e.pathsOf(e.anna)
	want := map[string]string{
		"Get Help|https://support.mozilla.org/products/firefox": "Import 2026-11-29/Mozilla Firefox",
		"The Go & Programming Language|https://golang.org/":     "Import 2026-11-29/Bookmarks Toolbar",
		"Beispiel|https://example.org/a?x=1&y=2":                "Import 2026-11-29/Bookmarks Toolbar/Tief",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("paths\n got %v\nwant %v", got, want)
	}
	items, _ := e.list(e.anna, "q=golang")
	if len(items) != 1 {
		t.Fatal("go not found")
	}
	g := items[0]
	if strings.Join(g.Tags, ",") != "go,lang" || g.Note != "Notiz mit <Klammern>" || g.CreatedAt != 1700000100 {
		t.Fatalf("go bookmark %+v", g)
	}
	items, _ = e.list(e.anna, "q=beispiel")
	if items[0].CreatedAt != 1700000200 {
		t.Fatalf("milliseconds not converted: %d", items[0].CreatedAt)
	}
	items, _ = e.list(e.anna, "q=help")
	if !items[0].HasIcon {
		t.Fatal("icon not imported")
	}
	ic := e.must(e.anna, "GET", fmt.Sprintf("/bookmarks/%d/icon", items[0].ID), nil, 200)
	if ic.header.Get("Content-Type") != "image/png" || !strings.Contains(ic.header.Get("Content-Security-Policy"), "sandbox") ||
		ic.header.Get("Cache-Control") != "private, max-age=86400" {
		t.Fatalf("icon headers %v", ic.header)
	}
	// Ein zweiter Import am selben Tag bekommt einen eigenen Ordner.
	e.importFile(e.anna, "", firefoxSample(icon))
	var folders []Folder
	e.must(e.anna, "GET", "/folders", nil, 200).decode(t, &folders)
	found := false
	for _, f := range folders {
		found = found || f.Name == "Import 2026-11-29 (2)"
	}
	if !found {
		t.Fatalf("second import folder missing: %+v", folders)
	}
}

func TestImportChromeAndBroken(t *testing.T) {
	e := newEnv(t)
	target := e.folder(e.anna, "Hier", 0)
	r, res := e.importFile(e.anna, fmt.Sprintf("?folder=%d", target.ID), chromeSample)
	if r.code != 200 {
		t.Fatalf("import: %d %s", r.code, r.body)
	}
	if res.Bookmarks != 4 || res.Skipped != 1 || res.Folders != 2 {
		t.Fatalf("result %+v", res)
	}
	got, _ := e.pathsOf(e.anna)
	if got["heise online|https://www.heise.de/"] != "Hier/Lesezeichenleiste" ||
		got["GitHub|https://github.com/"] != "Hier/Lesezeichenleiste/Werkzeuge" ||
		got["ohne-titel.example|https://ohne-titel.example/"] != "Hier" {
		t.Fatalf("paths %v", got)
	}
	items, _ := e.list(e.anna, "q=heise")
	if items[0].HasIcon {
		t.Fatal("SVG icon imported")
	}

	r, res = e.importFile(e.ben, "", brokenSample)
	if r.code != 200 {
		t.Fatalf("broken: %d %s", r.code, r.body)
	}
	got, _ = e.pathsOf(e.ben)
	want := map[string]string{
		"Ohne Ende|https://a.example/": "Import 2026-11-29/Kaputt",
		"B|https://b.example/":         "Import 2026-11-29/Kaputt",
		"C|https://c.example/":         "Import 2026-11-29",
		"D|https://d.example/":         "Import 2026-11-29",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("broken paths\n got %v\nwant %v", got, want)
	}
	items, _ = e.list(e.ben, "q=notiz")
	if len(items) != 1 || items[0].Note != "Notiz B\nzweite Zeile" || strings.Join(items[0].Tags, ",") != "x" {
		t.Fatalf("broken note/tags %+v", items)
	}

	// Fremder Zielordner, fehlende Datei.
	if r, _ := e.importFile(e.ben, fmt.Sprintf("?folder=%d", target.ID), chromeSample); r.code != 404 {
		t.Fatalf("foreign target: %d", r.code)
	}
	req := httptest.NewRequest("POST", "/import", strings.NewReader("x"))
	req.Header.Set("Content-Type", "text/plain")
	if r := e.serve(e.anna, req); r.code != 400 {
		t.Fatalf("no file: %d", r.code)
	}
}

func TestImportTooLarge(t *testing.T) {
	e := newEnv(t)
	big := strings.Repeat("x", maxImportBytes+10)
	if r, _ := e.importFile(e.anna, "", big); r.code != 413 {
		t.Fatalf("too large: %d %s", r.code, r.body)
	}
}

func TestExportRoundTrip(t *testing.T) {
	e := newEnv(t)
	a := e.folder(e.anna, `Ordner "mit" <Zeichen> & mehr`, 0)
	sub := e.folder(e.anna, "Unter", a.ID)
	b := e.bookmark(e.anna, map[string]any{"url": "https://a.example/?x=1&y=<2>", "title": `Titel <b>fett</b> & "zitiert"`,
		"note": "Erste Zeile\nZweite <i>Zeile</i>", "tags": []string{"eins", "zwei"}, "folderId": sub.ID})
	e.db.Exec("UPDATE bookmarks SET icon = ?, icon_type = 'image/png' WHERE id = ?", tinyPNG(t), b.ID)
	e.bookmark(e.anna, map[string]any{"url": "https://oben.example/", "title": "Oben"})

	exp := e.must(e.anna, "GET", "/export", nil, 200)
	if !strings.HasPrefix(exp.header.Get("Content-Disposition"), `attachment; filename="ferrumcloud-lesezeichen-20261129.html"`) {
		t.Fatalf("disposition %q", exp.header.Get("Content-Disposition"))
	}
	body := string(exp.body)
	if strings.Contains(body, "<b>fett") || strings.Contains(body, "<i>Zeile") || strings.Contains(body, `"mit"`) {
		t.Fatalf("not escaped:\n%s", body)
	}
	if !strings.HasPrefix(body, "<!DOCTYPE NETSCAPE-Bookmark-file-1>") || !strings.Contains(body, `TAGS="eins,zwei"`) ||
		!strings.Contains(body, `ICON="data:image/png;base64,`) {
		t.Fatalf("format:\n%s", body)
	}

	// Wieder einlesen bei ben: gleicher Inhalt.
	if r, _ := e.importFile(e.ben, "", body); r.code != 200 {
		t.Fatalf("reimport: %d %s", r.code, r.body)
	}
	got, _ := e.pathsOf(e.ben)
	want := map[string]string{
		`Titel <b>fett</b> & "zitiert"|https://a.example/?x=1&y=<2>`: `Import 2026-11-29/Ordner "mit" <Zeichen> & mehr/Unter`,
		"Oben|https://oben.example/":                                 "Import 2026-11-29",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("roundtrip\n got %v\nwant %v", got, want)
	}
	items, _ := e.list(e.ben, "tag=zwei")
	if len(items) != 1 || items[0].Note != "Erste Zeile\nZweite <i>Zeile</i>" || !items[0].HasIcon ||
		strings.Join(items[0].Tags, ",") != "eins,zwei" {
		t.Fatalf("roundtrip item %+v", items)
	}
}

func TestBookmarkFTSConsistency(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	b := e.bookmark(e.anna, map[string]any{"url": "https://1.example/", "title": "Alpha", "tags": []string{"beta"}})
	e.must(e.anna, "PUT", fmt.Sprintf("/bookmarks/%d", b.ID), map[string]any{"title": "Gamma"}, 200)
	var tags string
	if err := e.db.QueryRowContext(ctx, "SELECT tags FROM bookmarks_fts WHERE rowid = ?", b.ID).Scan(&tags); err != nil || tags != "beta" {
		t.Fatalf("fts tags after title change: %q %v", tags, err)
	}
	if items, _ := e.list(e.anna, "q=alpha"); len(items) != 0 {
		t.Fatal("old title still found")
	}
	if items, _ := e.list(e.anna, "q=gamma%20beta"); len(items) != 1 {
		t.Fatal("new title with tag not found")
	}
}
