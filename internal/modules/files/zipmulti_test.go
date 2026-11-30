package files

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func zipMultiURL(area int64, dir string, items ...string) string {
	q := url.Values{"area": {fmt.Sprint(area)}, "path": {dir}}
	for _, it := range items {
		q.Add("item", it)
	}
	return "/zipmulti?" + q.Encode()
}

// zipEntries liest die Namen und Inhalte eines Archivs.
func zipEntries(t *testing.T, body []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("not a zip: %v", err)
	}
	out := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(rc)
		rc.Close()
		out[f.Name] = string(data)
	}
	return out
}

func keys(m map[string]string) string {
	var k []string
	for name := range m {
		k = append(k, name)
	}
	sort.Strings(k)
	return strings.Join(k, ",")
}

func TestZipMultiPacksSelection(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Urlaub", "a.txt", "A")
	e.upload(e.anna, a.ID, "Urlaub", "b.txt", "B")
	e.upload(e.anna, a.ID, "Urlaub/Tag 1", "c.txt", "C")
	e.upload(e.anna, a.ID, "Urlaub", "nicht.txt", "N")

	r := e.do(e.anna, "GET", zipMultiURL(a.ID, "Urlaub", "a.txt", "Tag 1", "a.txt"), nil)
	if r.code != 200 || r.header.Get("Content-Type") != "application/zip" {
		t.Fatalf("zipmulti: %d %s", r.code, r.body)
	}
	if !strings.Contains(r.header.Get("Content-Disposition"), "Urlaub.zip") {
		t.Fatalf("file name: %s", r.header.Get("Content-Disposition"))
	}
	got := zipEntries(t, r.body)
	if keys(got) != "Tag 1/,Tag 1/c.txt,a.txt" {
		t.Fatalf("entries: %s", keys(got))
	}
	if got["a.txt"] != "A" || got["Tag 1/c.txt"] != "C" {
		t.Fatalf("contents: %v", got)
	}

	// In der Wurzel heißt das Archiv wie der Bereich.
	e.upload(e.anna, a.ID, "", "wurzel.txt", "W")
	r = e.do(e.anna, "GET", zipMultiURL(a.ID, "", "wurzel.txt"), nil)
	if r.code != 200 || !strings.Contains(r.header.Get("Content-Disposition"), a.Name+".zip") {
		t.Fatalf("root zip: %d %v", r.code, r.header)
	}
}

func TestZipMultiRejectsBadInput(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "a.txt", "A")

	if r := e.do(e.anna, "GET", zipMultiURL(a.ID, ""), nil); r.code != 400 {
		t.Fatalf("no items: %d", r.code)
	}
	if r := e.do(e.anna, "GET", zipMultiURL(a.ID, "", "../a.txt"), nil); r.code != 400 {
		t.Fatalf("path in item: %d", r.code)
	}
	if r := e.do(e.anna, "GET", zipMultiURL(a.ID, "", ".ferrumnix"), nil); r.code != 400 {
		t.Fatalf("internal folder: %d", r.code)
	}
	r := e.do(e.anna, "GET", zipMultiURL(a.ID, "", "a.txt", "fehlt.txt"), nil)
	if r.code != 404 || bytes.HasPrefix(r.body, []byte("PK")) {
		t.Fatalf("missing item: %d", r.code)
	}
	many := make([]string, maxZipItems+1)
	for i := range many {
		many[i] = fmt.Sprintf("f%d", i)
	}
	if r := e.do(e.anna, "GET", zipMultiURL(a.ID, "", many...), nil); r.code != 400 {
		t.Fatalf("too many items: %d", r.code)
	}
}

func TestZipMultiRights(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Familie", "rezept.txt", "R")
	e.upload(e.anna, a.ID, "", "privat.txt", "P")

	// Ben ohne Recht: nichts.
	if r := e.do(e.ben, "GET", zipMultiURL(a.ID, "Familie", "rezept.txt"), nil); r.code != 404 {
		t.Fatalf("ben without right: %d", r.code)
	}
	// Mit Leserecht auf Familie: ja, aber nicht für Einträge daneben.
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Familie", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	r := e.do(e.ben, "GET", zipMultiURL(a.ID, "Familie", "rezept.txt"), nil)
	if r.code != 200 || zipEntries(t, r.body)["rezept.txt"] != "R" {
		t.Fatalf("ben with right: %d", r.code)
	}
	if r := e.do(e.ben, "GET", zipMultiURL(a.ID, "", "privat.txt", "Familie"), nil); r.code != 404 {
		t.Fatalf("ben outside his right: %d", r.code)
	}
}

func TestZipMultiSkipsSymlinks(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Fotos", "bild.jpg", "J")
	e.upload(e.anna, a.ID, "Privat", "geheim.txt", "G")
	root := e.m.areas.AbsRoot(a)
	if err := os.Symlink("../Privat", filepath.Join(root, "Fotos", "hoch")); err != nil {
		t.Skip("symlinks not supported:", err)
	}

	// Der Symlink als Eintrag der Auswahl: abgelehnt.
	if r := e.do(e.anna, "GET", zipMultiURL(a.ID, "Fotos", "hoch"), nil); r.code != 404 {
		t.Fatalf("symlink item: %d", r.code)
	}
	// Der Ordner, der ihn enthält: ins Archiv, aber ohne dem Symlink zu folgen.
	r := e.do(e.anna, "GET", zipMultiURL(a.ID, "", "Fotos"), nil)
	got := zipEntries(t, r.body)
	if r.code != 200 || strings.Contains(keys(got), "geheim") || keys(got) != "Fotos/,Fotos/bild.jpg" {
		t.Fatalf("folder with symlink: %d %s", r.code, keys(got))
	}
}
