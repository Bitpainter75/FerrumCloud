package files

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Ziehen im Seitenbaum: Seiten und Kapitel innerhalb eines Ordners umsortieren und in andere
// Kapitel bzw. auf die oberste Ebene verschieben.
func TestWikiDragMove(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	root := e.m.areas.AbsRoot(a)
	write := func(rel, content string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o750)
		if err := os.WriteFile(p, []byte(content), 0o640); err != nil {
			t.Fatal(err)
		}
	}
	write("W/index.md", "# Start\n[a](kap1/a.md) ![b](assets/x.png)\n")
	write("W/seite.md", "---\nleafwiki_id: ID-S\n---\n# Seite\n[k](kap2/index.md)\n")
	write("W/kap1/index.md", "---\nleafwiki_id: ID-K1\n---\n# K1\n![b](../assets/x.png)\n")
	write("W/kap1/a.md", "# A\n[s](../seite.md)\n")
	write("W/kap1/.order.json", `{"ordered_ids":["ID-X"]}`)
	write("W/kap2/index.md", "# K2\n")
	write("W/kap2/b.md", "# B\n![i](assets/y.png)\n")
	write("W/kap2/assets/y.png", "y")
	write("W/assets/x.png", "x")
	write("W/.order.json", `{"ordered_ids":["ID-K1","ID-S"]}`)
	if _, err := e.m.index.Scan(t.Context(), a, ""); err != nil {
		t.Fatal(err)
	}
	var wk Wiki
	e.do(e.anna, "POST", "/wikis", wikiReq{Area: a.ID, Path: "W"}).json(t, &wk)
	id := fmt.Sprint(wk.ID)

	move := func(paths []string, to string) {
		t.Helper()
		r := e.do(e.anna, "POST", "/move", map[string]any{"area": a.ID, "paths": paths, "toArea": a.ID, "toPath": to, "resolutions": map[string]any{}})
		if r.code != 200 {
			t.Fatalf("move %v -> %s: %d %s", paths, to, r.code, r.body)
		}
		var res struct {
			Done   int         `json:"done"`
			Errors []itemError `json:"errors"`
		}
		r.json(t, &res)
		if len(res.Errors) > 0 {
			t.Fatalf("move %v -> %s: %+v", paths, to, res.Errors)
		}
	}
	order := func(dir string, names ...string) {
		t.Helper()
		r := e.do(e.anna, "PUT", "/wikis/"+id+"/order", wikiOrderReq{Dir: dir, Names: names})
		if r.code != 200 {
			t.Fatalf("order %s %v: %d %s", dir, names, r.code, r.body)
		}
	}
	tree := func() string {
		var tr treeResp
		r := e.do(e.anna, "GET", "/wikis/"+id+"/tree", nil)
		if r.code != 200 {
			t.Fatalf("tree %d %s", r.code, r.body)
		}
		r.json(t, &tr)
		return treeTitles(tr.Nodes)
	}

	order("W", "seite.md", "kap2", "kap1")
	order("W/kap1", "a.md")
	move([]string{"W/seite.md"}, "W/kap1")
	order("W/kap1", "seite.md", "a.md")
	move([]string{"W/kap2"}, "W/kap1")
	order("W/kap1", "kap2", "seite.md", "a.md")
	move([]string{"W/kap1/kap2"}, "W")
	order("W", "kap2", "kap1")
	move([]string{"W/kap1/seite.md"}, "W")
	order("W", "kap2", "seite.md", "kap1")
	if got := tree(); got != "K2(B),Seite,K1(A)" {
		t.Fatalf("tree %s", got)
	}
	// LeafWiki behält seine Kennungen, FerrumCloud schreibt zusätzlich die Namen.
	data, _ := os.ReadFile(filepath.Join(root, "W", ".order.json"))
	var of orderFile
	json.Unmarshal(data, &of)
	if strings.Join(of.Names, ",") != "kap2,seite.md,kap1" || strings.Join(of.OrderedIDs, ",") != "ID-S,ID-K1" {
		t.Fatalf("order file %s", data)
	}
	// Links ziehen mit: die Startseite zeigt weiter auf a.md, a.md weiter auf seite.md.
	if b, _ := os.ReadFile(filepath.Join(root, "W", "kap1", "a.md")); !strings.Contains(string(b), "](../seite.md)") {
		t.Fatalf("a.md %s", b)
	}

	// Fehler, die man selbst auslösen kann, haben eigene Codes.
	r := e.do(e.anna, "POST", "/move", map[string]any{"area": a.ID, "paths": []string{"W/kap1"}, "toArea": a.ID, "toPath": "W/kap1"})
	if !strings.Contains(string(r.body), "into_self") {
		t.Fatalf("into self %s", r.body)
	}

	// Darf FerrumCloud auf der Platte nicht schreiben (etwa ein Ordner, den ein anderes Programm
	// als root angelegt hat), heißt der Fehler fs_denied statt internal.
	if os.Geteuid() == 0 {
		t.Skip("root darf überall schreiben")
	}
	dir := filepath.Join(root, "W", "kap1")
	os.Chmod(dir, 0o555)
	defer os.Chmod(dir, 0o750)
	if r := e.do(e.anna, "PUT", "/wikis/"+id+"/order", wikiOrderReq{Dir: "W/kap1", Names: []string{"a.md"}}); r.code != 403 || !strings.Contains(string(r.body), "fs_denied") {
		t.Fatalf("order on read-only dir: %d %s", r.code, r.body)
	}
	r = e.do(e.anna, "POST", "/move", map[string]any{"area": a.ID, "paths": []string{"W/kap1/a.md"}, "toArea": a.ID, "toPath": "W"})
	if !strings.Contains(string(r.body), "fs_denied") {
		t.Fatalf("move out of read-only dir: %s", r.body)
	}
}
