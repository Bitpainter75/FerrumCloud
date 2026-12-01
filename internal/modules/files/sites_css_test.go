package files

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestCheckSiteCSS(t *testing.T) {
	ok := []string{
		"",
		".site-header { background: #123456; }\n.md-content h1 { font-family: 'Georgia', serif; }",
		`body { background: url(data:image/png;base64,iVBORw0KGgo=) no-repeat; }`,
		`.x { background-image: url( "data:image/webp;base64,AAAA" ); }`,
		`.x { background-image: URL('data:image/JPEG;base64,AAAA'); }`,
		`.quote::before { content: "\201C"; }`,
		`.srcset-like { color: red; } /* url(http://x) im Kommentar stört nicht */`,
		`@media (max-width: 900px) { .site-nav { display: none; } }`,
	}
	for _, css := range ok {
		if err := checkSiteCSS(css); err != nil {
			t.Errorf("rejected %q: %v", css, err)
		}
	}
	bad := map[string]string{
		`@import "https://evil.example/x.css";`:                         "import",
		`@IMPORT url(x.css);`:                                           "import",
		`@im/**/port "x.css";`:                                          "import",
		`@\69mport "x.css";`:                                            "import",
		`@font-face { font-family: X; src: local(Arial); }`:             "font_face",
		`body { background: url(https://evil.example/p.png); }`:         "url",
		`body { background: url("//evil.example/p.png"); }`:             "url",
		`body { background: url(/api/m/files/raw?path=x); }`:            "url",
		`body { background: \75 rl(https://evil.example/p.png); }`:      "url",
		`body { background: u\rl(https://evil.example/p.png); }`:        "url",
		`body { background: url(data:image/svg+xml;base64,PHN2Zz4=); }`: "url",
		`body { background: url(data:text/html,x); }`:                   "url",
		`body { background: src("https://evil.example/p.png"); }`:       "url",
		`body { background: image-set("https://e.example/a.png" 1x); }`: "image_set",
		`body { background: -webkit-image-set("a.png" 1x); }`:           "image_set",
		`body { width: expression(alert(1)); }`:                         "expression",
		`a { background: javascript:alert(1); }`:                        "script",
		`body { behavior: url(x.htc); }`:                                "behavior",
		`body { -moz-binding: url(x.xml#y); }`:                          "binding",
		`</style><script>alert(1)</script>`:                             "angle_bracket",
		`body { content: "\3c /style>"; }`:                              "angle_bracket",
		"body { color: red; }\x00":                                      "invalid_text",
		"body { color: \xff; }":                                         "invalid_text",
		`body { color: red; } /* url(http://x)`:                         "",
	}
	for css, reason := range bad {
		err := checkSiteCSS(css)
		if reason == "" {
			// Ein offener Kommentar reicht bis zum Ende: erlaubt.
			if err != nil {
				t.Errorf("open comment rejected: %v", err)
			}
			continue
		}
		ce, ok := err.(cssError)
		if !ok || ce.reason != reason {
			t.Errorf("%q: got %v, want %s", css, err, reason)
		}
	}
	if err := checkSiteCSS(strings.Repeat("a", maxSiteCSS+1)); err == nil || err.(cssError).reason != "too_large" {
		t.Errorf("too large: %v", err)
	}
}

func TestSiteCustomCSS(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)
	css := ".site-header { background: #102030; }"
	s := e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "stil", CustomCSS: &css})
	if s.CustomCSS != css {
		t.Fatalf("custom css after create: %q", s.CustomCSS)
	}
	c := &sitePub{e: e, ip: "1.2.3.4"}
	r := c.do("GET", "/site/stil/style.css", nil)
	if r.code != http.StatusOK || string(r.body) != css {
		t.Fatalf("style: %d %q", r.code, r.body)
	}
	if ct := r.header.Get("Content-Type"); ct != "text/css; charset=utf-8" {
		t.Fatalf("content type %q", ct)
	}
	if r.header.Get("X-Content-Type-Options") != "nosniff" || r.header.Get("ETag") == "" {
		t.Fatalf("headers: %v", r.header)
	}
	var info map[string]any
	c.do("GET", "/site/stil", nil).json(t, &info)
	if _, ok := info["css"]; !ok {
		t.Fatalf("info without css version: %v", info)
	}

	// Abgewiesen mit Grund; die bisherige Fassung bleibt.
	bad := "@import 'https://evil.example/x.css';"
	upd := siteReq{Slug: "stil", CustomCSS: &bad}
	r = e.do(e.anna, "PUT", fmt.Sprintf("/sites/%d", s.ID), upd)
	if r.code != http.StatusBadRequest || !strings.Contains(string(r.body), `"invalid_css"`) || !strings.Contains(string(r.body), `"import"`) {
		t.Fatalf("bad css: %d %s", r.code, r.body)
	}
	// Ändern ohne das Feld behält das CSS.
	if r := e.do(e.anna, "PUT", fmt.Sprintf("/sites/%d", s.ID), siteReq{Slug: "stil", Title: "Neu"}); r.code != http.StatusOK {
		t.Fatalf("update: %d %s", r.code, r.body)
	}
	if got, _ := e.m.siteByID(t.Context(), s.ID); got.CustomCSS != css {
		t.Fatalf("css lost on update without field: %q", got.CustomCSS)
	}
	// Nur der Besitzer ändert es.
	other := ".x{color:red}"
	if r := e.do(e.ben, "PUT", fmt.Sprintf("/sites/%d", s.ID), siteReq{Slug: "stil", CustomCSS: &other}); r.code != http.StatusNotFound {
		t.Fatalf("ben changes css: %d", r.code)
	}

	// Papierkorb und Wiederherstellen nehmen das CSS mit.
	if r := e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"Doku"}}); r.code != 200 {
		t.Fatalf("delete: %d %s", r.code, r.body)
	}
	if r := c.do("GET", "/site/stil/style.css", nil); r.code != http.StatusNotFound {
		t.Fatalf("style while in trash: %d", r.code)
	}
	it := e.trashEntry(t, a.ID, "Doku")
	if r := e.do(e.anna, "POST", fmt.Sprintf("/trash/%d/restore", it.ID), nil); r.code != http.StatusOK {
		t.Fatalf("restore: %d %s", r.code, r.body)
	}
	if r := c.do("GET", "/site/stil/style.css", nil); r.code != http.StatusOK || string(r.body) != css {
		t.Fatalf("style after restore: %d %q", r.code, r.body)
	}

	// Leeren: leere Datei, keine Version in den Angaben.
	empty := ""
	if r := e.do(e.anna, "PUT", fmt.Sprintf("/sites/%d", s.ID), siteReq{Slug: "stil", CustomCSS: &empty}); r.code != http.StatusOK {
		t.Fatalf("clear: %d %s", r.code, r.body)
	}
	if r := c.do("GET", "/site/stil/style.css", nil); r.code != http.StatusOK || len(r.body) != 0 {
		t.Fatalf("empty style: %d %q", r.code, r.body)
	}
}

func TestSiteCustomCSSVisibility(t *testing.T) {
	e := newEnv(t)
	a := e.docsFixture(t)
	css := ".site-header { color: red; }"
	e.createSite(t, siteReq{Area: a.ID, Path: "Doku", Slug: "zugang", Visibility: siteVisPassword, Password: "sesam1", CustomCSS: &css})
	c := &sitePub{e: e, ip: "5.6.7.8"}
	if r := c.do("GET", "/site/zugang/style.css", nil); r.code != http.StatusUnauthorized {
		t.Fatalf("locked style: %d", r.code)
	}
	c.do("POST", "/site/zugang/unlock", map[string]string{"password": "sesam1"})
	if r := c.do("GET", "/site/zugang/style.css", nil); r.code != http.StatusOK || string(r.body) != css {
		t.Fatalf("unlocked style: %d %q", r.code, r.body)
	}
	e.createSite(t, siteReq{Area: a.ID, Path: "Doku/Kapitel", Slug: "konten", Visibility: siteVisAccounts, CustomCSS: &css})
	if r := (&sitePub{e: e, ip: "5.6.7.9"}).do("GET", "/site/konten/style.css", nil); r.code != http.StatusUnauthorized {
		t.Fatalf("accounts style without login: %d", r.code)
	}
	if r := (&sitePub{e: e, ip: "5.6.7.9", user: &e.ben}).do("GET", "/site/konten/style.css", nil); r.code != http.StatusNotFound {
		t.Fatalf("accounts style for ben without right: %d", r.code)
	}
}
