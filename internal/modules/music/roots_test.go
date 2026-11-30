package music

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/modules/files"
)

// setRoots legt die Musikordner eines Kontos fest.
func (e *env) setRoots(u auth.User, area int64, paths ...string) {
	e.t.Helper()
	var roots []musicRoot
	for _, p := range paths {
		roots = append(roots, musicRoot{Area: area, Path: p})
	}
	raw, _ := json.Marshal(map[string]any{"roots": roots})
	if r := e.req(e.h, u, "PUT", "/roots", raw, nil); r.code != 200 {
		e.t.Fatalf("roots %d %s", r.code, r.body)
	}
}

func TestFilterRoots(t *testing.T) {
	list := []files.MediaFile{
		{AreaID: 1, Path: "Musik/a.mp3"}, {AreaID: 1, Path: "Musikalisch/b.mp3"}, {AreaID: 1, Path: "c.mp3"},
		{AreaID: 2, Path: "Musik/d.mp3"}, {AreaID: 3, Path: "x/y/e.mp3"},
	}
	cases := []struct {
		roots []musicRoot
		want  string
	}{
		{nil, "[]"},
		{[]musicRoot{{1, "Musik"}}, "[Musik/a.mp3]"},
		{[]musicRoot{{1, ""}}, "[Musik/a.mp3 Musikalisch/b.mp3 c.mp3]"},
		{[]musicRoot{{2, "Musik"}, {3, "x"}}, "[Musik/d.mp3 x/y/e.mp3]"},
	}
	for _, c := range cases {
		var got []string
		for _, f := range filterRoots(list, c.roots) {
			got = append(got, f.Path)
		}
		if s := fmt.Sprint(got); s != c.want && !(c.want == "[]" && got == nil) {
			t.Errorf("%v: %s, want %s", c.roots, s, c.want)
		}
	}
}

func TestRootsLibraryAndPlayback(t *testing.T) {
	e := newEnv(t)
	e.useFakeProbe()
	a := e.ownArea(e.anna)
	b := e.ownArea(e.ben)
	e.upload(e.anna, a, "Musik/Album", "01 eins.mp3", []byte("a1 audio"))
	e.upload(e.anna, a, "Hörbuch", "kapitel.mp3", []byte("a2 audio"))
	e.waitIndexed(e.anna, 2)

	var list struct {
		Items []albumOut `json:"items"`
		Total int        `json:"total"`
	}
	// Ohne Musikordner ist die Bibliothek leer.
	e.json(e.req(e.h, e.anna, "GET", "/albums", nil, nil), &list)
	if list.Total != 0 {
		t.Fatalf("empty library expected: %+v", list)
	}
	var roots struct {
		Roots []rootView `json:"roots"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/roots", nil, nil), &roots)
	if len(roots.Roots) != 0 {
		t.Fatalf("roots %+v", roots)
	}
	// Fremder Ordner ist nicht wählbar.
	raw, _ := json.Marshal(map[string]any{"roots": []musicRoot{{Area: b, Path: ""}}})
	if r := e.req(e.h, e.anna, "PUT", "/roots", raw, nil); r.code != 404 {
		t.Fatalf("foreign root %d", r.code)
	}
	e.setRoots(e.anna, a, "Musik")
	e.json(e.req(e.h, e.anna, "GET", "/albums", nil, nil), &list)
	if list.Total != 1 || list.Items[0].Dir != "Musik/Album" {
		t.Fatalf("library %+v", list)
	}
	var tracks struct {
		Total int `json:"total"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/tracks", nil, nil), &tracks)
	var search struct {
		Tracks []track `json:"tracks"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/search?q=kapitel", nil, nil), &search)
	if tracks.Total != 1 || len(search.Tracks) != 0 {
		t.Fatalf("outside visible: tracks %d search %+v", tracks.Total, search)
	}
	// Außerhalb: abspielbar, Angaben und Album-Reihenfolge da.
	q := url.Values{"area": {fmt.Sprint(a)}, "path": {"Hörbuch/kapitel.mp3"}}.Encode()
	if r := e.req(e.h, e.anna, "GET", "/stream?"+q, nil, nil); r.code != 200 || string(r.body) != "a2 audio" {
		t.Fatalf("stream outside %d", r.code)
	}
	if r := e.req(e.h, e.anna, "GET", "/track?"+q, nil, nil); r.code != 200 {
		t.Fatalf("track outside %d %s", r.code, r.body)
	}
	var at struct {
		Tracks []track `json:"tracks"`
	}
	r := e.req(e.h, e.anna, "GET", "/albums?"+url.Values{"area": {fmt.Sprint(a)}, "dir": {"Hörbuch"}}.Encode(), nil, nil)
	e.json(r, &at)
	if r.code != 200 || len(at.Tracks) != 1 {
		t.Fatalf("album at outside %d %s", r.code, r.body)
	}
	// Ben darf den Ordner von Anna auch über diesen Weg nicht sehen.
	if r := e.req(e.h, e.ben, "GET", "/albums?"+url.Values{"area": {fmt.Sprint(a)}, "dir": {"Hörbuch"}}.Encode(), nil, nil); r.code != 404 {
		t.Fatalf("ben album at %d", r.code)
	}
	// Verschwundener Ordner bleibt mit Hinweis in der Liste und zählt nicht.
	e.setRoots(e.anna, a, "Musik", "Hörbuch")
	rm, _ := json.Marshal(map[string]any{"area": a, "paths": []string{"Hörbuch"}})
	if r := e.req(e.fh, e.anna, "POST", "/delete", rm, nil); r.code >= 300 {
		t.Fatalf("delete %d %s", r.code, r.body)
	}
	e.json(e.req(e.h, e.anna, "GET", "/roots", nil, nil), &roots)
	if len(roots.Roots) != 2 || !roots.Roots[0].OK || roots.Roots[1].OK {
		t.Fatalf("roots after delete %+v", roots)
	}
	// Speichern mit dem verschwundenen Ordner geht weiter.
	e.setRoots(e.anna, a, "Musik", "Hörbuch")
	// Eine wiederverwendete Kontonummer erbt nichts: anderer Anlagezeitpunkt.
	other := e.anna
	other.CreatedAt = other.CreatedAt.Add(1e9 * 5)
	e.json(e.req(e.h, other, "GET", "/roots", nil, nil), &roots)
	if len(roots.Roots) != 0 {
		t.Fatalf("inherited roots %+v", roots)
	}
}

// TestAssignedRoots: zentral zugewiesene Musikordner (Verwaltung in der Ablage) zählen neben den
// eigenen, nur mit Leserecht und solange das Konto sie nicht ausblendet.
func TestAssignedRoots(t *testing.T) {
	e := newEnv(t)
	e.useFakeProbe()
	a := e.ownArea(e.anna)
	e.upload(e.anna, a, "Musik/Album", "01 eins.mp3", []byte("a1 audio"))
	e.waitIndexed(e.anna, 1)
	var list struct {
		Total int `json:"total"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/albums", nil, nil), &list)
	if list.Total != 0 {
		t.Fatalf("empty library expected: %+v", list)
	}
	res, err := e.m.db.Exec(`INSERT INTO library_roots(kind, area_id, path, all_users, created_at) VALUES('music', ?, 'Musik', 1, 0)`, a)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	e.m.LibraryRootsChanged()
	e.json(e.req(e.h, e.anna, "GET", "/albums", nil, nil), &list)
	if list.Total != 1 {
		t.Fatalf("assigned not counted: %+v", list)
	}
	roots, err := e.m.allRoots(context.Background())
	if err != nil || len(roots) != 1 || roots[0].Path != "Musik" {
		t.Fatalf("allRoots: %v %+v", err, roots)
	}
	// Ben bekommt die Zuweisung angezeigt, darf aber nicht lesen: zählt nicht.
	var view struct {
		Roots    []rootView               `json:"roots"`
		Assigned []files.AssignedRootView `json:"assigned"`
	}
	e.json(e.req(e.h, e.ben, "GET", "/roots", nil, nil), &view)
	if len(view.Assigned) != 1 || view.Assigned[0].OK || view.Assigned[0].ID != id {
		t.Fatalf("ben view: %+v", view)
	}
	e.json(e.req(e.h, e.ben, "GET", "/albums", nil, nil), &list)
	if list.Total != 0 {
		t.Fatalf("ben without right: %+v", list)
	}
	// Ausblenden je Konto; eigene Ordner bleiben dabei unberührt.
	raw, _ := json.Marshal(map[string]any{"roots": []musicRoot{}, "hidden": []int64{id}})
	if r := e.req(e.h, e.anna, "PUT", "/roots", raw, nil); r.code != 200 {
		t.Fatalf("hide %d %s", r.code, r.body)
	}
	e.json(e.req(e.h, e.anna, "GET", "/albums", nil, nil), &list)
	if list.Total != 0 {
		t.Fatalf("hidden still counted: %+v", list)
	}
	e.json(e.req(e.h, e.anna, "GET", "/roots", nil, nil), &view)
	if len(view.Assigned) != 1 || !view.Assigned[0].Hidden || !view.Assigned[0].OK {
		t.Fatalf("anna view: %+v", view)
	}
	// Ein eigener Ordner ändert die Ausblendung nicht (hidden fehlt).
	e.setRoots(e.anna, a, "Musik")
	e.json(e.req(e.h, e.anna, "GET", "/roots", nil, nil), &view)
	if !view.Assigned[0].Hidden || len(view.Roots) != 1 {
		t.Fatalf("hidden lost: %+v", view)
	}
}
