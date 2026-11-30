package files

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/modules"
)

// --- Kopfzeilen und Hilfen ---

func TestParseFrontMatter(t *testing.T) {
	cases := []struct {
		name  string
		src   string
		want  frontMatter
		body  string
		draft bool
	}{
		{"none", "# Titel\nText", frontMatter{}, "# Titel\nText", false},
		{"full", "---\ntitle: Hallo Welt\ndate: 2026-03-14\norder: 3\ntags: [Reise, \"Italien\"]\n---\n\nText", frontMatter{Title: "Hallo Welt", Date: "2026-03-14", Order: 3, HasOrder: true, Tags: []string{"Reise", "Italien"}}, "Text", false},
		{"crlf", "---\r\ntitle: 'Mit CRLF'\r\ntags: a, b, a\r\n---\r\nZeile\r\n", frontMatter{Title: "Mit CRLF", Tags: []string{"a", "b"}}, "Zeile\n", false},
		{"draft", "---\ndraft: true\n---\nGeheim", frontMatter{Draft: true}, "Geheim", true},
		{"bom", "\xef\xbb\xbf---\ntitle: B\n---\nx", frontMatter{Title: "B"}, "x", false},
		{"bad date ignored", "---\ndate: gestern\n---\nx", frontMatter{}, "x", false},
		{"no closing line is text", "---\ntitle: X\nkein Ende", frontMatter{}, "---\ntitle: X\nkein Ende", false},
		{"broken line is text", "---\nDas ist eine Trennlinie im Text\n---\nweiter", frontMatter{}, "---\nDas ist eine Trennlinie im Text\n---\nweiter", false},
		{"comments and blanks", "---\n# Kommentar\n\ntitle: K\n---\nx", frontMatter{Title: "K"}, "x", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fm, body := parseFrontMatter(c.src)
			if fm.Title != c.want.Title || fm.Date != c.want.Date || fm.Order != c.want.Order || fm.HasOrder != c.want.HasOrder ||
				fm.Draft != c.draft || strings.Join(fm.Tags, ",") != strings.Join(c.want.Tags, ",") {
				t.Errorf("front matter = %+v, want %+v", fm, c.want)
			}
			if body != c.body {
				t.Errorf("body = %q, want %q", body, c.body)
			}
		})
	}
}

func TestMarkdownHelpers(t *testing.T) {
	if got := firstHeading("```\n# kein Titel\n```\n## Zwei\n# Echter Titel #\n"); got != "Echter Titel" {
		t.Errorf("firstHeading = %q", got)
	}
	for _, c := range [][2]string{{"2 Kapitel", "10 Kapitel"}, {"a", "B"}, {"Kapitel 2", "Kapitel 10"}, {"x", "x1"}} {
		if !naturalLess(c[0], c[1]) || naturalLess(c[1], c[0]) {
			t.Errorf("naturalLess(%q, %q) wrong", c[0], c[1])
		}
	}
}

// --- Umgebung ---

// sitePub ruft öffentliche Wege auf, wahlweise mit angemeldetem Konto im Kontext (so, wie der
// Server eine vorhandene Sitzung auf öffentlichen Wegen erkennt).
type sitePub struct {
	e    *env
	ip   string
	user *auth.User
	jar  []*http.Cookie
}

func (c *sitePub) do(method, target string, body any) resp {
	c.e.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, target, rd)
	for _, ck := range c.jar {
		req.AddCookie(ck)
	}
	ctx := modules.WithRequestInfo(req.Context(), modules.RequestInfo{ClientIP: c.ip})
	if c.user != nil {
		ctx = auth.WithUser(ctx, *c.user)
	}
	rec := httptest.NewRecorder()
	c.e.m.PublicRoutes().ServeHTTP(rec, req.WithContext(ctx))
	c.jar = append(c.jar, rec.Result().Cookies()...)
	return resp{code: rec.Code, body: rec.Body.Bytes(), header: rec.Header()}
}

func (e *env) createSite(t *testing.T, req siteReq) site {
	t.Helper()
	r := e.do(e.anna, "POST", "/sites", req)
	if r.code != http.StatusCreated {
		t.Fatalf("create site: %d %s", r.code, r.body)
	}
	var s site
	r.json(t, &s)
	return s
}

func (e *env) docsFixture(t *testing.T) Area {
	t.Helper()
	a := e.personal(e.anna)
	files := map[string]string{
		"index.md":           "---\ntitle: Start\n---\n# Willkommen\nHallo Startseite.",
		"02 Zweites.md":      "# Zweites Kapitel\nText zwei mit Zitrone.",
		"10 Zehntes.md":      "# Zehntes\nText zehn.",
		"Kapitel/index.md":   "# Kapitelseite\nÜbersicht.",
		"Kapitel/a.md":       "---\norder: 2\n---\n# Seite A\n![Bild](../assets/bild.png)",
		"Kapitel/b.md":       "---\norder: 1\n---\n# Seite B\nB.",
		"_vorlage.md":        "# Vorlage\nZitrone geheim.",
		"entwurf.md":         "---\ndraft: true\n---\n# Entwurf\nZitrone im Entwurf.",
		".geheim/x.md":       "# Versteckt",
		"assets/bild.png":    "PNG",
		"assets/notiz.md":    "# Kein Teil der Seite",
		"Leer/nur.txt":       "kein Markdown",
		"Anhang/bericht.pdf": "%PDF",
	}
	for p, content := range files {
		dir, name := parentOf(p), lastSegment(p)
		if r := e.upload(e.anna, a.ID, join("Doku", dir), name, content); r.code != http.StatusCreated {
			t.Fatalf("upload %s: %d %s", p, r.code, r.body)
		}
	}
	return a
}

func navTitles(nodes []*navNode) string {
	var parts []string
	for _, n := range nodes {
		s := n.Title
		if n.Path == nil {
			s += "(-)"
		}
		if len(n.Children) > 0 {
			s += "[" + navTitles(n.Children) + "]"
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, ",")
}

// --- Verwaltung ---

func TestSiteManagement(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)

	// Ben hat nur Leserecht: veröffentlichen darf er nicht.
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Doku", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	if r := e.do(e.ben, "POST", "/sites", siteReq{Area: a.ID, Path: "Doku", Slug: "bens-doku"}); r.code != http.StatusForbidden {
		t.Fatalf("ben with read right: %d %s", r.code, r.body)
	}
	for _, bad := range []siteReq{
		{Area: a.ID, Path: "", Slug: "wurzel"},
		{Area: a.ID, Path: "Doku/index.md", Slug: "datei"},
		{Area: a.ID, Path: "Doku", Slug: "Ab"},
		{Area: a.ID, Path: "Doku", Slug: "-start"},
		{Area: a.ID, Path: "Doku", Slug: "doppel--strich"},
		{Area: a.ID, Path: "Doku", Slug: "gut", Accent: "orange"},
		{Area: a.ID, Path: "Doku", Slug: "gut", Visibility: "password"},
		{Area: a.ID, Path: "Doku", Slug: "gut", Visibility: "password", Password: "abc"},
		{Area: a.ID, Path: "Doku", Slug: "gut", Logo: "../x.png"},
	} {
		if r := e.do(e.anna, "POST", "/sites", bad); r.code < 400 || r.code >= 500 {
			t.Errorf("accepted %+v: %d", bad, r.code)
		}
	}

	s := e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "Handbuch", Title: "Handbuch", Accent: "#AABBCC"})
	if s.Slug != "handbuch" || s.Kind != siteKindDocs || s.Theme != "auto" || s.Visibility != siteVisPublic || s.Accent != "#aabbcc" || s.URL != "/p/handbuch" {
		t.Fatalf("site defaults: %+v", s)
	}
	if r := e.do(e.anna, "POST", "/sites", siteReq{Area: a.ID, Path: "Doku", Slug: "handbuch"}); r.code != http.StatusConflict {
		t.Fatalf("taken slug: %d", r.code)
	}
	// Je Ordner höchstens eine Veröffentlichung.
	if r := e.do(e.anna, "POST", "/sites", siteReq{Area: a.ID, Path: "Doku", Slug: "zweite-adresse"}); r.code != http.StatusConflict || !strings.Contains(string(r.body), "already_published") {
		t.Fatalf("second site for the same folder: %d %s", r.code, r.body)
	}
	var check map[string]bool
	e.do(e.anna, "GET", "/sites/check?slug=handbuch", nil).json(t, &check)
	if !check["valid"] || check["available"] {
		t.Fatalf("check taken: %v", check)
	}
	e.do(e.anna, "GET", "/sites/check?slug=neu-hier", nil).json(t, &check)
	if !check["valid"] || !check["available"] {
		t.Fatalf("check free: %v", check)
	}
	e.do(e.anna, "GET", "/sites/check?slug=X!", nil).json(t, &check)
	if check["valid"] || check["available"] {
		t.Fatalf("check invalid: %v", check)
	}

	var list []site
	e.do(e.anna, "GET", "/sites", nil).json(t, &list)
	if len(list) != 1 || list[0].ID != s.ID {
		t.Fatalf("anna's sites: %+v", list)
	}
	e.do(e.ben, "GET", "/sites", nil).json(t, &list)
	if len(list) != 0 {
		t.Fatalf("ben sees foreign sites: %+v", list)
	}

	// Ändern: Kennwort nötig beim Wechsel auf password, danach bleibt es bei leerem Feld.
	upd := siteReq{Slug: "handbuch", Visibility: siteVisPassword}
	if r := e.do(e.anna, "PUT", fmt.Sprintf("/sites/%d", s.ID), upd); r.code != http.StatusBadRequest {
		t.Fatalf("password site without password: %d", r.code)
	}
	upd.Password = "geheim1"
	var got site
	e.do(e.anna, "PUT", fmt.Sprintf("/sites/%d", s.ID), upd).json(t, &got)
	if !got.HasPassword || got.Kind != siteKindDocs {
		t.Fatalf("after update: %+v", got)
	}
	upd.Password = ""
	upd.Title = "Neu"
	e.do(e.anna, "PUT", fmt.Sprintf("/sites/%d", s.ID), upd).json(t, &got)
	if !got.HasPassword || got.Title != "Neu" {
		t.Fatalf("password kept: %+v", got)
	}
	upd.Visibility = siteVisPublic
	e.do(e.anna, "PUT", fmt.Sprintf("/sites/%d", s.ID), upd).json(t, &got)
	if got.HasPassword {
		t.Fatalf("password not cleared for public site: %+v", got)
	}
	if r := e.do(e.ben, "PUT", fmt.Sprintf("/sites/%d", s.ID), upd); r.code != http.StatusNotFound {
		t.Fatalf("ben updates anna's site: %d", r.code)
	}
	if r := e.do(e.ben, "DELETE", fmt.Sprintf("/sites/%d", s.ID), nil); r.code != http.StatusNotFound {
		t.Fatalf("ben deletes anna's site: %d", r.code)
	}
	if r := e.do(e.anna, "DELETE", fmt.Sprintf("/sites/%d", s.ID), nil); r.code != http.StatusOK {
		t.Fatalf("delete: %d", r.code)
	}
	e.do(e.anna, "GET", "/sites/check?slug=handbuch", nil).json(t, &check)
	if !check["available"] {
		t.Fatal("slug not free after delete")
	}
}

// --- Öffentlich: Dokumentation ---

func TestPublicDocsSite(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)
	e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "doku", Subtitle: "Alles drin"})
	c := &sitePub{e: e, ip: "1.2.3.4"}

	r := c.do("GET", "/site/doku", nil)
	if r.code != http.StatusOK || r.header.Get("X-Robots-Tag") != "noindex, nofollow" || r.header.Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("site info: %d %v", r.code, r.header)
	}
	var info struct {
		Kind     string     `json:"kind"`
		Title    string     `json:"title"`
		Subtitle string     `json:"subtitle"`
		Nav      []*navNode `json:"nav"`
		WikiID   *int64     `json:"wikiId"`
		CanEdit  *bool      `json:"canEdit"`
	}
	r.json(t, &info)
	if info.Kind != "docs" || info.Title != "Doku" || info.Subtitle != "Alles drin" || info.WikiID != nil || info.CanEdit != nil {
		t.Fatalf("info: %+v", info)
	}
	// Startseite vorn, dann wie in der Wiki-Ansicht nach Titel von A bis Z (order in den
	// Kopfzeilen zählt nicht mehr), Ordner als Kapitel mit eigener Seite; Entwurf, Vorlage,
	// versteckte Ordner, assets und Ordner ohne Markdown fehlen.
	if got := navTitles(info.Nav); got != "Start,Kapitelseite[Seite A,Seite B],Zehntes,Zweites Kapitel" {
		t.Fatalf("nav = %s", got)
	}
	if info.Nav[0].File != "index.md" || info.Nav[1].File != "Kapitel/index.md" || info.Nav[1].Children[0].File != "Kapitel/a.md" {
		t.Fatalf("nav files: %+v %+v", info.Nav[0], info.Nav[1])
	}

	page := func(p string) (int, map[string]any) {
		r := c.do("GET", "/site/doku/page?path="+url.QueryEscape(p), nil)
		var out map[string]any
		json.Unmarshal(r.body, &out)
		return r.code, out
	}
	code, start := page("")
	if code != 200 || start["title"] != "Start" || start["markdown"] != "# Willkommen\nHallo Startseite." || start["prev"] != nil {
		t.Fatalf("start page: %d %v", code, start)
	}
	if next := start["next"].(map[string]any); next["path"] != "Kapitel" {
		t.Fatalf("next after start: %v", next)
	}
	code, kap := page("Kapitel")
	if code != 200 || kap["title"] != "Kapitelseite" || kap["dir"] != "Kapitel" || kap["file"] != "Kapitel/index.md" {
		t.Fatalf("chapter page: %d %v", code, kap)
	}
	code, pa := page("Kapitel/a.md")
	if code != 200 || pa["title"] != "Seite A" || pa["dir"] != "Kapitel" || pa["file"] != "Kapitel/a.md" {
		t.Fatalf("page with .md: %d %v", code, pa)
	}
	if prev, next := pa["prev"].(map[string]any), pa["next"].(map[string]any); prev["path"] != "Kapitel" || next["path"] != "Kapitel/b" {
		t.Fatalf("prev/next of A: %v %v", prev, next)
	}
	if _, last := page("02 Zweites"); last["next"] != nil {
		t.Fatalf("last page has next: %v", last["next"])
	}
	for _, hidden := range []string{"entwurf", "_vorlage", ".geheim/x", "assets/notiz", "../x", "Leer/nur"} {
		if code, _ := page(hidden); code != http.StatusNotFound && code != http.StatusBadRequest {
			t.Errorf("hidden page %q: %d", hidden, code)
		}
	}

	if r := c.do("GET", "/site/doku/asset?path=assets/bild.png", nil); r.code != 200 || string(r.body) != "PNG" {
		t.Fatalf("asset: %d %q", r.code, r.body)
	}
	if r := c.do("GET", "/site/doku/asset?path=Anhang/bericht.pdf", nil); r.code != 200 {
		t.Fatalf("pdf asset: %d", r.code)
	}
	for _, bad := range []string{"entwurf.md", "assets/notiz.md", "_vorlage.md", ".geheim/x.md", "../Doku/index.md", "Leer/nur.txt/../../x"} {
		if r := c.do("GET", "/site/doku/asset?path="+url.QueryEscape(bad), nil); r.code == 200 {
			t.Errorf("asset %q served: %s", bad, r.body)
		}
	}
	if r := c.do("GET", "/site/unbekannt", nil); r.code != http.StatusNotFound {
		t.Fatalf("unknown slug: %d", r.code)
	}

	// Symlink im Ordner: weder Seite noch Datei dahinter.
	root := e.m.areas.AbsRoot(a)
	os.WriteFile(filepath.Join(root, "Privat.md"), []byte("# Privat\nnicht teilen"), 0o644)
	if err := os.Symlink("../Privat.md", filepath.Join(root, "Doku", "link.md")); err == nil {
		if code, _ := page("link"); code == 200 {
			t.Fatal("symlinked page served")
		}
	}
}

// --- Früherer Blog, Bearbeiten, Anhänge aus LeafWiki ---

func TestFormerBlogShownAsDocs(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)
	s := e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "alt"})
	// Ein Eintrag aus der Zeit, als es Blogs gab: wird wie jede Veröffentlichung gezeigt.
	if _, err := e.m.db.Exec("UPDATE sites SET kind = 'blog' WHERE id = ?", s.ID); err != nil {
		t.Fatal(err)
	}
	c := &sitePub{e: e, ip: "1.2.3.4"}
	var info map[string]any
	c.do("GET", "/site/alt", nil).json(t, &info)
	if info["kind"] != "docs" || info["posts"] != nil || info["tags"] != nil || len(info["nav"].([]any)) == 0 {
		t.Fatalf("former blog: %v", info)
	}
	if r := c.do("GET", "/site/alt/page?path=", nil); r.code != http.StatusOK {
		t.Fatalf("start page of former blog: %d", r.code)
	}
	var list []site
	e.do(e.anna, "GET", "/sites", nil).json(t, &list)
	if len(list) != 1 || list[0].Kind != "docs" {
		t.Fatalf("list: %+v", list)
	}
}

func TestSiteEditLink(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)
	e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "doku"})
	type editInfo struct {
		WikiID  *int64 `json:"wikiId"`
		CanEdit *bool  `json:"canEdit"`
	}
	get := func(c *sitePub) editInfo {
		var out editInfo
		r := c.do("GET", "/site/doku", nil)
		if r.code != http.StatusOK {
			t.Fatalf("info: %d", r.code)
		}
		r.json(t, &out)
		return out
	}
	anna := &sitePub{e: e, ip: "1.1.1.1", user: &e.anna}
	if got := get(anna); got.WikiID != nil {
		t.Fatalf("folder is no wiki yet: %+v", got)
	}
	var wk Wiki
	e.do(e.anna, "POST", "/wikis", wikiReq{Area: a.ID, Path: "Doku"}).json(t, &wk)
	if got := get(anna); got.WikiID == nil || *got.WikiID != wk.ID || got.CanEdit == nil || !*got.CanEdit {
		t.Fatalf("owner: %+v", got)
	}
	// Ohne Anmeldung nichts davon.
	if got := get(&sitePub{e: e, ip: "1.1.1.2"}); got.WikiID != nil || got.CanEdit != nil {
		t.Fatalf("anonymous: %+v", got)
	}
	// Angemeldet ohne Leserecht auf den Ordner: die öffentliche Seite ja, das Wiki nicht.
	ben := &sitePub{e: e, ip: "1.1.1.3", user: &e.ben}
	if got := get(ben); got.WikiID != nil || got.CanEdit != nil {
		t.Fatalf("ben without right: %+v", got)
	}
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Doku", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	if got := get(ben); got.WikiID == nil || got.CanEdit == nil || *got.CanEdit {
		t.Fatalf("ben with read right: %+v", got)
	}
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Doku", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Write})
	if got := get(ben); got.CanEdit == nil || !*got.CanEdit {
		t.Fatalf("ben with write right: %+v", got)
	}
}

func TestWikiListShowsSite(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)
	var wk Wiki
	e.do(e.anna, "POST", "/wikis", wikiReq{Area: a.ID, Path: "Doku"}).json(t, &wk)
	if wk.Site != nil {
		t.Fatalf("new wiki already published: %+v", wk.Site)
	}
	s := e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "doku", Visibility: siteVisAccounts})
	var list []Wiki
	e.do(e.anna, "GET", "/wikis", nil).json(t, &list)
	if len(list) != 1 || list[0].Site == nil || list[0].Site.ID != s.ID || list[0].Site.Slug != "doku" ||
		list[0].Site.Visibility != siteVisAccounts || list[0].Site.URL != "/p/doku" || !list[0].Site.Own {
		t.Fatalf("list: %+v", list)
	}
	var one Wiki
	e.do(e.anna, "GET", fmt.Sprintf("/wikis/%d", wk.ID), nil).json(t, &one)
	if one.Site == nil || !one.Site.Own {
		t.Fatalf("get: %+v", one)
	}
	// Ben liest mit, verwaltet die Veröffentlichung aber nicht.
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Doku", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	e.do(e.ben, "GET", "/wikis", nil).json(t, &list)
	if len(list) != 1 || list[0].Site == nil || list[0].Site.Own {
		t.Fatalf("ben: %+v", list)
	}
}

func TestSiteLeafWikiAssets(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	root := e.m.areas.AbsRoot(a)
	for rel, c := range map[string]string{
		"LW/root/index.md":           "# Start\n![Bild](/assets/abc/bild.png)\n[Datei](/assets/abc/mit%20leer.pdf)",
		"LW/root/entwurf.md":         "---\ndraft: true\n---\n![x](/assets/abc/geheim.png)",
		"LW/assets/abc/bild.png":     "PNG",
		"LW/assets/abc/mit leer.pdf": "%PDF",
		"LW/assets/abc/geheim.png":   "PNG",
		"LW/assets/abc/frei.png":     "PNG",
		"LW/assets/abc/notiz.md":     "# x",
		"LW/andere/bild.png":         "PNG",
	} {
		p := filepath.Join(root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o750)
		os.WriteFile(p, []byte(c), 0o640)
	}
	e.createSite(t, siteReq{Area: a.ID, Path: "LW/root", Slug: "leaf"})
	c := &sitePub{e: e, ip: "1.2.3.4"}
	get := func(p string) resp {
		return c.do("GET", "/site/leaf/asset?leaf=1&path="+url.QueryEscape(p), nil)
	}
	if r := get("assets/abc/bild.png"); r.code != 200 || string(r.body) != "PNG" {
		t.Fatalf("referenced leaf asset: %d %s", r.code, r.body)
	}
	if r := get("assets/abc/mit leer.pdf"); r.code != 200 {
		t.Fatalf("encoded reference: %d", r.code)
	}
	// Nur aus einer veröffentlichten Seite verwiesen, nur unter assets, nie Markdown, nie hinaus.
	for _, bad := range []string{"assets/abc/geheim.png", "assets/abc/frei.png", "assets/abc/notiz.md", "andere/bild.png", "../LW/andere/bild.png", "assets"} {
		if r := get(bad); r.code == 200 {
			t.Errorf("leaf asset %q served", bad)
		}
	}
	// Ohne leaf=1 gilt weiter nur der Ordner der Seite.
	if r := c.do("GET", "/site/leaf/asset?path=assets/abc/bild.png", nil); r.code == 200 {
		t.Fatal("sibling assets served without leaf")
	}
	// Symlink unter assets: nie.
	if err := os.Symlink("../../andere/bild.png", filepath.Join(root, "LW", "assets", "abc", "link.png")); err == nil {
		os.WriteFile(filepath.Join(root, "LW", "root", "zwei.md"), []byte("![l](/assets/abc/link.png)"), 0o640)
		if r := get("assets/abc/link.png"); r.code == 200 {
			t.Fatal("symlinked leaf asset served")
		}
	}
}

// --- Sichtbarkeit ---

func TestSitePassword(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)
	e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "geheim", Title: "Geheimes Handbuch", Visibility: siteVisPassword, Password: "sesam1"})
	c := &sitePub{e: e, ip: "5.6.7.8"}

	r := c.do("GET", "/site/geheim", nil)
	var locked map[string]string
	r.json(t, &locked)
	if r.code != http.StatusUnauthorized || locked["error"] != "password_required" || locked["title"] != "Geheimes Handbuch" {
		t.Fatalf("locked: %d %v", r.code, locked)
	}
	for _, p := range []string{"/site/geheim/page?path=", "/site/geheim/asset?path=assets/bild.png", "/site/geheim/search?q=zitrone"} {
		if r := c.do("GET", p, nil); r.code != http.StatusUnauthorized {
			t.Errorf("%s without password: %d", p, r.code)
		}
	}
	if r := c.do("POST", "/site/geheim/unlock", map[string]string{"password": "falsch"}); r.code != http.StatusUnauthorized {
		t.Fatalf("wrong password: %d", r.code)
	}
	if r := c.do("POST", "/site/geheim/unlock", map[string]string{"password": "sesam1"}); r.code != http.StatusOK {
		t.Fatalf("unlock: %d %s", r.code, r.body)
	}
	if r := c.do("GET", "/site/geheim/page?path=", nil); r.code != http.StatusOK {
		t.Fatalf("after unlock: %d", r.code)
	}
	// Das Cookie einer Seite öffnet keinen Freigabelink gleicher Nummer und umgekehrt: eigener
	// Name und eigener Bereich in der Signatur.
	for _, ck := range c.jar {
		if !strings.HasPrefix(ck.Name, "fnx_site_") {
			t.Fatalf("unexpected cookie %s", ck.Name)
		}
	}
	// Angemeldet mit Leserecht auf den Ordner geht es ohne Kennwort.
	owner := &sitePub{e: e, ip: "9.9.9.9", user: &e.anna}
	if r := owner.do("GET", "/site/geheim", nil); r.code != http.StatusOK {
		t.Fatalf("owner without password: %d", r.code)
	}
	ben := &sitePub{e: e, ip: "9.9.9.8", user: &e.ben}
	if r := ben.do("GET", "/site/geheim", nil); r.code != http.StatusUnauthorized {
		t.Fatalf("ben without right needs the password: %d", r.code)
	}
}

func TestSiteUnlockRateLimit(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)
	e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "tresor", Visibility: siteVisPassword, Password: "richtig"})
	c := &sitePub{e: e, ip: "6.6.6.6"}
	for i := 0; i < 10; i++ {
		c.do("POST", "/site/tresor/unlock", map[string]string{"password": "falsch"})
	}
	if r := c.do("POST", "/site/tresor/unlock", map[string]string{"password": "richtig"}); r.code != http.StatusTooManyRequests {
		t.Fatalf("after ten failures: %d", r.code)
	}
}

func TestSiteAccounts(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)
	e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "familie", Title: "Familie", Visibility: siteVisAccounts})

	anon := &sitePub{e: e, ip: "1.1.1.1"}
	r := anon.do("GET", "/site/familie", nil)
	var locked map[string]string
	r.json(t, &locked)
	if r.code != http.StatusUnauthorized || locked["error"] != "login_required" || locked["title"] != "Familie" {
		t.Fatalf("anonymous: %d %v", r.code, locked)
	}
	ben := &sitePub{e: e, ip: "1.1.1.2", user: &e.ben}
	if r := ben.do("GET", "/site/familie", nil); r.code != http.StatusNotFound {
		t.Fatalf("ben without right: %d", r.code)
	}
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Doku", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	if r := ben.do("GET", "/site/familie/page?path=", nil); r.code != http.StatusOK {
		t.Fatalf("ben with right: %d", r.code)
	}
	// Kein Kennwort-Weg für Seiten nur für Konten.
	if r := anon.do("POST", "/site/familie/unlock", map[string]string{"password": "x"}); r.code != http.StatusOK {
		t.Fatalf("unlock on accounts site: %d", r.code)
	}
	if r := anon.do("GET", "/site/familie", nil); r.code != http.StatusUnauthorized {
		t.Fatalf("unlock must not open accounts site: %d", r.code)
	}
}

// --- Verschieben, Löschen, Rechte des Besitzers ---

func TestSiteFollowsRenameAndDelete(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)
	s := e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "wandert"})
	c := &sitePub{e: e, ip: "1.2.3.4"}

	if r := e.do(e.anna, "POST", "/rename", locReq{Area: a.ID, Path: "Doku", Name: "Handbuch"}); r.code != http.StatusOK {
		t.Fatalf("rename: %d %s", r.code, r.body)
	}
	got, err := e.m.siteByID(context.Background(), s.ID)
	if err != nil || got.Path != "Handbuch" {
		t.Fatalf("site after rename: %+v %v", got, err)
	}
	if r := c.do("GET", "/site/wandert/page?path=", nil); r.code != http.StatusOK {
		t.Fatalf("page after rename: %d", r.code)
	}
	e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"Handbuch"}})
	if r := c.do("GET", "/site/wandert", nil); r.code != http.StatusNotFound {
		t.Fatalf("site after delete: %d", r.code)
	}
	if _, err := e.m.siteByID(context.Background(), s.ID); err == nil {
		t.Fatal("site row survived delete")
	}
}

func TestSiteEndsWhenOwnerLosesAccess(t *testing.T) {
	e := newEnv(t)
	shared, _ := e.m.areas.CreateShared(context.Background(), "Familie")
	e.upload(e.admin, shared.ID, "Doku", "index.md", "# Start")
	e.do(e.admin, "POST", "/acl", aclReq{Area: shared.ID, Path: "Doku", PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Manage})
	e.createSiteFor(t, e.anna, siteReq{Area: shared.ID, Path: "Doku", Slug: "familie-doku"})
	c := &sitePub{e: e, ip: "1.2.3.4"}
	if r := c.do("GET", "/site/familie-doku", nil); r.code != http.StatusOK {
		t.Fatalf("before: %d", r.code)
	}
	e.do(e.admin, "POST", "/acl", aclReq{Area: shared.ID, Path: "Doku", PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: None})
	if r := c.do("GET", "/site/familie-doku", nil); r.code != http.StatusNotFound {
		t.Fatalf("after owner lost access: %d", r.code)
	}
}

func (e *env) createSiteFor(t *testing.T, u auth.User, req siteReq) site {
	t.Helper()
	r := e.do(u, "POST", "/sites", req)
	if r.code != http.StatusCreated {
		t.Fatalf("create site: %d %s", r.code, r.body)
	}
	var s site
	r.json(t, &s)
	return s
}

// --- Suche ---

func TestSiteSearch(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)
	e.upload(e.anna, a.ID, "", "Außerhalb.md", "# Draußen\nZitrone auch hier.")
	e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "suche"})
	if _, err := e.m.index.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	c := &sitePub{e: e, ip: "1.2.3.4"}
	var hits []siteHit
	c.do("GET", "/site/suche/search?q=zitrone", nil).json(t, &hits)
	// Nur die veröffentlichte Seite im Ordner: nicht die Vorlage, nicht der Entwurf, nicht die
	// Datei außerhalb.
	if len(hits) != 1 || hits[0].Path != "02 Zweites" || hits[0].Title != "Zweites Kapitel" || !strings.Contains(hits[0].Snippet, markStart) {
		t.Fatalf("hits = %+v", hits)
	}
	c.do("GET", "/site/suche/search?q=", nil).json(t, &hits)
	if len(hits) != 0 {
		t.Fatalf("empty query: %+v", hits)
	}
}
