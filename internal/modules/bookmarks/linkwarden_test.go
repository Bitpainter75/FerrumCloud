package bookmarks

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Die Tests spielen die Aufrufe des Linkwarden-Adapters von Floccus nach (Linkwarden.ts,
// Fassung 5.14.0, Commit a7fb4c2): Wege, Körper und die Felder, die Floccus aus den Antworten
// liest.

func (e *env) lw(u auth.User, method, target string, body any) resp {
	e.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, target, rd)
	req = req.WithContext(auth.WithUser(req.Context(), u))
	rec := httptest.NewRecorder()
	e.m.LinkwardenRoutes().ServeHTTP(rec, req)
	return resp{rec.Code, rec.Body.Bytes(), rec.Header()}
}

func (e *env) lwMust(u auth.User, method, target string, body any, want int) resp {
	e.t.Helper()
	r := e.lw(u, method, target, body)
	if r.code != want {
		e.t.Fatalf("%s %s: %d %s (want %d)", method, target, r.code, r.body, want)
	}
	return r
}

type lwCollResp struct {
	Response lwCollection `json:"response"`
}

type lwLinkResp struct {
	Response lwLink `json:"response"`
}

type lwSearchResp struct {
	Data struct {
		Links      []lwLink `json:"links"`
		NextCursor *int64   `json:"nextCursor"`
	} `json:"data"`
}

func (e *env) lwCreateCollection(u auth.User, name string, parent any) lwCollection {
	e.t.Helper()
	body := map[string]any{"name": name}
	if parent != nil {
		body["parentId"] = parent
	}
	var out lwCollResp
	e.lwMust(u, "POST", "/api/v1/collections", body, 200).decode(e.t, &out)
	return out.Response
}

func (e *env) lwCreateLink(u auth.User, url, name string, tags []string, collection any) lwLink {
	e.t.Helper()
	tl := []map[string]string{}
	for _, t := range tags {
		tl = append(tl, map[string]string{"name": t})
	}
	var out lwLinkResp
	e.lwMust(u, "POST", "/api/v1/links", map[string]any{"url": url, "name": name, "tags": tl, "collection": map[string]any{"id": collection}}, 200).decode(e.t, &out)
	return out.Response
}

// lwAllLinks liest alle Links wie getBookmarksTree: Seite für Seite mit cursor.
func (e *env) lwAllLinks(u auth.User) ([]lwLink, int) {
	e.t.Helper()
	var all []lwLink
	cursor := ""
	pages := 0
	for {
		target := "/api/v1/search?searchQueryString="
		if cursor != "" {
			target += "&cursor=" + cursor
		}
		var out lwSearchResp
		e.lwMust(u, "GET", target, nil, 200).decode(e.t, &out)
		pages++
		all = append(all, out.Data.Links...)
		if out.Data.NextCursor == nil {
			return all, pages
		}
		cursor = fmt.Sprint(*out.Data.NextCursor)
		if pages > 100 {
			e.t.Fatal("endless paging")
		}
	}
}

func TestLinkwardenConfigAndRoot(t *testing.T) {
	e := newEnv(t)
	var cfg struct {
		Response struct {
			Version string `json:"INSTANCE_VERSION"`
		} `json:"response"`
	}
	e.lwMust(e.anna, "GET", "/api/v1/config", nil, 200).decode(t, &cfg)
	if cfg.Response.Version != lwVersion {
		t.Fatalf("version %q", cfg.Response.Version)
	}

	// Leeres Konto: keine Links, kein nextCursor.
	var s lwSearchResp
	r := e.lwMust(e.anna, "GET", "/api/v1/search?searchQueryString=", nil, 200)
	r.decode(t, &s)
	if len(s.Data.Links) != 0 || s.Data.NextCursor != nil || !strings.Contains(string(r.body), `"nextCursor":null`) {
		t.Fatalf("search: %s", r.body)
	}
	if r.header.Get("Cache-Control") != "private, no-store" {
		t.Fatalf("cache-control %q", r.header.Get("Cache-Control"))
	}

	// Die Wurzel heißt "Floccus" und hat keine Eltern: Floccus findet sie mit der Vorgabe.
	var list struct {
		Response []map[string]any `json:"response"`
	}
	e.lwMust(e.anna, "GET", "/api/v1/collections", nil, 200).decode(t, &list)
	if len(list.Response) != 1 || list.Response[0]["name"] != "Floccus" || list.Response[0]["parentId"] != nil || list.Response[0]["id"].(float64) != 1 {
		t.Fatalf("collections: %v", list.Response)
	}

	// Ein anderer Name ("Ordner auf dem Server"): Floccus legt ihn ohne parentId an und
	// bekommt die Wurzel unter diesem Namen; es entsteht kein Ordner.
	root := e.lwCreateCollection(e.anna, "Lesezeichen", nil)
	if root.ID != lwRootID || root.Name != "Lesezeichen" || root.ParentID != nil {
		t.Fatalf("root: %+v", root)
	}
	if fs, _ := e.m.listFolders(t.Context(), e.anna.ID); len(fs) != 0 {
		t.Fatalf("folder created: %v", fs)
	}
	// Auch mit parentId null.
	if c := e.lwCreateCollection(e.anna, "X", nil); c.ID != lwRootID {
		t.Fatalf("null parent: %+v", c)
	}
	var one lwCollResp
	e.lwMust(e.anna, "GET", "/api/v1/collections/1", nil, 200).decode(t, &one)
	if one.Response.ID != 1 || one.Response.Name != "Floccus" {
		t.Fatalf("get root: %+v", one.Response)
	}
	// Die Wurzel lässt sich nicht löschen und beim Ändern bleibt sie, wie sie ist.
	e.lwMust(e.anna, "DELETE", "/api/v1/collections/1", nil, 400)
	e.lwMust(e.anna, "PUT", "/api/v1/collections/1", map[string]any{"name": "Neu", "parentId": nil}, 200)
}

func TestLinkwardenFloccusFlow(t *testing.T) {
	e := newEnv(t)
	// Ein vorhandener Ordner aus der Oberfläche erscheint als Collection unter der Wurzel.
	old := e.folder(e.anna, "Alt", 0)

	bar := e.lwCreateCollection(e.anna, "Leiste", 1)
	if bar.ParentID == nil || *bar.ParentID != 1 || bar.ID != collectionOfFolder(old.ID)+1 {
		t.Fatalf("bar: %+v", bar)
	}
	// Nummer als Zeichenkette, wie Floccus sie aus seinen Zuordnungen weiterreichen kann.
	sub := e.lwCreateCollection(e.anna, "Unter", fmt.Sprint(bar.ID))
	if *sub.ParentID != bar.ID {
		t.Fatalf("sub: %+v", sub)
	}
	// Gleicher Name unter demselben Elternordner: Linkwarden erlaubt das, FerrumCloud nicht.
	dup := e.lwCreateCollection(e.anna, "Leiste", 1)
	if dup.Name != "Leiste (2)" || dup.ID == bar.ID {
		t.Fatalf("dup: %+v", dup)
	}
	// Leerer Name.
	if c := e.lwCreateCollection(e.anna, "  ", 1); c.Name != "Folder" {
		t.Fatalf("empty: %+v", c)
	}
	// Unbekannter Elternordner.
	e.lwMust(e.anna, "POST", "/api/v1/collections", map[string]any{"name": "x", "parentId": 9999}, 404)

	var list struct {
		Response []lwCollection `json:"response"`
	}
	e.lwMust(e.anna, "GET", "/api/v1/collections", nil, 200).decode(t, &list)
	if len(list.Response) != 6 {
		t.Fatalf("collections: %+v", list.Response)
	}

	// Links anlegen: kein Abruf von Titel und Symbol, Schlagworte, Ordner.
	l := e.lwCreateLink(e.anna, "https://Example.org/a", "Beispiel", []string{"Arbeit", "go"}, sub.ID)
	if l.ID == 0 || l.CollectionID != sub.ID || l.Name != "Beispiel" || l.URL != "https://example.org/a" || len(l.Tags) != 2 {
		t.Fatalf("link: %+v", l)
	}
	b, err := getBookmark(t.Context(), e.db, e.anna.ID, l.ID)
	if err != nil {
		t.Fatal(err)
	}
	if b.FolderID != sub.ID-1 || b.FetchedAt != 0 || b.FetchError != "" {
		t.Fatalf("stored: %+v", b)
	}
	// Leerer Titel bleibt leer (Lesezeichen nur mit Symbol in der Leiste).
	empty := e.lwCreateLink(e.anna, "https://leer.example/", "", nil, "1")
	if empty.Name != "" || empty.CollectionID != 1 {
		t.Fatalf("empty title: %+v", empty)
	}
	// Doppelte Adresse im selben Ordner: ein neues Lesezeichen.
	l2 := e.lwCreateLink(e.anna, "https://example.org/a", "Nochmal", nil, sub.ID)
	if l2.ID == l.ID {
		t.Fatal("duplicate merged")
	}
	// Bookmarklets und ftp gleicht Floccus ebenfalls ab.
	js := e.lwCreateLink(e.anna, "JavaScript:alert(1)", "Bookmarklet", nil, bar.ID)
	if js.URL != "javascript:alert(1)" {
		t.Fatalf("js: %+v", js)
	}
	if f := e.lwCreateLink(e.anna, "ftp://Files.example/pub/", "FTP", nil, bar.ID); f.URL != "ftp://files.example/pub/" {
		t.Fatalf("ftp: %+v", f)
	}
	e.lwMust(e.anna, "POST", "/api/v1/links", map[string]any{"url": "place:sort=8", "name": "x", "collection": map[string]any{"id": 1}}, 400)
	e.lwMust(e.anna, "POST", "/api/v1/links", map[string]any{"url": "https://a.example/", "name": "x", "collection": map[string]any{"id": 9999}}, 404)
	// Die Oberfläche kann ein Bookmarklet bearbeiten, solange die Adresse bleibt, aber nicht abrufen.
	e.must(e.anna, "PUT", fmt.Sprintf("/bookmarks/%d", js.ID), map[string]any{"url": "javascript:alert(1)", "title": "", "note": "n"}, 200)
	var jb Bookmark
	e.must(e.anna, "GET", fmt.Sprintf("/bookmarks/%d", js.ID), nil, 200).decode(t, &jb)
	if jb.Title != "javascript" || jb.Note != "n" {
		t.Fatalf("ui edit: %+v", jb)
	}
	e.must(e.anna, "POST", fmt.Sprintf("/bookmarks/%d/refresh", js.ID), nil, 400)

	// Einzeln lesen (Floccus liest so die Schlagworte zurück).
	var got lwLinkResp
	e.lwMust(e.anna, "GET", fmt.Sprintf("/api/v1/links/%d", l.ID), nil, 200).decode(t, &got)
	if len(got.Response.Tags) != 2 || got.Response.Tags[0].Name != "Arbeit" {
		t.Fatalf("get link: %+v", got.Response)
	}

	// updateBookmark: erst GET der Ziel-Collection, dann PUT mit allem.
	var coll lwCollResp
	e.lwMust(e.anna, "GET", fmt.Sprintf("/api/v1/collections/%d", bar.ID), nil, 200).decode(t, &coll)
	e.lwMust(e.anna, "PUT", fmt.Sprintf("/api/v1/links/%d", l.ID), map[string]any{
		"id": l.ID, "url": "https://example.org/b", "name": "Umbenannt", "tags": []map[string]string{{"name": "go"}},
		"collection": map[string]any{"id": bar.ID, "name": coll.Response.Name, "ownerId": coll.Response.OwnerID},
	}, 200).decode(t, &got)
	if got.Response.CollectionID != bar.ID || got.Response.URL != "https://example.org/b" || got.Response.Name != "Umbenannt" || len(got.Response.Tags) != 1 {
		t.Fatalf("update: %+v", got.Response)
	}
	tags, _ := e.m.listTags(t.Context(), e.anna.ID)
	if len(tags) != 1 || tags[0].Name != "go" {
		t.Fatalf("tags not cleaned: %+v", tags)
	}
	// Beschreibung und Notiz aus der Oberfläche bleiben beim Ändern über Floccus.
	e.must(e.anna, "PUT", fmt.Sprintf("/bookmarks/%d", l.ID), map[string]any{"note": "Notiz", "description": "Text"}, 200)
	e.lwMust(e.anna, "PUT", fmt.Sprintf("/api/v1/links/%d", l.ID), map[string]any{
		"id": l.ID, "url": "https://example.org/b", "name": "Umbenannt", "tags": []map[string]string{},
		"collection": map[string]any{"id": 1},
	}, 200).decode(t, &got)
	b, _ = getBookmark(t.Context(), e.db, e.anna.ID, l.ID)
	if b.Note != "Notiz" || b.Description != "Text" || b.FolderID != 0 || len(b.Tags) != 0 {
		t.Fatalf("after update: %+v", b)
	}

	// updateFolder: GET der Collection, PUT mit allem plus name und parentId.
	var c lwCollResp
	e.lwMust(e.anna, "GET", fmt.Sprintf("/api/v1/collections/%d", sub.ID), nil, 200).decode(t, &c)
	raw := map[string]any{}
	e.lwMust(e.anna, "GET", fmt.Sprintf("/api/v1/collections/%d", sub.ID), nil, 200).decode(t, &struct {
		Response *map[string]any `json:"response"`
	}{&raw})
	raw["name"] = "Oben"
	raw["parentId"] = 1
	e.lwMust(e.anna, "PUT", fmt.Sprintf("/api/v1/collections/%d", sub.ID), raw, 200).decode(t, &c)
	if c.Response.Name != "Oben" || *c.Response.ParentID != 1 {
		t.Fatalf("move folder: %+v", c.Response)
	}
	// Auf einen belegten Namen umbenennen ergibt " (2)" bzw. den nächsten freien.
	e.lwMust(e.anna, "PUT", fmt.Sprintf("/api/v1/collections/%d", sub.ID), map[string]any{"name": "Leiste", "parentId": 1}, 200).decode(t, &c)
	if c.Response.Name != "Leiste (3)" {
		t.Fatalf("rename collision: %+v", c.Response)
	}
	// Kein Kreis: Leiste unter ihren eigenen Unterordner.
	child := e.lwCreateCollection(e.anna, "Kind", bar.ID)
	e.lwMust(e.anna, "PUT", fmt.Sprintf("/api/v1/collections/%d", bar.ID), map[string]any{"name": "Leiste", "parentId": child.ID}, 400)

	// Ordner löschen nimmt Unterordner und Lesezeichen mit; ein zweites Mal ergibt 401 wie
	// bei Linkwarden, was Floccus als "schon weg" wertet.
	inChild := e.lwCreateLink(e.anna, "https://kind.example/", "Kind", nil, child.ID)
	e.lwMust(e.anna, "DELETE", fmt.Sprintf("/api/v1/collections/%d", bar.ID), nil, 200)
	e.lwMust(e.anna, "DELETE", fmt.Sprintf("/api/v1/collections/%d", child.ID), nil, 401)
	e.lwMust(e.anna, "GET", fmt.Sprintf("/api/v1/links/%d", inChild.ID), nil, 404)
	e.lwMust(e.anna, "GET", fmt.Sprintf("/api/v1/links/%d", js.ID), nil, 404)

	// Link löschen; ein zweites Mal 404 (Floccus wertet 404 als "schon weg").
	e.lwMust(e.anna, "DELETE", fmt.Sprintf("/api/v1/links/%d", l2.ID), nil, 200)
	e.lwMust(e.anna, "DELETE", fmt.Sprintf("/api/v1/links/%d", l2.ID), nil, 404)
	e.lwMust(e.anna, "PUT", fmt.Sprintf("/api/v1/links/%d", l2.ID), map[string]any{"url": "https://x.example/"}, 404)

	links, _ := e.lwAllLinks(e.anna)
	if len(links) != 2 {
		t.Fatalf("remaining: %+v", links)
	}
	for _, l := range links {
		if l.CollectionID != 1 {
			t.Fatalf("collection of %+v", l)
		}
	}
}

func TestLinkwardenPaging(t *testing.T) {
	e := newEnv(t)
	tx, err := e.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2*lwPageSize+7; i++ {
		if _, err := tx.Exec(`INSERT INTO bookmarks(user_id, url, title, created_at, updated_at) VALUES (?, ?, ?, 0, 0)`,
			e.anna.ID, fmt.Sprintf("https://e.example/%d", i), fmt.Sprint(i)); err != nil {
			t.Fatal(err)
		}
	}
	// Ein Lesezeichen eines anderen Kontos taucht nie auf.
	if _, err := tx.Exec(`INSERT INTO bookmarks(user_id, url, title, created_at, updated_at) VALUES (?, 'https://ben.example/', 'ben', 0, 0)`, e.ben.ID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	links, pages := e.lwAllLinks(e.anna)
	if len(links) != 2*lwPageSize+7 || pages != 3 {
		t.Fatalf("links %d pages %d", len(links), pages)
	}
	seen := map[int64]bool{}
	for _, l := range links {
		if seen[l.ID] || l.URL == "https://ben.example/" {
			t.Fatalf("link %+v", l)
		}
		seen[l.ID] = true
	}
	e.lwMust(e.anna, "GET", "/api/v1/search?searchQueryString=&cursor=x", nil, 400)
}

func TestLinkwardenForeignAccount(t *testing.T) {
	e := newEnv(t)
	coll := e.lwCreateCollection(e.anna, "Privat", 1)
	l := e.lwCreateLink(e.anna, "https://anna.example/", "Anna", []string{"geheim"}, coll.ID)

	e.lwMust(e.ben, "GET", fmt.Sprintf("/api/v1/links/%d", l.ID), nil, 404)
	e.lwMust(e.ben, "PUT", fmt.Sprintf("/api/v1/links/%d", l.ID), map[string]any{"url": "https://x.example/", "name": "x"}, 404)
	e.lwMust(e.ben, "DELETE", fmt.Sprintf("/api/v1/links/%d", l.ID), nil, 404)
	e.lwMust(e.ben, "GET", fmt.Sprintf("/api/v1/collections/%d", coll.ID), nil, 404)
	e.lwMust(e.ben, "PUT", fmt.Sprintf("/api/v1/collections/%d", coll.ID), map[string]any{"name": "x"}, 404)
	e.lwMust(e.ben, "DELETE", fmt.Sprintf("/api/v1/collections/%d", coll.ID), nil, 401)
	e.lwMust(e.ben, "POST", "/api/v1/links", map[string]any{"url": "https://b.example/", "name": "b", "collection": map[string]any{"id": coll.ID}}, 404)
	e.lwMust(e.ben, "POST", "/api/v1/collections", map[string]any{"name": "b", "parentId": coll.ID}, 404)
	// Bens eigener Link darf nicht in Annas Ordner wandern.
	bl := e.lwCreateLink(e.ben, "https://b.example/", "b", nil, 1)
	e.lwMust(e.ben, "PUT", fmt.Sprintf("/api/v1/links/%d", bl.ID), map[string]any{"url": "https://b.example/", "name": "b", "collection": map[string]any{"id": coll.ID}}, 404)

	var list struct {
		Response []lwCollection `json:"response"`
	}
	e.lwMust(e.ben, "GET", "/api/v1/collections", nil, 200).decode(t, &list)
	if len(list.Response) != 1 {
		t.Fatalf("ben sees: %+v", list.Response)
	}
	links, _ := e.lwAllLinks(e.ben)
	if len(links) != 1 || links[0].ID != bl.ID {
		t.Fatalf("ben links: %+v", links)
	}
	// Annas Daten sind unverändert.
	if _, err := getBookmark(t.Context(), e.db, e.anna.ID, l.ID); err != nil {
		t.Fatal(err)
	}
	e.lwMust(e.anna, "GET", fmt.Sprintf("/api/v1/collections/%d", coll.ID), nil, 200)
	// Unbekannte Wege.
	e.lwMust(e.anna, "GET", "/api/v1/users/me", nil, 404)
}

func TestSyncURL(t *testing.T) {
	cases := map[string]string{
		"https://Example.org/x":      "https://example.org/x",
		"javascript:void(0)":         "javascript:void(0)",
		"JAVASCRIPT:alert('A')":      "javascript:alert('A')",
		"ftp://host.example/a":       "ftp://host.example/a",
		"ftp://user:pw@host.example": "",
		"place:folder=1":             "",
		"javascript:a\nb":            "",
		"data:text/html,x":           "",
		"":                           "",
	}
	for in, want := range cases {
		got, err := syncURL(in)
		if want == "" {
			if err == nil {
				t.Errorf("%q: want error, got %q", in, got)
			}
			continue
		}
		if err != nil || got != want {
			t.Errorf("%q: %q %v (want %q)", in, got, err, want)
		}
	}
}
