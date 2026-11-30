package files

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// trashItemFor sucht den Papierkorbeintrag eines ursprünglichen Pfads.
func (e *env) trashEntry(t *testing.T, areaID int64, orig string) trashItem {
	t.Helper()
	var items []trashItem
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", areaID), nil).json(t, &items)
	for _, it := range items {
		if it.OrigPath == orig {
			return it
		}
	}
	t.Fatalf("no trash item for %s: %+v", orig, items)
	return trashItem{}
}

func (e *env) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestTrashKeepsRightsSharesAndSites(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)
	e.upload(e.anna, a.ID, "Doku/Kapitel/Tief", "x.txt", "tief")
	// Verschachtelte Rechte: Ben liest den Ordner, schreibt in einem Unterordner.
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Doku", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Doku/Kapitel", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Write})
	sh := e.createShare(t, shareCreateReq{Area: a.ID, Path: "Doku/Kapitel", ExpiresAt: time.Now().Add(48 * time.Hour).Unix(), Password: "geheim1", AllowDownload: true})
	e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "doku"})

	if r := e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"Doku"}}); r.code != 200 {
		t.Fatalf("delete: %d %s", r.code, r.body)
	}

	// Im Papierkorb wirkt nichts davon.
	if n := e.count(t, "SELECT COUNT(*) FROM acl WHERE area_id = ?", a.ID); n != 0 {
		t.Fatalf("%d acl rows active while in trash", n)
	}
	pub := &pubClient{e: e, ip: "1.2.3.4"}
	if r := pub.do("GET", "/s/"+sh.Token, nil); r.code != http.StatusNotFound {
		t.Fatalf("share works while in trash: %d", r.code)
	}
	site := &sitePub{e: e, ip: "1.2.3.4"}
	if r := site.do("GET", "/site/doku", nil); r.code != http.StatusNotFound {
		t.Fatalf("site works while in trash: %d", r.code)
	}
	if n := e.count(t, "SELECT COUNT(*) FROM trash_acl"); n != 2 {
		t.Fatalf("parked acl: %d", n)
	}

	// Ein neuer Ordner gleichen Namens erbt nichts.
	e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Name: "Doku"})
	if r, _ := e.list(e.ben, a.ID, "Doku"); r.code != http.StatusNotFound {
		t.Fatalf("ben reads new folder: %d", r.code)
	}

	// Wiederherstellen als "Doku (2)": Rechte, Freigabe und Seite wirken am neuen Pfad.
	it := e.trashEntry(t, a.ID, "Doku")
	r := e.do(e.anna, "POST", fmt.Sprintf("/trash/%d/restore", it.ID), nil)
	var res struct {
		Path         string   `json:"path"`
		SitesSkipped []string `json:"sitesSkipped"`
	}
	r.json(t, &res)
	if r.code != 200 || res.Path != "Doku (2)" || len(res.SitesSkipped) != 0 {
		t.Fatalf("restore: %d %s", r.code, r.body)
	}
	if r, _ := e.list(e.ben, a.ID, "Doku (2)"); r.code != http.StatusOK {
		t.Fatalf("ben cannot read restored folder: %d", r.code)
	}
	if r := e.upload(e.ben, a.ID, "Doku (2)/Kapitel", "neu.txt", "n"); r.code != http.StatusCreated {
		t.Fatalf("ben cannot write in restored subfolder: %d %s", r.code, r.body)
	}
	if r := e.upload(e.ben, a.ID, "Doku (2)", "neu.txt", "n"); r.code == http.StatusCreated {
		t.Fatal("ben writes where he only reads")
	}
	var path string
	var exp int64
	var pw string
	e.db.QueryRow("SELECT path, expires_at, password_hash FROM shares WHERE token = ?", sh.Token).Scan(&path, &exp, &pw)
	if path != "Doku (2)/Kapitel" || exp != sh.ExpiresAt || pw == "" {
		t.Fatalf("share after restore: %q %d %q", path, exp, pw)
	}
	// Der Link lebt wieder und verlangt weiter sein Kennwort.
	if r := pub.do("GET", "/s/"+sh.Token, nil); r.code != http.StatusUnauthorized || r.errCode() != "password_required" {
		t.Fatalf("share after restore: %d %s", r.code, r.body)
	}
	if r := pub.do("POST", "/s/"+sh.Token+"/unlock", map[string]string{"password": "geheim1"}); r.code != http.StatusOK {
		t.Fatalf("unlock after restore: %d %s", r.code, r.body)
	}
	if r := site.do("GET", "/site/doku", nil); r.code != http.StatusOK {
		t.Fatalf("site after restore: %d %s", r.code, r.body)
	}
	for _, table := range []string{"trash_acl", "trash_shares", "trash_sites"} {
		if n := e.count(t, "SELECT COUNT(*) FROM "+table); n != 0 {
			t.Fatalf("%s not emptied: %d", table, n)
		}
	}
}

func TestTrashRestoreSkipsTakenSiteAddress(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)
	e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "doku"})
	e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"Doku"}})
	// Die Adresse wird frei und inzwischen von einem anderen Ordner belegt.
	e.upload(e.anna, a.ID, "Andere", "index.md", "# Andere")
	e.createSite(t, siteReq{Area: a.ID, Path: "Andere", Slug: "doku"})

	it := e.trashEntry(t, a.ID, "Doku")
	r := e.do(e.anna, "POST", fmt.Sprintf("/trash/%d/restore", it.ID), nil)
	var res struct {
		Path         string   `json:"path"`
		SitesSkipped []string `json:"sitesSkipped"`
	}
	r.json(t, &res)
	if r.code != 200 || res.Path != "Doku" || len(res.SitesSkipped) != 1 || res.SitesSkipped[0] != "doku" {
		t.Fatalf("restore: %d %s", r.code, r.body)
	}
	var p string
	e.db.QueryRow("SELECT path FROM sites WHERE slug = 'doku'").Scan(&p)
	if p != "Andere" {
		t.Fatalf("taken address changed hands: %q", p)
	}
	if n := e.count(t, "SELECT COUNT(*) FROM sites"); n != 1 {
		t.Fatalf("sites: %d", n)
	}
}

func TestTrashPurgeRemovesParkedRecords(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Ordner", "a.txt", "a")
	e.upload(e.anna, a.ID, "Zweiter", "b.txt", "b")
	for _, p := range []string{"Ordner", "Zweiter"} {
		e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: p, PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
		e.createShare(t, shareCreateReq{Area: a.ID, Path: p, AllowDownload: true})
	}
	e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"Ordner", "Zweiter"}})
	if n := e.count(t, "SELECT COUNT(*) FROM trash_shares"); n != 2 {
		t.Fatalf("parked shares: %d", n)
	}

	// Endgültig löschen von Hand: nur die Zeilen dieses Eintrags gehen.
	it := e.trashEntry(t, a.ID, "Ordner")
	if r := e.do(e.anna, "DELETE", fmt.Sprintf("/trash/%d", it.ID), nil); r.code != 200 {
		t.Fatalf("delete forever: %d", r.code)
	}
	if n := e.count(t, "SELECT COUNT(*) FROM trash_shares"); n != 1 {
		t.Fatalf("parked shares after delete: %d", n)
	}
	if n := e.count(t, "SELECT COUNT(*) FROM trash_acl"); n != 1 {
		t.Fatalf("parked acl after delete: %d", n)
	}

	// Automatisch leeren räumt den Rest ab.
	if n, err := e.m.purgeTrash(context.Background(), time.Now().Add(time.Hour)); err != nil || n != 1 {
		t.Fatalf("purge: %d %v", n, err)
	}
	for _, table := range []string{"trash_acl", "trash_shares", "trash_sites"} {
		if n := e.count(t, "SELECT COUNT(*) FROM "+table); n != 0 {
			t.Fatalf("%s left: %d", table, n)
		}
	}
}

func TestTrashParkedRightsOfDeletedUserVanish(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Ordner", "a.txt", "a")
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Ordner", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"Ordner"}})
	if err := e.users.Delete(context.Background(), e.ben.ID); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, "SELECT COUNT(*) FROM trash_acl"); n != 0 {
		t.Fatalf("parked right of deleted user: %d", n)
	}
}
