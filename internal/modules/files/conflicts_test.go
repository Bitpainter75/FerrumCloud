package files

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

type moveResult struct {
	Done    int         `json:"done"`
	Skipped int         `json:"skipped"`
	Errors  []itemError `json:"errors"`
}

func (e *env) readFile(a Area, p string) string {
	e.t.Helper()
	data, err := os.ReadFile(filepath.Join(e.m.areas.AbsRoot(a), filepath.FromSlash(p)))
	if err != nil {
		return "<" + err.Error() + ">"
	}
	return string(data)
}

func TestConflictList(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Quelle", "a.txt", "neu")
	e.upload(e.anna, a.ID, "Quelle", "frei.txt", "x")
	e.upload(e.anna, a.ID, "Ziel", "a.txt", "alt")
	e.upload(e.anna, a.ID, "Ziel", "a (2).txt", "auch alt")
	e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Path: "Ziel", Name: "Ordner"})
	e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Path: "Quelle", Name: "Ordner"})

	body := conflictReq{ToArea: a.ID, ToPath: "Ziel", Items: []conflictItem{
		{Area: a.ID, Path: "Quelle/a.txt"},
		{Area: a.ID, Path: "Quelle/frei.txt"},
		{Area: a.ID, Path: "Quelle/Ordner"},
		{Name: "a.txt", Size: 12, Modified: 1700000000},
		{Name: "neu.txt", Size: 1},
		{Name: "../boese.txt"},
	}}
	r := e.do(e.anna, "POST", "/conflicts", body)
	var res struct {
		Conflicts []conflict `json:"conflicts"`
	}
	r.json(t, &res)
	if r.code != 200 || len(res.Conflicts) != 3 {
		t.Fatalf("conflicts: %d %s", r.code, r.body)
	}
	c := res.Conflicts[0]
	if c.Key != "Quelle/a.txt" || c.Suggestion != "a (3).txt" || c.Existing.Size != 3 || c.Incoming.Path != "Quelle/a.txt" || c.Incoming.Size != 3 {
		t.Fatalf("first conflict: %+v", c)
	}
	if d := res.Conflicts[1]; !d.Existing.IsDir || !d.Incoming.IsDir || d.Suggestion != "Ordner (2)" {
		t.Fatalf("folder conflict: %+v", d)
	}
	if u := res.Conflicts[2]; u.Key != "a.txt" || u.Incoming.Size != 12 || u.Incoming.Modified != 1700000000 || u.Incoming.Kind != "document" {
		t.Fatalf("upload conflict: %+v", u)
	}

	// Ohne Schreibrecht im Ziel: not_found wie überall.
	if r := e.do(e.ben, "POST", "/conflicts", body); r.code != 404 {
		t.Fatalf("ben: %d", r.code)
	}
	// Fremde Quelle ohne Leserecht wird übergangen.
	b := e.personal(e.ben)
	e.upload(e.ben, b.ID, "", "a.txt", "bens")
	r = e.do(e.ben, "POST", "/conflicts", conflictReq{ToArea: b.ID, Items: []conflictItem{{Area: a.ID, Path: "Quelle/a.txt"}}})
	r.json(t, &res)
	if len(res.Conflicts) != 0 {
		t.Fatalf("foreign source leaked: %s", r.body)
	}
}

func TestMoveWithResolutions(t *testing.T) {
	for _, copy := range []bool{false, true} {
		t.Run(fmt.Sprint("copy=", copy), func(t *testing.T) {
			e := newEnv(t)
			a := e.personal(e.anna)
			for _, n := range []string{"skip.txt", "replace.txt", "rename.txt", "keep.txt", "taken.txt"} {
				e.upload(e.anna, a.ID, "Quelle", n, "neu "+n)
				e.upload(e.anna, a.ID, "Ziel", n, "alt "+n)
			}
			e.upload(e.anna, a.ID, "Ziel", "neuer Name.txt", "belegt")
			r := e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, ToArea: a.ID, ToPath: "Ziel", Copy: copy,
				Paths: []string{"Quelle/skip.txt", "Quelle/replace.txt", "Quelle/rename.txt", "Quelle/keep.txt", "Quelle/taken.txt"},
				Resolutions: map[string]resolution{
					"Quelle/skip.txt":    {Action: "skip"},
					"Quelle/replace.txt": {Action: "replace"},
					"Quelle/rename.txt":  {Action: "rename", Name: "umbenannt.txt"},
					"Quelle/taken.txt":   {Action: "rename", Name: "neuer Name.txt"},
				}})
			var res moveResult
			r.json(t, &res)
			if res.Done != 3 || res.Skipped != 1 || len(res.Errors) != 1 || res.Errors[0].Error != "exists" {
				t.Fatalf("move: %s", r.body)
			}
			checks := map[string]string{
				"Ziel/skip.txt":       "alt skip.txt",
				"Ziel/replace.txt":    "neu replace.txt",
				"Ziel/umbenannt.txt":  "neu rename.txt",
				"Ziel/rename.txt":     "alt rename.txt",
				"Ziel/keep.txt":       "alt keep.txt",
				"Ziel/keep (2).txt":   "neu keep.txt",
				"Ziel/neuer Name.txt": "belegt",
			}
			for p, want := range checks {
				if got := e.readFile(a, p); got != want {
					t.Errorf("%s: %q, want %q", p, got, want)
				}
			}
			// Die ersetzte Datei liegt im Papierkorb und lässt sich zurückholen.
			var items []trashItem
			e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", a.ID), nil).json(t, &items)
			if len(items) != 1 || items[0].OrigPath != "Ziel/replace.txt" {
				t.Fatalf("trash: %+v", items)
			}
			r = e.do(e.anna, "POST", fmt.Sprintf("/trash/%d/restore", items[0].ID), nil)
			var restored map[string]string
			r.json(t, &restored)
			if restored["path"] != "Ziel/replace (2).txt" || e.readFile(a, "Ziel/replace (2).txt") != "alt replace.txt" {
				t.Fatalf("restore: %s", r.body)
			}
		})
	}
}

func TestReplaceFolderAndSelf(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Quelle/Ordner", "neu.txt", "n")
	e.upload(e.anna, a.ID, "Ziel/Ordner", "alt.txt", "a")
	r := e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, ToArea: a.ID, ToPath: "Ziel", Paths: []string{"Quelle/Ordner"},
		Resolutions: map[string]resolution{"Quelle/Ordner": {Action: "replace"}}})
	var res moveResult
	r.json(t, &res)
	if res.Done != 1 {
		t.Fatalf("replace folder: %s", r.body)
	}
	// Kein Zusammenführen: der alte Inhalt ist weg (im Papierkorb), nur der neue bleibt.
	if _, entries := e.list(e.anna, a.ID, "Ziel/Ordner"); names(entries) != "neu.txt" {
		t.Fatalf("folder content: %s", names(entries))
	}
	// Einen Ordner durch etwas in ihm zu ersetzen ist verboten.
	e.upload(e.anna, a.ID, "x/x", "datei.txt", "d")
	r = e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, ToArea: a.ID, ToPath: "", Paths: []string{"x/x"},
		Resolutions: map[string]resolution{"x/x": {Action: "replace"}}})
	r.json(t, &res)
	if res.Done != 0 || len(res.Errors) != 1 || res.Errors[0].Error != "into_self" {
		t.Fatalf("replace ancestor: %s", r.body)
	}
	if e.readFile(a, "x/x/datei.txt") != "d" {
		t.Fatal("source damaged")
	}
	// Ohne Schreibrecht auf den Zieleintrag kein Ersetzen.
	shared, _ := e.m.areas.CreateShared(t.Context(), "Familie")
	e.upload(e.admin, shared.ID, "", "f.txt", "admin")
	e.do(e.admin, "POST", "/acl", aclReq{Area: shared.ID, PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Read})
	e.do(e.admin, "POST", "/mkdir", locReq{Area: shared.ID, Name: "Ablage"})
	e.do(e.admin, "POST", "/acl", aclReq{Area: shared.ID, Path: "Ablage", PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Write})
	e.upload(e.admin, shared.ID, "Ablage", "f.txt", "admin")
	e.upload(e.anna, a.ID, "", "f.txt", "anna")
	r = e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, ToArea: shared.ID, ToPath: "Ablage", Copy: true, Paths: []string{"f.txt"},
		Resolutions: map[string]resolution{"f.txt": {Action: "replace"}}})
	r.json(t, &res)
	if res.Done != 1 || e.readFile(shared, "Ablage/f.txt") != "anna" {
		t.Fatalf("replace with write right: %s", r.body)
	}
}

func TestUploadConflictModes(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "a.txt", "alt")
	up := func(mode, newName, content string) resp {
		q := url.Values{"area": {fmt.Sprint(a.ID)}, "path": {""}, "name": {"a.txt"}, "conflict": {mode}}
		if newName != "" {
			q.Set("newName", newName)
		}
		return e.do(e.anna, "PUT", "/upload?"+q.Encode(), []byte(content))
	}
	if r := up("skip", "", "s"); r.code != 200 || e.readFile(a, "a.txt") != "alt" {
		t.Fatalf("skip: %d %s", r.code, r.body)
	}
	if r := up("keep", "", "k"); r.code != 201 || e.readFile(a, "a (2).txt") != "k" {
		t.Fatalf("keep: %d %s", r.code, r.body)
	}
	if r := up("rename", "b.txt", "r"); r.code != 201 || e.readFile(a, "b.txt") != "r" {
		t.Fatalf("rename: %d %s", r.code, r.body)
	}
	if r := up("rename", "b.txt", "r2"); r.code != 409 {
		t.Fatalf("rename onto taken name: %d", r.code)
	}
	if r := up("replace", "", "neu"); r.code != 201 || e.readFile(a, "a.txt") != "neu" {
		t.Fatalf("replace: %d %s", r.code, r.body)
	}
	var items []trashItem
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", a.ID), nil).json(t, &items)
	if len(items) != 1 || items[0].OrigPath != "a.txt" {
		t.Fatalf("replaced upload not in trash: %+v", items)
	}
	if _, entries := e.list(e.anna, a.ID, ""); names(entries) != "a (2).txt,a.txt,b.txt" {
		t.Fatalf("entries: %s", names(entries))
	}
	if r := up("quatsch", "", "x"); r.code != 400 {
		t.Fatalf("unknown mode: %d", r.code)
	}
}
