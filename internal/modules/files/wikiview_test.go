package files

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// treeTitles gibt den Baum als "Titel(Kinder)" zurück, zum Vergleichen in Tests.
func treeTitles(nodes []*WikiNode) string {
	var parts []string
	for _, n := range nodes {
		s := n.Title
		if len(n.Children) > 0 {
			s += "(" + treeTitles(n.Children) + ")"
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, ",")
}

type treeResp struct {
	Wiki  Wiki        `json:"wiki"`
	Home  string      `json:"home"`
	Nodes []*WikiNode `json:"nodes"`
}

func TestWikiMarkRightsAlias(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.do(e.anna, "POST", "/mkdir", map[string]any{"area": a.ID, "path": "", "name": "Doku"})

	// Ohne Recht "Rechte vergeben" kein Markieren; fremde sehen den Ordner gar nicht.
	if r := e.do(e.ben, "POST", "/wikis", wikiReq{Area: a.ID, Path: "Doku", Alias: "X"}); r.code != 404 {
		t.Fatalf("ben mark: %d", r.code)
	}
	r := e.do(e.anna, "POST", "/wikis", wikiReq{Area: a.ID, Path: "Doku"})
	if r.code != 201 {
		t.Fatalf("mark: %d %s", r.code, r.body)
	}
	var wk Wiki
	r.json(t, &wk)
	if wk.Alias != "Doku" || !wk.CanManage {
		t.Fatalf("wiki %+v", wk)
	}
	if r := e.do(e.anna, "POST", "/wikis", wikiReq{Area: a.ID, Path: "Doku"}); r.errCode() != "wiki_exists" {
		t.Fatalf("twice: %s", r.body)
	}
	if r := e.do(e.anna, "POST", "/wikis", wikiReq{Area: a.ID, Path: "fehlt"}); r.code != 404 {
		t.Fatalf("missing folder: %d", r.code)
	}

	// Ben sieht das Wiki nicht, bis er Leserecht bekommt; ändern darf er es dann nicht.
	var list []Wiki
	e.do(e.ben, "GET", "/wikis", nil).json(t, &list)
	if len(list) != 0 {
		t.Fatalf("ben sees %v", list)
	}
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Doku", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	e.do(e.ben, "GET", "/wikis", nil).json(t, &list)
	if len(list) != 1 || list[0].CanWrite {
		t.Fatalf("ben list %+v", list)
	}
	id := fmt.Sprint(wk.ID)
	if r := e.do(e.ben, "PUT", "/wikis/"+id, wikiReq{Alias: "Meins"}); r.code != 403 {
		t.Fatalf("ben alias: %d", r.code)
	}
	if r := e.do(e.anna, "PUT", "/wikis/"+id, wikiReq{Alias: "Familien-Wiki"}); r.code != 200 {
		t.Fatalf("alias: %d", r.code)
	}
	if r := e.do(e.anna, "PUT", "/wikis/"+id, wikiReq{Alias: " "}); r.errCode() != "invalid_name" {
		t.Fatalf("empty alias: %s", r.body)
	}
	var at struct {
		Wiki *Wiki `json:"wiki"`
	}
	e.do(e.anna, "GET", "/wikiat?"+url.Values{"area": {fmt.Sprint(a.ID)}, "path": {"Doku"}}.Encode(), nil).json(t, &at)
	if at.Wiki == nil || at.Wiki.Alias != "Familien-Wiki" {
		t.Fatalf("wikiat %+v", at.Wiki)
	}
	if r := e.do(e.ben, "DELETE", "/wikis/"+id, nil); r.code != 403 {
		t.Fatalf("ben delete: %d", r.code)
	}
	if r := e.do(e.anna, "DELETE", "/wikis/"+id, nil); r.code != 200 {
		t.Fatalf("delete: %d", r.code)
	}
	if r := e.do(e.anna, "GET", "/wikis/"+id, nil); r.code != 404 {
		t.Fatalf("after delete: %d", r.code)
	}
}

func TestWikiFollowsRenameMoveAndTrash(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.do(e.anna, "POST", "/mkdir", map[string]any{"area": a.ID, "path": "", "name": "Doku"})
	e.do(e.anna, "POST", "/mkdir", map[string]any{"area": a.ID, "path": "", "name": "Ablage"})
	var wk Wiki
	e.do(e.anna, "POST", "/wikis", wikiReq{Area: a.ID, Path: "Doku", Alias: "Wiki"}).json(t, &wk)
	id := fmt.Sprint(wk.ID)

	e.do(e.anna, "POST", "/rename", map[string]any{"area": a.ID, "path": "Doku", "name": "Handbuch"})
	e.do(e.anna, "GET", "/wikis/"+id, nil).json(t, &wk)
	if wk.Path != "Handbuch" {
		t.Fatalf("after rename %q", wk.Path)
	}
	e.do(e.anna, "POST", "/move", map[string]any{"area": a.ID, "paths": []string{"Handbuch"}, "toArea": a.ID, "toPath": "Ablage"})
	e.do(e.anna, "GET", "/wikis/"+id, nil).json(t, &wk)
	if wk.Path != "Ablage/Handbuch" {
		t.Fatalf("after move %q", wk.Path)
	}

	// Gelöscht: keine Markierung mehr, ein neuer Ordner gleichen Namens ist kein Wiki.
	e.do(e.anna, "POST", "/delete", map[string]any{"area": a.ID, "paths": []string{"Ablage/Handbuch"}})
	var list []Wiki
	e.do(e.anna, "GET", "/wikis", nil).json(t, &list)
	if len(list) != 0 {
		t.Fatalf("in trash still listed %v", list)
	}
	e.do(e.anna, "POST", "/mkdir", map[string]any{"area": a.ID, "path": "Ablage", "name": "Handbuch"})
	e.do(e.anna, "GET", "/wikis", nil).json(t, &list)
	if len(list) != 0 {
		t.Fatalf("new folder inherited wiki %v", list)
	}
	// Wiederherstellen bringt die Markierung an den tatsächlichen Pfad zurück ("Handbuch (2)").
	var items []trashItem
	e.do(e.anna, "GET", "/trash?area="+fmt.Sprint(a.ID), nil).json(t, &items)
	if len(items) != 1 {
		t.Fatalf("trash %v", items)
	}
	if r := e.do(e.anna, "POST", fmt.Sprintf("/trash/%d/restore", items[0].ID), nil); r.code != 200 {
		t.Fatalf("restore %d %s", r.code, r.body)
	}
	e.do(e.anna, "GET", "/wikis", nil).json(t, &list)
	if len(list) != 1 || list[0].Path != "Ablage/Handbuch (2)" || list[0].Alias != "Wiki" {
		t.Fatalf("restored %+v", list)
	}
}

func TestWikiTreeOrder(t *testing.T) {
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
	write("W/index.md", "# Start\n")
	write("W/zebra.md", "# Zebra\n")
	write("W/alpha.md", "---\ntitle: Alpha\n---\nText\n")
	write("W/mitte.md", "---\nleafwiki_id: ID-M\nleafwiki_title: Mitte\n---\n")
	write("W/kapitel/index.md", "---\nleafwiki_id: ID-K\nleafwiki_title: Kapitel\n---\n")
	write("W/kapitel/b.md", "# Bee\n")
	write("W/kapitel/a.md", "# Ah\n")
	write("W/assets/bild.png", "x")
	write("W/.versteckt.md", "# Nein\n")
	// Reihenfolge wie LeafWiki sie schreibt: nur Kennungen. Nicht genannte folgen von A bis Z.
	write("W/.order.json", `{"ordered_ids":["ID-K","ID-M"]}`)

	var wk Wiki
	e.do(e.anna, "POST", "/wikis", wikiReq{Area: a.ID, Path: "W"}).json(t, &wk)
	id := fmt.Sprint(wk.ID)
	var tr treeResp
	e.do(e.anna, "GET", "/wikis/"+id+"/tree", nil).json(t, &tr)
	if tr.Home != "W/index.md" {
		t.Fatalf("home %q", tr.Home)
	}
	if got := treeTitles(tr.Nodes); got != "Kapitel(Ah,Bee),Mitte,Alpha,Zebra" {
		t.Fatalf("tree %s", got)
	}
	if tr.Nodes[0].Page != "W/kapitel/index.md" || !tr.Nodes[0].IsDir {
		t.Fatalf("chapter %+v", tr.Nodes[0])
	}

	// Reihenfolge von Hand: die Datei behält ordered_ids für LeafWiki und bekommt die Namen.
	r := e.do(e.anna, "PUT", "/wikis/"+id+"/order", wikiOrderReq{Dir: "W", Names: []string{"zebra.md", "mitte.md", "gibtsnicht.md", "kapitel"}})
	if r.code != 200 {
		t.Fatalf("order %d %s", r.code, r.body)
	}
	data, _ := os.ReadFile(filepath.Join(root, "W", ".order.json"))
	var of orderFile
	json.Unmarshal(data, &of)
	if strings.Join(of.Names, ",") != "zebra.md,mitte.md,kapitel" || strings.Join(of.OrderedIDs, ",") != "ID-M,ID-K" {
		t.Fatalf("order file %s", data)
	}
	tr = treeResp{}
	e.do(e.anna, "GET", "/wikis/"+id+"/tree", nil).json(t, &tr)
	if got := treeTitles(tr.Nodes); got != "Zebra,Mitte,Kapitel(Ah,Bee),Alpha" {
		t.Fatalf("tree after order %s", got)
	}
	// Außerhalb des Wikis und ohne Schreibrecht nicht.
	if r := e.do(e.anna, "PUT", "/wikis/"+id+"/order", wikiOrderReq{Dir: "", Names: nil}); r.code != 400 {
		t.Fatalf("outside: %d", r.code)
	}
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "W", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	if r := e.do(e.ben, "PUT", "/wikis/"+id+"/order", wikiOrderReq{Dir: "W", Names: []string{"alpha.md"}}); r.code != 403 {
		t.Fatalf("ben order: %d", r.code)
	}

	// .order.json erscheint weder in der Liste noch im Index.
	_, entries := e.list(e.anna, a.ID, "W")
	if strings.Contains(names(entries), ".order.json") {
		t.Fatalf("listed: %s", names(entries))
	}
	if _, err := e.m.index.Scan(context.Background(), a, ""); err != nil {
		t.Fatal(err)
	}
	var n int
	e.db.QueryRow("SELECT count(*) FROM files WHERE name = '.order.json'").Scan(&n)
	if n != 0 {
		t.Fatalf(".order.json indexed %d", n)
	}

	// Seitensuche für Linkvorschläge.
	var pages []wikiPage
	e.do(e.anna, "GET", "/wikis/"+id+"/pages?q=ze", nil).json(t, &pages)
	if len(pages) != 1 || pages[0].Path != "W/zebra.md" {
		t.Fatalf("pages %+v", pages)
	}
	e.do(e.anna, "GET", "/wikis/"+id+"/pages?q=", nil).json(t, &pages)
	if len(pages) != 6 {
		t.Fatalf("all pages %+v", pages)
	}
}

func TestWikiBrokenLinks(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.do(e.anna, "POST", "/mkdir", map[string]any{"area": a.ID, "path": "", "name": "W"})
	put := func(p, content string) {
		q := url.Values{"area": {fmt.Sprint(a.ID)}, "path": {p}, "create": {"1"}}
		if r := e.do(e.anna, "PUT", "/text?"+q.Encode(), []byte(content)); r.code != 200 {
			t.Fatalf("put %s: %d %s", p, r.code, r.body)
		}
	}
	put("W/b.md", "# B\n")
	put("W/a.md", "[gut](b.md) [kaputt](fehlt.md) [extern](https://x.org)\n")
	put("anders.md", "[weg](nirgends.md)\n")
	var wk Wiki
	e.do(e.anna, "POST", "/wikis", wikiReq{Area: a.ID, Path: "W"}).json(t, &wk)
	id := fmt.Sprint(wk.ID)
	var broken []brokenLink
	e.do(e.anna, "GET", "/wikis/"+id+"/broken", nil).json(t, &broken)
	if len(broken) != 1 || broken[0].From != "W/a.md" || broken[0].To != "W/fehlt.md" {
		t.Fatalf("broken %+v", broken)
	}
	e.do(e.anna, "GET", "/wikis/"+id+"/broken?page=W/b.md", nil).json(t, &broken)
	if len(broken) != 0 {
		t.Fatalf("page b %+v", broken)
	}
	// Entsteht das Ziel, ist der Link nicht mehr defekt.
	put("W/fehlt.md", "# Da\n")
	e.do(e.anna, "GET", "/wikis/"+id+"/broken?page=W/a.md", nil).json(t, &broken)
	if len(broken) != 0 {
		t.Fatalf("after create %+v", broken)
	}
}

func TestOrderFileNotPublished(t *testing.T) {
	if !hiddenSitePath("doku/.order.json") {
		t.Fatal(".order.json must stay hidden on sites")
	}
}

func TestSiteNavUsesOrderFile(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	root := e.m.areas.AbsRoot(a)
	for rel, c := range map[string]string{
		"S/index.md":         "# Start\n",
		"S/a.md":             "# A\n",
		"S/b.md":             "# B\n",
		"S/kap/index.md":     "# Kap\n",
		"S/.order.json":      `{"ordered_ids":[],"ferrumnix_order":["b.md","kap","a.md"]}`,
		"S/kap/.order.json":  `{}`,
		"S/kap/z.md":         "# Z\n",
		"S/kap/y.md":         "# Y\n",
		"S/kap/.order.x.txt": "x",
	} {
		p := filepath.Join(root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o750)
		os.WriteFile(p, []byte(c), 0o640)
	}
	r, err := e.m.areas.Open(a)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	pages, err := e.m.collectPages(r, "S")
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	for _, n := range buildNav(pages) {
		titles = append(titles, n.Title)
	}
	if strings.Join(titles, ",") != "Start,B,Kap,A" {
		t.Fatalf("nav %v", titles)
	}
}
