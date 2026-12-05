package files

import (
	"context"
	"fmt"
	"net/url"
	"testing"
)

func (e *env) prefsOf(t *testing.T, area int64, who string) []viewPref {
	t.Helper()
	u := e.anna
	if who == "ben" {
		u = e.ben
	}
	var out []viewPref
	r := e.do(u, "GET", fmt.Sprintf("/viewprefs?area=%d", area), nil)
	if r.code != 200 {
		t.Fatalf("viewprefs: %d %s", r.code, r.body)
	}
	r.json(t, &out)
	return out
}

func TestViewPrefs(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Fotos/Urlaub", "a.jpg", "x")
	e.upload(e.anna, a.ID, "Fotos/Urlaub/Strand", "b.jpg", "x")

	// Speichern für einen Ordner und für eine Ansicht ohne Ordner.
	if r := e.do(e.anna, "PUT", "/viewpref", viewPref{Area: a.ID, Path: "Fotos", View: "grid", Sort: "mtime", Desc: true}); r.code != 200 {
		t.Fatalf("set: %d %s", r.code, r.body)
	}
	if r := e.do(e.anna, "PUT", "/viewpref", viewPref{Area: a.ID, Path: "Fotos/Urlaub/Strand", View: "list", Sort: "name"}); r.code != 200 {
		t.Fatalf("set sub: %d %s", r.code, r.body)
	}
	if r := e.do(e.anna, "PUT", "/viewpref", viewPref{Area: 0, Path: "kind:image", View: "grid", Sort: "mtime", Desc: true}); r.code != 200 {
		t.Fatalf("set special: %d %s", r.code, r.body)
	}
	// Überschreiben statt doppelt anlegen.
	e.do(e.anna, "PUT", "/viewpref", viewPref{Area: a.ID, Path: "Fotos", View: "list", Sort: "mtime", Desc: true})
	got := e.prefsOf(t, a.ID, "anna")
	if len(got) != 2 || got[0].Path != "Fotos" || got[0].View != "list" || !got[0].Desc {
		t.Fatalf("prefs: %+v", got)
	}

	// Ungültige Werte und Schlüssel.
	for _, bad := range []viewPref{
		{Area: a.ID, Path: "Fotos", View: "kacheln", Sort: "name"},
		{Area: a.ID, Path: "Fotos", View: "grid", Sort: "farbe"},
		{Area: 0, Path: "beliebig", View: "grid", Sort: "name"},
		{Area: a.ID, Path: "../x", View: "grid", Sort: "name"},
	} {
		if r := e.do(e.anna, "PUT", "/viewpref", bad); r.code < 400 {
			t.Errorf("%+v accepted: %d", bad, r.code)
		}
	}

	// Fremdes Konto: kein Recht auf Annas Ordner, und es sieht ihre Einträge nicht.
	if r := e.do(e.ben, "PUT", "/viewpref", viewPref{Area: a.ID, Path: "Fotos", View: "grid", Sort: "name"}); r.code != 404 {
		t.Errorf("ben set on anna's folder: %d", r.code)
	}
	if got := e.prefsOf(t, a.ID, "ben"); len(got) != 0 {
		t.Errorf("ben sees %+v", got)
	}

	// Verschieben zieht die Einträge mit.
	if r := e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"Fotos/Urlaub"}, ToArea: a.ID, ToPath: ""}); r.code != 200 {
		t.Fatalf("move: %d %s", r.code, r.body)
	}
	got = e.prefsOf(t, a.ID, "anna")
	paths := map[string]bool{}
	for _, p := range got {
		paths[p.Path] = true
	}
	if !paths["Urlaub/Strand"] || paths["Fotos/Urlaub/Strand"] {
		t.Fatalf("after move: %+v", got)
	}

	// "Für Unterordner übernehmen": below=1 lässt den Ordner selbst stehen.
	e.do(e.anna, "PUT", "/viewpref", viewPref{Area: a.ID, Path: "Urlaub", View: "grid", Sort: "size"})
	q := url.Values{"area": {fmt.Sprint(a.ID)}, "path": {"Urlaub"}, "below": {"1"}}
	if r := e.do(e.anna, "DELETE", "/viewpref?"+q.Encode(), nil); r.code != 200 {
		t.Fatalf("delete below: %d %s", r.code, r.body)
	}
	got = e.prefsOf(t, a.ID, "anna")
	paths = map[string]bool{}
	for _, p := range got {
		paths[p.Path] = true
	}
	if !paths["Urlaub"] || paths["Urlaub/Strand"] || !paths["Fotos"] {
		t.Fatalf("after below: %+v", got)
	}

	// Rekursiv zurücksetzen ab der Wurzel entfernt alles im Bereich.
	q = url.Values{"area": {fmt.Sprint(a.ID)}, "path": {""}, "recursive": {"1"}}
	if r := e.do(e.anna, "DELETE", "/viewpref?"+q.Encode(), nil); r.code != 200 {
		t.Fatalf("delete recursive: %d %s", r.code, r.body)
	}
	if got := e.prefsOf(t, a.ID, "anna"); len(got) != 0 {
		t.Fatalf("after recursive: %+v", got)
	}
	if got := e.prefsOf(t, 0, "anna"); len(got) != 1 || got[0].Path != "kind:image" {
		t.Fatalf("special kept: %+v", got)
	}
}

func TestViewPrefsDeleteAndLimit(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Alt", "a.txt", "x")
	e.do(e.anna, "PUT", "/viewpref", viewPref{Area: a.ID, Path: "Alt", View: "list", Sort: "name"})
	// Löschen in den Papierkorb nimmt den Eintrag weg; ein neuer Ordner gleichen Namens erbt ihn nicht.
	if r := e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"Alt"}}); r.code != 200 {
		t.Fatalf("delete: %d %s", r.code, r.body)
	}
	if got := e.prefsOf(t, a.ID, "anna"); len(got) != 0 {
		t.Fatalf("after delete: %+v", got)
	}

	// Höchstens maxViewPrefs je Konto: der älteste fällt weg.
	for i := 0; i < maxViewPrefs+3; i++ {
		if err := e.m.setViewPref(ctx, e.anna.ID, 0, fmt.Sprintf("kind:k%d", i%5), "grid", "name", false); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < maxViewPrefs+3; i++ {
		if err := e.m.setViewPref(ctx, e.anna.ID, a.ID, fmt.Sprintf("d%d", i), "grid", "name", false); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	e.db.QueryRow("SELECT COUNT(*) FROM folder_views WHERE user_id = ?", e.anna.ID).Scan(&n)
	if n != maxViewPrefs {
		t.Fatalf("count %d", n)
	}
	var oldest int
	e.db.QueryRow("SELECT COUNT(*) FROM folder_views WHERE user_id = ? AND path = 'd0'", e.anna.ID).Scan(&oldest)
	if oldest != 0 {
		t.Errorf("oldest entry kept")
	}
}

func TestViewPrefDocsInboxKey(t *testing.T) {
	e := newEnv(t)
	for _, k := range []string{"docs", "docs:inbox"} {
		if r := e.do(e.anna, "PUT", "/viewpref", viewPref{Area: 0, Path: k, View: "grid", Sort: "date", Desc: true}); r.code != 200 {
			t.Fatalf("%s: %d %s", k, r.code, r.body)
		}
	}
	if r := e.do(e.anna, "PUT", "/viewpref", viewPref{Area: 0, Path: "docs:other", View: "grid", Sort: "date"}); r.code == 200 {
		t.Fatal("unknown docs key accepted")
	}
	if got := e.prefsOf(t, 0, "anna"); len(got) != 2 || got[0].Sort != "date" || !got[0].Desc {
		t.Fatalf("prefs: %+v", got)
	}
}

// Die Bereiche außerhalb der Ablage merken sich Sortierung und Ansicht unter festen Schlüsseln
// mit eigenen Werten; fremde Werte und Schlüssel werden abgewiesen.
func TestViewPrefSectionKeys(t *testing.T) {
	e := newEnv(t)
	for key, spec := range sectionViewKeys {
		for _, sort := range spec.Sorts {
			if r := e.do(e.anna, "PUT", "/viewpref", viewPref{Area: 0, Path: key, View: spec.Views[0], Sort: sort, Desc: true}); r.code != 200 {
				t.Fatalf("%s %s: %d %s", key, sort, r.code, r.body)
			}
		}
		for _, view := range spec.Views {
			if r := e.do(e.anna, "PUT", "/viewpref", viewPref{Area: 0, Path: key, View: view, Sort: spec.Sorts[0]}); r.code != 200 {
				t.Fatalf("%s view %s: %d %s", key, view, r.code, r.body)
			}
		}
	}
	got := e.prefsOf(t, 0, "anna")
	if len(got) != len(sectionViewKeys) {
		t.Fatalf("prefs: %d, want %d", len(got), len(sectionViewKeys))
	}
	for _, bad := range []viewPref{
		{Area: 0, Path: "music:albums", View: "grid", Sort: "name"},
		{Area: 0, Path: "music:albums", View: "list", Sort: "added"},
		{Area: 0, Path: "watch", View: "list", Sort: "mtime"},
		{Area: 0, Path: "music:genres", View: "list", Sort: "name"},
		// Werte der Bereiche gelten nicht für Ordner der Ablage.
		{Area: 0, Path: "search", View: "grid", Sort: "added"},
	} {
		if r := e.do(e.anna, "PUT", "/viewpref", bad); r.code < 400 {
			t.Errorf("%+v accepted: %d", bad, r.code)
		}
	}
	// Ein anderes Konto sieht nichts davon.
	if got := e.prefsOf(t, 0, "ben"); len(got) != 0 {
		t.Fatalf("ben sees: %+v", got)
	}
	// Löschen über den Schlüssel geht ebenfalls.
	if r := e.do(e.anna, "DELETE", "/viewpref?area=0&path=watch", nil); r.code != 200 {
		t.Fatalf("delete: %d %s", r.code, r.body)
	}
	if got := e.prefsOf(t, 0, "anna"); len(got) != len(sectionViewKeys)-1 {
		t.Fatalf("after delete: %d", len(got))
	}
}
