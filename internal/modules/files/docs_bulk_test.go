package files

import (
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func TestDocFacetsHidePrivateTags(t *testing.T) {
	e, _ := docsEnv(t)
	shared, _ := e.m.areas.CreateShared(context.Background(), "Haushalt")
	e.do(e.admin, "POST", "/acl", aclReq{Area: shared.ID, PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Write})
	e.do(e.admin, "POST", "/acl", aclReq{Area: shared.ID, PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	e.upload(e.admin, shared.ID, "", "a.pdf", "%PDF-1.4")
	e.upload(e.admin, shared.ID, "", "b.pdf", "%PDF-1.4")
	common := e.createTag(e.anna, "Rechnung", false)
	private := e.createTag(e.anna, "Steuer anna", true)
	corr := e.createCorr(e.anna, "Stadtwerke")
	for _, p := range []string{"a.pdf", "b.pdf"} {
		e.do(e.anna, "POST", "/docs/item", map[string]any{"area": shared.ID, "path": p,
			"tagIds": []int64{common.ID, private.ID}, "correspondentId": corr.ID})
	}

	facets := func(u string) (map[int64]int, map[int64]int) {
		var out struct {
			Tags           []facetCount `json:"tags"`
			Correspondents []facetCount `json:"correspondents"`
		}
		user := e.anna
		if u == "ben" {
			user = e.ben
		}
		r := e.do(user, "GET", "/docs/facets", nil)
		if r.code != 200 {
			t.Fatalf("facets: %d %s", r.code, r.body)
		}
		r.json(t, &out)
		tags, corrs := map[int64]int{}, map[int64]int{}
		for _, f := range out.Tags {
			tags[f.ID] = f.Count
		}
		for _, f := range out.Correspondents {
			corrs[f.ID] = f.Count
		}
		return tags, corrs
	}
	tags, corrs := facets("anna")
	if tags[common.ID] != 2 || tags[private.ID] != 2 || corrs[corr.ID] != 2 {
		t.Fatalf("anna facets: %v %v", tags, corrs)
	}
	// Ben sieht die Dokumente erst über ein Recht am gemeinsamen Schlagwort (Ordnerrechte zählen
	// in der Sicht Dokumente nicht), Annas privates Schlagwort nie.
	if tags, _ = facets("ben"); len(tags) != 0 {
		t.Fatalf("ben sees documents by folder rights: %v", tags)
	}
	e.grant("tag", common.ID, DocGrant{UserID: e.ben.ID, Level: Read})
	tags, _ = facets("ben")
	if tags[common.ID] != 2 || tags[private.ID] != 0 {
		t.Fatalf("ben sees private tag: %v", tags)
	}
}

func TestSearchFilteredByTagAndCorrespondent(t *testing.T) {
	e, _ := docsEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "strom.txt", "Abschlag Strom")
	e.upload(e.anna, a.ID, "", "gas.txt", "Abschlag Gas")
	if _, err := e.m.index.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	tag := e.createTag(e.anna, "Rechnung", false)
	private := e.createTag(e.ben, "Ben privat", true)
	corr := e.createCorr(e.anna, "Stadtwerke")
	e.do(e.anna, "POST", "/docs/item", map[string]any{"area": a.ID, "path": "strom.txt", "tagIds": []int64{tag.ID}, "correspondentId": corr.ID})

	search := func(q string) []SearchHit {
		var hits []SearchHit
		r := e.do(e.anna, "GET", "/search?"+q, nil)
		if r.code != 200 {
			t.Fatalf("search %s: %d %s", q, r.code, r.body)
		}
		r.json(t, &hits)
		return hits
	}
	if hits := search("q=Abschlag"); len(hits) != 2 {
		t.Fatalf("unfiltered: %+v", hits)
	}
	if hits := search(fmt.Sprintf("q=Abschlag&tag=%d", tag.ID)); len(hits) != 1 || hits[0].Path != "strom.txt" {
		t.Fatalf("by tag: %+v", hits)
	}
	if hits := search(fmt.Sprintf("q=Abschlag&correspondent=%d", corr.ID)); len(hits) != 1 {
		t.Fatalf("by correspondent: %+v", hits)
	}
	// Nur Filter, kein Suchwort: alle Dokumente dazu.
	if hits := search(fmt.Sprintf("tag=%d", tag.ID)); len(hits) != 1 || hits[0].Path != "strom.txt" {
		t.Fatalf("filter only: %+v", hits)
	}
	// Ein privates Schlagwort eines anderen ergibt nichts.
	if hits := search(fmt.Sprintf("q=Abschlag&tag=%d", private.ID)); len(hits) != 0 {
		t.Fatalf("foreign private tag: %+v", hits)
	}
}

func TestDocDateRange(t *testing.T) {
	e, _ := docsEnv(t) // now: 2026-11-29
	a := e.personal(e.anna)
	for name, date := range map[string]string{"alt.pdf": "2025-03-01", "neu.pdf": "2026-11-20", "frueh.pdf": "2026-02-01"} {
		e.upload(e.anna, a.ID, "", name, "%PDF-1.4")
		e.do(e.anna, "POST", "/docs/item", map[string]any{"area": a.ID, "path": name, "date": date})
	}
	cases := []struct {
		q    string
		want int
	}{
		{"range=thisYear", 2},
		{"range=lastYear", 1},
		{"range=last30", 1},
		{"from=2026-01-01&to=2026-06-30", 1},
		{"from=2025-01-01", 3},
		{"to=2025-12-31", 1},
	}
	for _, c := range cases {
		if total, _ := e.docs(e.anna, c.q); total != c.want {
			t.Errorf("%s: %d, want %d", c.q, total, c.want)
		}
	}
	// In einer Ansicht speicherbar; unbekannter Zeitraum abgewiesen.
	if r, _ := e.createView(t, e.anna, map[string]any{"name": "Dieses Jahr", "filter": map[string]any{"range": "thisYear"}}); r.code != 201 {
		t.Fatalf("view with range: %d %s", r.code, r.body)
	}
	if r, _ := e.createView(t, e.anna, map[string]any{"name": "Kaputt", "filter": map[string]any{"range": "morgen"}}); r.code != 400 {
		t.Fatalf("bad range: %d", r.code)
	}
	if r, _ := e.createView(t, e.anna, map[string]any{"name": "Kaputt2", "filter": map[string]any{"from": "2026-13-01"}}); r.code != 400 {
		t.Fatalf("bad date: %d", r.code)
	}
}

func TestDocBulk(t *testing.T) {
	e, _ := docsEnv(t)
	a := e.personal(e.anna)
	e.inboxes(e.anna)
	shared, _ := e.m.areas.CreateShared(context.Background(), "Haushalt")
	e.do(e.admin, "POST", "/acl", aclReq{Area: shared.ID, PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Read})
	e.upload(e.admin, shared.ID, "", "fremd.pdf", "%PDF-1.4")
	fremdCorr := e.createCorr(e.admin, "Fremd")
	e.do(e.admin, "POST", "/docs/item", map[string]any{"area": shared.ID, "path": "fremd.pdf", "title": "fremd", "correspondentId": fremdCorr.ID})
	// Lesen über den Korrespondenten: Anna sieht das Dokument, ändern darf sie es nicht.
	e.grant("correspondent", fremdCorr.ID, DocGrant{UserID: e.anna.ID, Level: Read})
	e.upload(e.anna, a.ID, personalInboxName, "eins.pdf", "%PDF-1.4 eins")
	e.upload(e.anna, a.ID, personalInboxName, "zwei.pdf", "%PDF-1.4 zwei")
	e.intake()
	tag := e.createTag(e.anna, "Rechnung", false)
	corr := e.createCorr(e.anna, "Stadtwerke")

	_, items := e.docs(e.anna, "")
	ids := map[string]int64{}
	for _, d := range items {
		ids[d.Name] = d.ID
	}
	if ids["eins.pdf"] == 0 || ids["fremd.pdf"] == 0 {
		t.Fatalf("ids: %v", ids)
	}
	bulk := func(body map[string]any) (int, []bulkError) {
		r := e.do(e.anna, "POST", "/docs/bulk", body)
		if r.code != 200 {
			t.Fatalf("bulk %v: %d %s", body["action"], r.code, r.body)
		}
		var out struct {
			Done   int         `json:"done"`
			Errors []bulkError `json:"errors"`
		}
		r.json(t, &out)
		return out.Done, out.Errors
	}
	all := []int64{ids["eins.pdf"], ids["zwei.pdf"], ids["fremd.pdf"], 999999}
	done, errs := bulk(map[string]any{"ids": all, "action": "addTags", "tagIds": []int64{tag.ID}})
	if done != 2 || len(errs) != 2 {
		t.Fatalf("addTags: %d %+v", done, errs)
	}
	codes := map[int64]string{}
	for _, e := range errs {
		codes[e.ID] = e.Error
	}
	if codes[ids["fremd.pdf"]] != "forbidden" || codes[999999] != "not_found" {
		t.Fatalf("error codes: %v", codes)
	}
	if _, d := e.doc(e.anna, a.ID, personalInboxName+"/eins.pdf"); len(d.TagIDs) != 1 || d.TagIDs[0] != tag.ID {
		t.Fatalf("tags after bulk: %+v", d)
	}
	bulk(map[string]any{"ids": []int64{ids["eins.pdf"]}, "action": "removeTags", "tagIds": []int64{tag.ID}})
	bulk(map[string]any{"ids": []int64{ids["eins.pdf"], ids["zwei.pdf"]}, "action": "setCorrespondent", "correspondentId": corr.ID})
	bulk(map[string]any{"ids": []int64{ids["eins.pdf"]}, "action": "setDate", "date": "2026-03-01"})
	if _, d := e.doc(e.anna, a.ID, personalInboxName+"/eins.pdf"); len(d.TagIDs) != 0 || d.CorrespondentID != corr.ID || d.Date != "2026-03-01" {
		t.Fatalf("after bulk edits: %+v", d)
	}
	if r := e.do(e.anna, "POST", "/docs/bulk", map[string]any{"ids": []int64{ids["eins.pdf"]}, "action": "setDate", "date": "2026-02-30"}); r.code != 400 {
		t.Fatalf("invalid date: %d", r.code)
	}
	if r := e.do(e.anna, "POST", "/docs/bulk", map[string]any{"ids": []int64{ids["eins.pdf"]}, "action": "explode"}); r.code != 400 {
		t.Fatalf("unknown action: %d", r.code)
	}

	// Ablegen in einen Zielordner, dann Löschen in den Papierkorb.
	sp := e.storagePath(e.anna, "Ablage", "Ablage/{{ original_name }}")
	done, errs = bulk(map[string]any{"ids": []int64{ids["eins.pdf"], ids["fremd.pdf"]}, "action": "file", "storagePathId": sp})
	if done != 1 || len(errs) != 1 {
		t.Fatalf("file: %d %+v", done, errs)
	}
	if _, d := e.doc(e.anna, a.ID, "Ablage/eins.pdf"); d.Status != "filed" || d.CorrespondentID != corr.ID {
		t.Fatalf("filed: %+v", d)
	}
	done, _ = bulk(map[string]any{"ids": []int64{ids["zwei.pdf"]}, "action": "delete"})
	if done != 1 {
		t.Fatal("delete failed")
	}
	if r, _ := e.doc(e.anna, a.ID, personalInboxName+"/zwei.pdf"); r.code != 404 {
		t.Fatalf("deleted document still there: %d", r.code)
	}
	var trashed int
	e.db.QueryRow("SELECT COUNT(*) FROM trash WHERE area_id = ?", a.ID).Scan(&trashed)
	if trashed != 1 {
		t.Fatalf("trash entries: %d", trashed)
	}
}

func TestRuleModesAndSender(t *testing.T) {
	text := "Ihre Rechnung\nNummer 4711 vom 31.12.2025"
	cases := []struct {
		name   string
		rule   Rule
		sender string
		want   bool
	}{
		{"words old behavior", Rule{Enabled: true, ContentContains: "rechnung, mahnung"}, "", true},
		{"phrase across newline", Rule{Enabled: true, ContentContains: "ihre rechnung nummer", ContentMode: "phrase"}, "", true},
		{"phrase missing", Rule{Enabled: true, ContentContains: "ihre mahnung", ContentMode: "phrase"}, "", false},
		{"regex", Rule{Enabled: true, ContentContains: `nummer \d{4}`, ContentMode: "regex"}, "", true},
		{"regex no hit", Rule{Enabled: true, ContentContains: `^\d+$`, ContentMode: "regex"}, "", false},
		{"filename regex", Rule{Enabled: true, FilenameContains: `^scan_\d+\.pdf$`, FilenameMode: "regex"}, "", true},
		{"sender address", Rule{Enabled: true, SenderIs: "info@stadtwerke.example"}, "info@stadtwerke.example", true},
		{"sender domain", Rule{Enabled: true, SenderIs: "stadtwerke.example"}, "rechnung@mail.stadtwerke.example", true},
		{"sender at-domain", Rule{Enabled: true, SenderIs: "@stadtwerke.example"}, "info@stadtwerke.example", true},
		{"sender other", Rule{Enabled: true, SenderIs: "stadtwerke.example"}, "info@telekom.example", false},
		{"sender without mail", Rule{Enabled: true, SenderIs: "stadtwerke.example"}, "", false},
		{"suffix trick", Rule{Enabled: true, SenderIs: "werke.example"}, "info@stadtwerke.example", false},
		{"all needs sender too", Rule{Enabled: true, Match: "all", ContentContains: "rechnung", SenderIs: "x.example"}, "a@y.example", false},
		{"all with sender", Rule{Enabled: true, Match: "all", ContentContains: "rechnung", SenderIs: "y.example"}, "a@y.example", true},
	}
	for _, c := range cases {
		if got := ruleMatches(c.rule, text, "scan_01.pdf", c.sender); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestRuleRegexValidationAndOldRules(t *testing.T) {
	e, _ := docsEnv(t)
	if r := e.do(e.anna, "POST", "/docs/rules", Rule{Name: "Kaputt", Enabled: true, ContentContains: "(", ContentMode: "regex"}); r.code != 400 ||
		!strings.Contains(string(r.body), "invalid_regex") {
		t.Fatalf("invalid regex: %d %s", r.code, r.body)
	}
	if r := e.do(e.anna, "POST", "/docs/rules", Rule{Name: "Lang", Enabled: true, ContentContains: strings.Repeat("a", 400), ContentMode: "regex"}); r.code != 400 {
		t.Fatalf("too long regex: %d", r.code)
	}
	if r := e.do(e.anna, "POST", "/docs/rules", Rule{Name: "Art", Enabled: true, ContentContains: "x", ContentMode: "magic"}); r.code != 400 {
		t.Fatalf("unknown mode: %d", r.code)
	}
	// Eine Regel ohne Art (alte Oberfläche) gilt als "words".
	r := e.do(e.anna, "POST", "/docs/rules", Rule{Name: "Alt", Enabled: true, ContentContains: "strom"})
	if r.code != 201 {
		t.Fatalf("old style rule: %d %s", r.code, r.body)
	}
	var saved Rule
	r.json(t, &saved)
	if saved.ContentMode != "words" || saved.FilenameMode != "words" {
		t.Fatalf("modes: %+v", saved)
	}
	// Regeltest mit regulärem Ausdruck.
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "brief.pdf", "%PDF-1.4 Kundennummer 123456")
	r = e.do(e.anna, "POST", "/docs/rules/test", map[string]any{"area": a.ID, "path": "brief.pdf",
		"rule": Rule{Name: "t", ContentContains: `kundennummer \d{6}`, ContentMode: "regex"}})
	if r.code != 200 || !strings.Contains(string(r.body), `"matches":true`) {
		t.Fatalf("rule test: %d %s", r.code, r.body)
	}
	if r := e.do(e.anna, "POST", "/docs/rules/test", map[string]any{"area": a.ID, "path": "brief.pdf",
		"rule": Rule{Name: "t", ContentContains: `(`, ContentMode: "regex"}}); r.code != 400 {
		t.Fatalf("rule test with bad regex: %d", r.code)
	}
}

func TestMailSenderReachesDocumentAndRule(t *testing.T) {
	e := newMailEnv(t)
	e.m.ocrPath = ""
	e.m.docText = func(_ context.Context, a Area, p string) (string, bool) { return "Betrag", true }
	corr := e.createCorr(e.anna, "Stadtwerke")
	if r := e.do(e.anna, "POST", "/docs/rules", Rule{Name: "Absender", Enabled: true, SenderIs: "stadtwerke.example",
		CorrespondentID: corr.ID}); r.code != 201 {
		t.Fatalf("rule: %d %s", r.code, r.body)
	}
	e.imap.put(t, "anna@example.org", "imap-geheim", "Consume", testMail(1))
	mb := e.createMailbox(t, nil)
	if n, errText := e.fetch(t, mb.ID); n != 1 || errText != "" {
		t.Fatalf("fetch: %d %q", n, errText)
	}
	e.intake()
	a := e.personal(e.anna)
	_, d := e.doc(e.anna, a.ID, personalInboxName+"/20261129_100000_Rechnung 1.pdf")
	if d.Suggestion.CorrespondentID != corr.ID {
		t.Fatalf("sender rule did not suggest: %+v", d)
	}
	var sender string
	e.db.QueryRow("SELECT sender FROM documents WHERE path LIKE '%Rechnung 1.pdf'").Scan(&sender)
	if sender != "info@stadtwerke.example" {
		t.Fatalf("sender: %q", sender)
	}
	var left int
	e.db.QueryRow("SELECT COUNT(*) FROM doc_origins WHERE path LIKE '%.pdf'").Scan(&left)
	if left != 0 {
		t.Fatalf("origins not cleaned: %d", left)
	}
}

func TestMailAddrAllowed(t *testing.T) {
	cases := []struct {
		ip    string
		port  int
		admin bool
		want  bool
	}{
		{"127.0.0.1", 993, true, false},
		{"::1", 143, true, false},
		{"169.254.169.254", 993, true, false},
		{"0.0.0.0", 993, true, false},
		{"224.0.0.1", 993, true, false},
		{"192.168.1.10", 993, false, true},
		{"192.168.1.10", 143, false, true},
		{"192.168.1.10", 22, false, false},
		{"10.0.0.5", 8080, false, false},
		{"10.0.0.5", 8080, true, true},
		{"fd00::1", 25, false, false},
		{"fd00::1", 993, false, true},
		{"203.0.113.7", 2525, false, true},
		{"2001:db8::1", 4190, false, true},
	}
	for _, c := range cases {
		if got := mailAddrAllowed(net.ParseIP(c.ip), c.port, c.admin); got != c.want {
			t.Errorf("%s:%d admin=%v: %v, want %v", c.ip, c.port, c.admin, got, c.want)
		}
	}
}

func TestMailDialRefusesLoopbackWithUniformMessage(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = dialMail(ctx, mailConn{host: "127.0.0.1", port: port, tls: "tls", admin: true})
	if err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("loopback dial: %v", err)
	}
	if got := mailErrorFor(err, false); got != mailConnectFailed {
		t.Fatalf("message for non-admin: %q", got)
	}
	if got := mailErrorFor(err, true); !strings.Contains(got, "not allowed") {
		t.Fatalf("message for admin: %q", got)
	}
	// Fehler nach dem Verbinden (etwa Anmeldung) bleiben für alle lesbar.
	if got := mailErrorFor(fmt.Errorf("login: bad credentials"), false); got != "login: bad credentials" {
		t.Fatalf("login message: %q", got)
	}
}
