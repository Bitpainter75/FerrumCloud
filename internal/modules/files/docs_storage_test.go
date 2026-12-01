package files

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// TestDocsWithRowsFromBeforeMigration29 legt Dokumente nur mit den Spalten von vor Migration 29
// an (wie sie in einer vorhandenen Datenbank stehen) und fragt Liste und Zahlen ab: die neuen
// Spalten haben Vorgaben bzw. NULL und dürfen die Abfragen nicht brechen.
func TestDocsWithRowsFromBeforeMigration29(t *testing.T) {
	e, _ := docsEnv(t)
	a := e.personal(e.anna)
	e.inboxes(e.anna)
	e.upload(e.anna, a.ID, "Ablage", "alt.pdf", "%PDF-1.4 alt")
	e.upload(e.anna, a.ID, personalInboxName, "neu.pdf", "%PDF-1.4 neu")
	if _, err := e.db.Exec(`INSERT INTO documents(area_id, path, status, ocr_state, added_at, filed_at, title)
		VALUES(?, 'Ablage/alt.pdf', 'filed', 'none', 1, 1, 'Alt')`, a.ID); err != nil {
		t.Fatal(err)
	}
	// Besitzer wie Migration 34 ihn ableitet (persönlicher Bereich); ohne ihn sähe Anna das
	// abgelegte Dokument nach der Zugriffsregel nicht.
	e.db.Exec("UPDATE documents SET owner_id = ? WHERE path = 'Ablage/alt.pdf'", e.anna.ID)
	var inbox int64
	e.db.QueryRow("SELECT id FROM inboxes WHERE area_id = ?", a.ID).Scan(&inbox)
	if _, err := e.db.Exec(`INSERT INTO documents(area_id, path, status, inbox_id, ocr_state, added_at)
		VALUES(?, ?, 'inbox', ?, 'done', 2)`, a.ID, personalInboxName+"/neu.pdf", inbox); err != nil {
		t.Fatal(err)
	}
	if total, _ := e.docs(e.anna, ""); total != 2 {
		t.Fatalf("all documents: %d", total)
	}
	if total, _ := e.docs(e.anna, "status=inbox&limit=5"); total != 1 {
		t.Fatalf("inbox documents: %d", total)
	}
	if total, _ := e.docs(e.anna, fmt.Sprintf("inbox=%d", inbox)); total != 1 {
		t.Fatalf("by inbox: %d", total)
	}
	if r := e.do(e.anna, "GET", "/docs/facets", nil); r.code != 200 {
		t.Fatalf("facets: %d %s", r.code, r.body)
	}
	if r, d := e.doc(e.anna, a.ID, "Ablage/alt.pdf"); r.code != 200 || d.Title != "Alt" || d.PathManaged || d.DuplicateOf != nil {
		t.Fatalf("old document: %d %+v", r.code, d)
	}
}

func TestStorageTemplates(t *testing.T) {
	for _, c := range []struct {
		tpl string
		ok  bool
	}{
		{"Patrick/{{ correspondent }}/{{ created_year }}/{{ title }}", true},
		{"{{correspondent}}/{year}/{title}", true},
		{"{{ CREATED_MONTH_NAME }}/{{tag_list}}/{{owner_username}}/{{original_name}}", true},
		{"{{ unknown }}", false},
		{"{nope}/{{title}}", false},
		{"{{title}", false},
		{"", false},
	} {
		if err := validateTemplate(c.tpl); (err == nil) != c.ok {
			t.Errorf("validateTemplate(%q) = %v", c.tpl, err)
		}
	}
	v := docValues{Correspondent: "Stadt/Werke", Title: "Rechnung", Created: "2026-03-07", Tags: []string{"strom", "Abo"},
		Owner: "anna", OriginalName: "scan"}
	for _, c := range []struct{ tpl, dir, base string }{
		{"Patrick/{{ correspondent }}/{{ created_year }}/{{ title }}", "Patrick/Stadt-Werke/2026", "Rechnung"},
		{"{correspondent}/{year}-{month}/{title}", "Stadt-Werke/2026-03", "Rechnung"},
		{"{{created_month_name}}/{{created_month_name_short}}_{{created_year_short}}/{{tag_list}}", "March/Mar_26", "Abo,strom"},
		{"{{document_type}}/{{ title }}", "none", "Rechnung"},
		{"../{{title}}/./x", "Rechnung", "x"},
		{"{{ original_name }}", "", "scan"},
	} {
		dir, base := renderStoragePath(c.tpl, v)
		if dir != c.dir || base != c.base {
			t.Errorf("renderStoragePath(%q) = %q, %q; want %q, %q", c.tpl, dir, base, c.dir, c.base)
		}
	}
	// Leere Angaben ergeben "none" wie in paperless.
	if dir, base := renderStoragePath("{{correspondent}}/{{title}}", docValues{Created: "2026-01-01"}); dir != "none" || base != "none" {
		t.Errorf("empty values: %q %q", dir, base)
	}
}

// storageEnv legt für anna einen Speicherpfad, einen Korrespondenten und ein Dokument im Eingang an.
func storageEnv(t *testing.T) (*env, Area, StoragePath, Correspondent) {
	e, _ := docsEnv(t)
	a := e.personal(e.anna)
	e.inboxes(e.anna)
	r := e.do(e.anna, "POST", "/docs/storagepaths", storagePathReq{Name: "Rechnungen", Private: true,
		Template: "Patrick/{{ correspondent }}/{{ created_year }}/{{ title }}"})
	if r.code != 201 {
		t.Fatalf("create storage path: %d %s", r.code, r.body)
	}
	var sp StoragePath
	r.json(t, &sp)
	return e, a, sp, e.createCorr(e.anna, "Telekom")
}

func (e *env) fileWith(a Area, p string, req docFileReq) Document {
	e.t.Helper()
	req.Area, req.Path = a.ID, p
	r := e.do(e.anna, "POST", "/docs/file", req)
	if r.code != 200 {
		e.t.Fatalf("file %s: %d %s", p, r.code, r.body)
	}
	var d Document
	r.json(e.t, &d)
	return d
}

func TestStoragePathFilingAndNeverOverwrite(t *testing.T) {
	e, a, sp, corr := storageEnv(t)
	e.upload(e.anna, a.ID, personalInboxName, "scan.pdf", "%PDF-1.4 erste")
	e.upload(e.anna, a.ID, personalInboxName, "scan2.pdf", "%PDF-1.4 zweite")
	e.intake()
	id := sp.ID
	d := e.fileWith(a, personalInboxName+"/scan.pdf", docFileReq{Title: "Mobilfunk", CorrespondentID: corr.ID, Date: "2026-01-15",
		StoragePathID: &id})
	if d.Path != "Patrick/Telekom/2026/Mobilfunk.pdf" || !d.PathManaged || d.StoragePathID != sp.ID || d.Status != "filed" {
		t.Fatalf("filed: %+v", d)
	}
	// Gleicher Name, anderer Inhalt: nie überschreiben, hochzählen.
	d2 := e.fileWith(a, personalInboxName+"/scan2.pdf", docFileReq{Title: "Mobilfunk", CorrespondentID: corr.ID, Date: "2026-02-15",
		StoragePathID: &id})
	if d2.Path != "Patrick/Telekom/2026/Mobilfunk (2).pdf" {
		t.Fatalf("second: %+v", d2)
	}
	data, _ := os.ReadFile(filepath.Join(e.m.areas.AbsRoot(a), "Patrick/Telekom/2026/Mobilfunk.pdf"))
	if string(data) != "%PDF-1.4 erste" {
		t.Fatalf("first file overwritten: %q", data)
	}
	// Nachziehen ohne Änderung lässt "Mobilfunk (2)" stehen, statt weiterzuwandern.
	v, _ := e.m.access.ViewerFor(context.Background(), e.anna)
	if moved, _, p, err := e.m.refileDoc(context.Background(), v, d2.ID); err != nil || moved || p != d2.Path {
		t.Fatalf("refile unchanged: %v %v %q", moved, err, p)
	}
	// Ohne Speicherpfad wird nicht abgelegt (auch nicht ausdrücklich mit 0 und Zielordner).
	e.upload(e.anna, a.ID, personalInboxName, "brief.pdf", "%PDF-1.4 brief")
	e.intake()
	zero := int64(0)
	if r := e.do(e.anna, "POST", "/docs/file", docFileReq{Area: a.ID, Path: personalInboxName + "/brief.pdf", Title: "Brief", TargetPath: "Post", StoragePathID: &zero}); r.code != 400 || !strings.Contains(string(r.body), "storage_path_required") {
		t.Fatalf("filing without storage path: %d %s", r.code, r.body)
	}
	// Fremde Speicherpfade gibt es nicht.
	if r := e.do(e.ben, "PUT", fmt.Sprintf("/docs/storagepaths/%d", sp.ID), storagePathReq{Name: "x", Template: "{{title}}"}); r.code != 404 {
		t.Fatalf("ben changes anna's storage path: %d", r.code)
	}
}

func TestStoragePathPrecedenceAndRefile(t *testing.T) {
	e, a, sp, corr := storageEnv(t)
	ctx := context.Background()
	// Vorgabe am Korrespondenten: braucht einen Administrator; der Speicherpfad muss für ihn
	// sichtbar sein, also gemeinsam.
	r := e.do(e.admin, "POST", "/docs/storagepaths", storagePathReq{Name: "Firma", Template: "Firmen/{{correspondent}}/{{title}}"})
	if r.code != 201 {
		t.Fatalf("shared storage path: %d %s", r.code, r.body)
	}
	var shared StoragePath
	r.json(t, &shared)
	if r := e.do(e.admin, "POST", fmt.Sprintf("/docs/correspondents/%d", corr.ID), correspondentReq{StoragePathID: &shared.ID}); r.code != 200 {
		t.Fatalf("correspondent storage path: %d %s", r.code, r.body)
	}
	e.upload(e.anna, a.ID, personalInboxName, "a.pdf", "%PDF a")
	e.intake()
	d := e.fileWith(a, personalInboxName+"/a.pdf", docFileReq{Title: "Vertrag", CorrespondentID: corr.ID})
	if d.Path != "Firmen/Telekom/Vertrag.pdf" || !d.PathManaged {
		t.Fatalf("correspondent default: %+v", d)
	}
	// Dokument vor Korrespondent.
	r = e.do(e.anna, "POST", "/docs/item", docMetaReq{Area: a.ID, Path: d.Path, StoragePathID: &sp.ID, Date: strPtr("2025-05-01")})
	if r.code != 200 {
		t.Fatalf("set storage path: %d %s", r.code, r.body)
	}
	r.json(t, &d)
	if d.Path != "Patrick/Telekom/2025/Vertrag.pdf" {
		t.Fatalf("document storage path: %+v", d)
	}
	// Recht für ben auf die Datei zieht mit.
	if r := e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: d.Path, PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read}); r.code != 200 {
		t.Fatalf("grant: %d %s", r.code, r.body)
	}
	// Titel ändern: zieht nach.
	r = e.do(e.anna, "POST", "/docs/item", docMetaReq{Area: a.ID, Path: d.Path, Title: strPtr("Vertrag neu")})
	r.json(t, &d)
	if d.Path != "Patrick/Telekom/2025/Vertrag neu.pdf" {
		t.Fatalf("after title: %+v", d)
	}
	if r := e.do(e.ben, "GET", fmt.Sprintf("/file?area=%d&path=%s", a.ID, url.QueryEscape(d.Path)), nil); r.code != 200 {
		t.Fatalf("ben lost his right after refile: %d", r.code)
	}
	// Massenbearbeitung: anderer Korrespondent.
	other := e.createCorr(e.anna, "Vodafone")
	r = e.do(e.anna, "POST", "/docs/bulk", docBulkReq{IDs: []int64{d.ID}, Action: "setCorrespondent", CorrespondentID: other.ID})
	if r.code != 200 {
		t.Fatalf("bulk: %d %s", r.code, r.body)
	}
	_, d = e.doc(e.anna, a.ID, "Patrick/Vodafone/2025/Vertrag neu.pdf")
	if d.ID == 0 {
		t.Fatal("bulk did not refile")
	}
	// Vorlage ändern: Nachziehen im Hintergrund, mit Vorschau.
	r = e.do(e.anna, "GET", fmt.Sprintf("/docs/storagepaths/%d/affected?template=%s", sp.ID, "Archiv%2F%7B%7Btitle%7D%7D"), nil)
	var aff Affected
	r.json(t, &aff)
	if aff.Count != 1 || aff.Examples[0].To != "Archiv/Vertrag neu.pdf" {
		t.Fatalf("affected: %d %s", r.code, r.body)
	}
	if r := e.do(e.anna, "PUT", fmt.Sprintf("/docs/storagepaths/%d", sp.ID), storagePathReq{Name: sp.Name, Private: true, Template: "Archiv/{{title}}"}); r.code != 200 {
		t.Fatalf("update storage path: %d %s", r.code, r.body)
	}
	e.m.refileWG.Wait()
	if _, d = e.doc(e.anna, a.ID, "Archiv/Vertrag neu.pdf"); d.ID == 0 {
		t.Fatal("template change did not refile")
	}
	// Von Hand verschoben: bleibt, wo es ist.
	if r := e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"Archiv/Vertrag neu.pdf"}, ToArea: a.ID, ToPath: "Patrick"}); r.code != 200 || !strings.Contains(string(r.body), `"done":1`) {
		t.Fatalf("move: %d %s", r.code, r.body)
	}
	r = e.do(e.anna, "POST", "/docs/item", docMetaReq{Area: a.ID, Path: "Patrick/Vertrag neu.pdf", Title: strPtr("Anders")})
	r.json(t, &d)
	// Von Hand verschoben: kein Nachziehen nach der Vorlage, aber der neue Titel benennt die Datei
	// im selben Ordner um.
	if d.Path != "Patrick/Anders.pdf" || d.PathManaged || d.Title != "Anders" {
		t.Fatalf("manually moved document moved again: %+v", d)
	}
	// Ohne Schreibrecht zieht nichts nach.
	e.db.Exec("UPDATE documents SET path_managed = 1 WHERE id = ?", d.ID)
	vb, _ := e.m.access.ViewerFor(ctx, e.ben)
	if _, _, _, err := e.m.refileDoc(ctx, vb, d.ID); err == nil || errorCode(err) != "refile_forbidden" {
		t.Fatalf("ben refiles: %v", err)
	}
}

func TestCorrespondentRenameRefiles(t *testing.T) {
	e, _ := docsEnv(t)
	a := e.personal(e.admin)
	e.inboxes(e.admin)
	r := e.do(e.admin, "POST", "/docs/storagepaths", storagePathReq{Name: "K", Template: "{{correspondent}}/{{title}}"})
	var sp StoragePath
	r.json(t, &sp)
	corr := e.createCorr(e.admin, "Alt GmbH")
	e.upload(e.admin, a.ID, personalInboxName, "x.pdf", "%PDF x")
	e.intake()
	r = e.do(e.admin, "POST", "/docs/file", docFileReq{Area: a.ID, Path: personalInboxName + "/x.pdf", Title: "Brief",
		CorrespondentID: corr.ID, StoragePathID: &sp.ID})
	if r.code != 200 {
		t.Fatalf("file: %d %s", r.code, r.body)
	}
	r = e.do(e.admin, "GET", fmt.Sprintf("/docs/correspondents/%d/affected?name=Neu+AG", corr.ID), nil)
	var aff Affected
	r.json(t, &aff)
	if aff.Count != 1 {
		t.Fatalf("affected by rename: %s", r.body)
	}
	e.do(e.admin, "POST", fmt.Sprintf("/docs/correspondents/%d", corr.ID), correspondentReq{Name: "Neu AG"})
	e.m.refileWG.Wait()
	if _, d := e.doc(e.admin, a.ID, "Neu AG/Brief.pdf"); d.ID == 0 {
		t.Fatal("rename did not refile")
	}
}

func TestDuplicates(t *testing.T) {
	e, _ := docsEnv(t)
	a := e.personal(e.anna)
	b := e.personal(e.ben)
	e.inboxes(e.anna)
	e.inboxes(e.ben)
	e.upload(e.anna, a.ID, personalInboxName, "eins.pdf", "%PDF gleicher Inhalt")
	e.intake()
	e.upload(e.anna, a.ID, personalInboxName, "zwei.pdf", "%PDF gleicher Inhalt")
	e.upload(e.anna, a.ID, personalInboxName, "drei.pdf", "%PDF anderer Inhalt")
	e.upload(e.ben, b.ID, personalInboxName, "fremd.pdf", "%PDF gleicher Inhalt")
	e.intake()
	_, first := e.doc(e.anna, a.ID, personalInboxName+"/eins.pdf")
	_, dup := e.doc(e.anna, a.ID, personalInboxName+"/zwei.pdf")
	if dup.DuplicateOf == nil || dup.DuplicateOf.ID != first.ID {
		t.Fatalf("duplicate not detected: %+v", dup)
	}
	if _, other := e.doc(e.anna, a.ID, personalInboxName+"/drei.pdf"); other.DuplicateOf != nil {
		t.Fatalf("different content marked: %+v", other)
	}
	// Ben erfährt nichts über Annas Datei.
	if _, fremd := e.doc(e.ben, b.ID, personalInboxName+"/fremd.pdf"); fremd.DuplicateOf != nil {
		t.Fatalf("ben learns about anna's file: %+v", fremd)
	}
	if total, _ := e.docs(e.anna, "duplicates=1"); total != 1 {
		t.Fatalf("duplicates filter: %d", total)
	}
}

// storagePath legt einen privaten Speicherpfad an und gibt seine Nummer zurück.
func (e *env) storagePath(u auth.User, name, template string) int64 {
	e.t.Helper()
	r := e.do(u, "POST", "/docs/storagepaths", storagePathReq{Name: name, Private: true, Template: template})
	if r.code != 201 {
		e.t.Fatalf("create storage path: %d %s", r.code, r.body)
	}
	var sp StoragePath
	r.json(e.t, &sp)
	return sp.ID
}

// TestTitleRenamesFile: ein geänderter Titel benennt die Datei im selben Ordner um, belegte Namen
// zählen hoch; bestimmt eine Vorlage den Ort, gilt sie.
func TestTitleRenamesFile(t *testing.T) {
	e, _ := docsEnv(t)
	a := e.personal(e.anna)
	e.inboxes(e.anna)
	e.upload(e.anna, a.ID, "Ablage", "scan.pdf", "%PDF-1.4 eins")
	e.upload(e.anna, a.ID, "Ablage", "Rechnung.pdf", "%PDF-1.4 schon da")
	title := func(p, ti string) Document {
		t.Helper()
		r := e.do(e.anna, "POST", "/docs/item", docMetaReq{Area: a.ID, Path: p, Title: &ti})
		if r.code != 200 {
			t.Fatalf("set title: %d %s", r.code, r.body)
		}
		var d Document
		r.json(t, &d)
		return d
	}
	d := title("Ablage/scan.pdf", "Rechnung")
	if d.Path != "Ablage/Rechnung (2).pdf" || d.PathManaged {
		t.Fatalf("renamed: %+v", d)
	}
	if _, err := os.Stat(filepath.Join(e.m.areas.AbsRoot(a), "Ablage", "Rechnung.pdf")); err != nil {
		t.Fatal("other file touched")
	}
	// Gleicher Titel noch einmal: der eigene Name zählt als frei, nichts wandert.
	if d = title(d.Path, "Rechnung"); d.Path != "Ablage/Rechnung (2).pdf" {
		t.Fatalf("unchanged: %+v", d)
	}
	d = title(d.Path, "Strom/Gas 2026")
	if d.Path != "Ablage/Strom-Gas 2026.pdf" {
		t.Fatalf("slash in title: %+v", d)
	}
	// Mit Vorlage bestimmt sie den Namen.
	sp := e.storagePath(e.anna, "Datiert", "Akten/{{ title }} {{ created_year }}")
	e.upload(e.anna, a.ID, personalInboxName, "brief.pdf", "%PDF-1.4 brief")
	e.intake()
	f := e.do(e.anna, "POST", "/docs/file", docFileReq{Area: a.ID, Path: personalInboxName + "/brief.pdf", Title: "Brief", Date: "2026-03-01", StoragePathID: &sp})
	if f.code != 200 {
		t.Fatalf("file: %d %s", f.code, f.body)
	}
	if d = title("Akten/Brief 2026.pdf", "Mahnung"); d.Path != "Akten/Mahnung 2026.pdf" || !d.PathManaged {
		t.Fatalf("managed rename: %+v", d)
	}
}

// TestSoleStoragePathIsDefault: gibt es für das Konto genau einen Speicherpfad, gilt er beim
// Ablegen ohne Angabe; private anderer Konten zählen nicht mit, bei zweien bleibt die Wahl Pflicht.
func TestSoleStoragePathIsDefault(t *testing.T) {
	e, _ := docsEnv(t)
	a := e.personal(e.anna)
	e.inboxes(e.anna)
	file := func(name string) resp {
		t.Helper()
		e.upload(e.anna, a.ID, personalInboxName, name, "%PDF-1.4 "+name)
		e.intake()
		return e.do(e.anna, "POST", "/docs/file", docFileReq{Area: a.ID, Path: personalInboxName + "/" + name, Title: baseTitle(name)})
	}
	// Ohne Speicherpfad: Pflicht wie bisher.
	if r := file("null.pdf"); r.code != 400 || !strings.Contains(string(r.body), "storage_path_required") {
		t.Fatalf("no storage path: %d %s", r.code, r.body)
	}
	// Privater Speicherpfad von ben zählt für anna nicht.
	e.storagePath(e.ben, "Bens", "Ben/{{ title }}")
	if r := file("fremd.pdf"); r.code != 400 || !strings.Contains(string(r.body), "storage_path_required") {
		t.Fatalf("foreign storage path counted: %d %s", r.code, r.body)
	}
	// Genau einer: er gilt und wird am Dokument hinterlegt.
	sp := e.storagePath(e.anna, "Alles", "Archiv/{{ title }}")
	r := file("eins.pdf")
	if r.code != 200 {
		t.Fatalf("sole storage path: %d %s", r.code, r.body)
	}
	var d Document
	r.json(t, &d)
	if d.Path != "Archiv/eins.pdf" || d.StoragePathID != sp || d.Status != "filed" {
		t.Fatalf("filed: %+v", d)
	}
	// Ausdrücklich 0 bleibt "keiner".
	zero := int64(0)
	e.upload(e.anna, a.ID, personalInboxName, "zero.pdf", "%PDF-1.4 zero")
	e.intake()
	if r := e.do(e.anna, "POST", "/docs/file", docFileReq{Area: a.ID, Path: personalInboxName + "/zero.pdf", Title: "zero", StoragePathID: &zero}); r.code != 400 {
		t.Fatalf("explicit zero: %d %s", r.code, r.body)
	}
	// Massenbearbeitung nutzt ihn ebenso.
	var zid int64
	e.db.QueryRow("SELECT id FROM documents WHERE path = ?", personalInboxName+"/zero.pdf").Scan(&zid)
	br := e.do(e.anna, "POST", "/docs/bulk", docBulkReq{IDs: []int64{zid}, Action: "file"})
	if br.code != 200 || !strings.Contains(string(br.body), `"done":1`) {
		t.Fatalf("bulk with sole storage path: %d %s", br.code, br.body)
	}
	// Zwei: wieder Pflicht.
	e.storagePath(e.anna, "Zweiter", "Zwei/{{ title }}")
	if r := file("zwei.pdf"); r.code != 400 || !strings.Contains(string(r.body), "storage_path_required") {
		t.Fatalf("two storage paths: %d %s", r.code, r.body)
	}
}

// TestStoragePathPreviewTarget: die Vorschau vor dem Ablegen rechnet mit ungespeicherten
// Angaben wie fileDoc, nennt Bereich und belegte Namen und ändert nichts.
func TestStoragePathPreviewTarget(t *testing.T) {
	e, a, sp, corr := storageEnv(t)
	e.upload(e.anna, a.ID, personalInboxName, "scan.pdf", "%PDF-1.4 erste")
	e.upload(e.anna, a.ID, personalInboxName, "scan2.pdf", "%PDF-1.4 zweite")
	e.intake()
	id := sp.ID
	e.fileWith(a, personalInboxName+"/scan.pdf", docFileReq{Title: "Mobilfunk", CorrespondentID: corr.ID, Date: "2026-01-15", StoragePathID: &id})
	_, d := e.doc(e.anna, a.ID, personalInboxName+"/scan2.pdf")
	preview := func(u auth.User, body map[string]any) (resp, storagePreviewResp) {
		t.Helper()
		r := e.do(u, "POST", "/docs/storagepaths/preview", body)
		var out storagePreviewResp
		if r.code == 200 {
			r.json(t, &out)
		}
		return r, out
	}
	// Gleicher Name: "(2)" und taken.
	r, p := preview(e.anna, map[string]any{"docId": d.ID, "storagePathId": sp.ID, "title": "Mobilfunk",
		"correspondentId": corr.ID, "date": "2026-02-01"})
	if r.code != 200 || p.Path != "Patrick/Telekom/2026/Mobilfunk (2).pdf" || !p.Taken || p.AreaID != a.ID || p.Area == "" ||
		p.StoragePathID != sp.ID || p.StoragePathName != "Rechnungen" {
		t.Fatalf("taken: %d %s %+v", r.code, r.body, p)
	}
	// Andere Angaben, über Bereich und Pfad statt Nummer: frei.
	r, p = preview(e.anna, map[string]any{"area": a.ID, "path": personalInboxName + "/scan2.pdf", "storagePathId": sp.ID,
		"title": "Festnetz", "correspondentId": 0, "date": "2025-12-24"})
	if r.code != 200 || p.Path != "Patrick/none/2025/Festnetz.pdf" || p.Taken {
		t.Fatalf("free: %d %s %+v", r.code, r.body, p)
	}
	// Schlagworte und Dokumententyp: nur gemeinsame Schlagworte im Pfad.
	shared := e.createTag(e.anna, "Strom", false)
	private := e.createTag(e.anna, "Geheim", true)
	typ := e.createDocType(e.admin, "Rechnung")
	sp2 := e.storagePath(e.anna, "Mit Tags", "T/{{ document_type }}/{{ tag_list }}/{{ title }}")
	r, p = preview(e.anna, map[string]any{"docId": d.ID, "storagePathId": sp2, "title": "X",
		"tagIds": []int64{shared.ID, private.ID}, "docTypeId": typ.ID})
	if r.code != 200 || p.Path != "T/Rechnung/Strom/X.pdf" {
		t.Fatalf("tags: %d %s %+v", r.code, r.body, p)
	}
	// Ohne Angabe: der Speicherpfad am Korrespondenten gilt (Folge wie beim Ablegen).
	e.db.Exec("UPDATE correspondents SET storage_path_id = ? WHERE id = ?", sp.ID, corr.ID)
	r, p = preview(e.anna, map[string]any{"docId": d.ID, "title": "Auto", "correspondentId": corr.ID, "date": "2026-05-05"})
	if r.code != 200 || p.Path != "Patrick/Telekom/2026/Auto.pdf" || p.StoragePathID != sp.ID {
		t.Fatalf("auto: %d %s %+v", r.code, r.body, p)
	}
	// Ohne Speicherpfad (zwei vorhanden, keiner gewählt oder geerbt): kein Pfad.
	r, p = preview(e.anna, map[string]any{"docId": d.ID, "title": "Leer", "correspondentId": 0})
	if r.code != 200 || p.Path != "" || p.StoragePathID != 0 {
		t.Fatalf("none: %d %s %+v", r.code, r.body, p)
	}
	// Fremder privater Speicherpfad: 404; fremdes Dokument: 404.
	bens := e.storagePath(e.ben, "Bens", "Ben/{{ title }}")
	if r, _ := preview(e.anna, map[string]any{"docId": d.ID, "storagePathId": bens}); r.code != 404 {
		t.Fatalf("foreign storage path: %d %s", r.code, r.body)
	}
	if r, _ := preview(e.ben, map[string]any{"docId": d.ID, "storagePathId": bens}); r.code != 404 {
		t.Fatalf("foreign document: %d %s", r.code, r.body)
	}
	// Nichts geändert: das Dokument liegt weiter im Eingang mit den alten Angaben.
	_, after := e.doc(e.anna, a.ID, personalInboxName+"/scan2.pdf")
	if after.Status != "inbox" || after.Title != d.Title || after.StoragePathID != 0 || len(after.TagIDs) != 0 {
		t.Fatalf("changed: %+v", after)
	}
	// Vorlage wie bisher.
	if r, p := preview(e.anna, map[string]any{"template": "{{ title }}"}); r.code != 200 || p.Path != "Rechnung 2026-11.pdf" {
		t.Fatalf("template: %d %s", r.code, r.body)
	}
}

// TestStoragePathTogglePrivate: Administratoren schalten eigene Speicherpfade zwischen privat und
// gemeinsam um; zu privat nur, solange niemand sonst ihn nutzt.
func TestStoragePathTogglePrivate(t *testing.T) {
	e, _ := docsEnv(t)
	put := func(u auth.User, id int64, body map[string]any) resp {
		t.Helper()
		return e.do(u, "PUT", fmt.Sprintf("/docs/storagepaths/%d", id), body)
	}
	body := func(name string, private bool) map[string]any {
		return map[string]any{"name": name, "template": "Archiv/{{ title }}", "private": private}
	}
	// Privat zu gemeinsam: gehört danach niemandem, alle sehen ihn.
	id := e.storagePath(e.admin, "Archiv", "Archiv/{{ title }}")
	r := put(e.admin, id, body("Archiv", false))
	if r.code != 200 {
		t.Fatalf("to shared: %d %s", r.code, r.body)
	}
	var sp StoragePath
	r.json(t, &sp)
	if sp.Private || !e.m.storagePathVisible(context.Background(), e.anna.ID, id) {
		t.Fatalf("not shared: %+v", sp)
	}
	// Fehlt private, bleibt es (auch bei gemeinsamen).
	if r := put(e.admin, id, map[string]any{"name": "Archiv", "template": "Archiv/{{ title }}"}); r.code != 200 || strings.Contains(string(r.body), `"private":true`) {
		t.Fatalf("missing private changed it: %d %s", r.code, r.body)
	}
	// Andere Konten schalten nicht um, auch nicht ihre eigenen.
	annas := e.storagePath(e.anna, "Annas", "Anna/{{ title }}")
	if r := put(e.anna, annas, body("Annas", false)); r.code != 403 {
		t.Fatalf("anna made hers shared: %d %s", r.code, r.body)
	}
	if r := put(e.anna, annas, body("Annas", true)); r.code != 200 {
		t.Fatalf("anna unchanged private: %d %s", r.code, r.body)
	}
	// Gemeinsam zu privat: ein Korrespondent nutzt ihn, also 409 mit Zahlen.
	corr := e.createCorr(e.admin, "Stadtwerke")
	if r := e.do(e.admin, "POST", fmt.Sprintf("/docs/correspondents/%d", corr.ID), correspondentReq{StoragePathID: &id}); r.code != 200 {
		t.Fatalf("correspondent: %d %s", r.code, r.body)
	}
	r = put(e.admin, id, body("Archiv", true))
	if r.code != 409 || r.errCode() != "storage_path_in_use" || !strings.Contains(string(r.body), `"correspondents":1`) {
		t.Fatalf("in use: %d %s", r.code, r.body)
	}
	// Ebenso ein Recht.
	zero := int64(0)
	e.do(e.admin, "POST", fmt.Sprintf("/docs/correspondents/%d", corr.ID), correspondentReq{StoragePathID: &zero})
	if r := e.do(e.admin, "PUT", fmt.Sprintf("/docs/grants?kind=storage_path&id=%d", id), map[string]any{"grants": []DocGrant{{UserID: e.anna.ID, Level: Read}}}); r.code != 200 {
		t.Fatalf("grant: %d %s", r.code, r.body)
	}
	if r := put(e.admin, id, body("Archiv", true)); r.code != 409 || !strings.Contains(string(r.body), `"grants":1`) {
		t.Fatalf("grant in use: %d %s", r.code, r.body)
	}
	e.do(e.admin, "PUT", fmt.Sprintf("/docs/grants?kind=storage_path&id=%d", id), map[string]any{"grants": []DocGrant{}})
	// Ein Dokument eines anderen Kontos (in annas Bereich).
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "x.pdf", "%PDF x")
	e.db.Exec("INSERT INTO documents(area_id, path, status, storage_path_id, added_at) VALUES(?, 'x.pdf', 'filed', ?, 0)", a.ID, id)
	if r := put(e.admin, id, body("Archiv", true)); r.code != 409 || !strings.Contains(string(r.body), `"documents":1`) {
		t.Fatalf("document in use: %d %s", r.code, r.body)
	}
	e.db.Exec("DELETE FROM documents WHERE storage_path_id = ?", id)
	// Niemand nutzt ihn mehr: privat für den Administrator.
	r = put(e.admin, id, body("Archiv", true))
	if r.code != 200 {
		t.Fatalf("to private: %d %s", r.code, r.body)
	}
	r.json(t, &sp)
	if !sp.Private || e.m.storagePathVisible(context.Background(), e.anna.ID, id) {
		t.Fatalf("not private: %+v", sp)
	}
	// Namenskonflikt beim Umschalten: gemeinsamer gleichen Namens.
	e.sharedStoragePath("archiv", "X/{{ title }}", 0)
	if r := put(e.admin, id, body("Archiv", false)); r.code != 409 || r.errCode() != "storage_path_name_taken" {
		t.Fatalf("name taken: %d %s", r.code, r.body)
	}
	// Fremde private sieht der Administrator nicht.
	if r := put(e.admin, annas, body("Annas", false)); r.code != 404 {
		t.Fatalf("admin changed annas: %d %s", r.code, r.body)
	}
}
