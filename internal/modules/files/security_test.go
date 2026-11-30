package files

// Regressionstests zu den Befunden der Sicherheitsprüfung. Jeder Test hält einen belegten
// Angriffs- oder Fehlerweg fest, damit er nicht zurückkommt.

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// H1: SQLite vergibt die Nummer eines gelöschten Kontos neu; dessen Ordner bleibt liegen. Das
// neue Konto darf die alten Dateien nicht bekommen.
func TestDeletedAccountFilesAreNotHandedOn(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	b := e.personal(e.ben)
	e.upload(e.ben, b.ID, "", "bens-geheimnis.txt", "geheim")
	if err := e.users.Delete(ctx, e.ben.ID); err != nil {
		t.Fatal(err)
	}
	carl, err := e.users.Create(ctx, "carl", "kennwort-1234", false)
	if err != nil {
		t.Fatal(err)
	}
	if carl.ID != e.ben.ID {
		t.Skipf("SQLite gave a new id (%d instead of %d); scenario not reproducible", carl.ID, e.ben.ID)
	}
	c := e.personal(carl)
	if r, entries := e.list(carl, c.ID, ""); r.code != 200 || len(entries) != 0 {
		t.Fatalf("carl sees %d entries (%s), code %d", len(entries), names(entries), r.code)
	}
	if _, err := os.Stat(filepath.Join(e.m.areas.AbsRoot(b), "bens-geheimnis.txt")); err != nil {
		t.Fatalf("old folder should stay untouched on disk: %v", err)
	}
}

// symlinkEnv baut den Fall aus dem Bericht: Anna hat Fotos und Privat, in Fotos liegt der
// Symlink "up -> ..", Ben darf nur in Fotos schreiben.
func symlinkEnv(t *testing.T) (*env, Area) {
	t.Helper()
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Fotos", "bild.txt", "bild")
	e.upload(e.anna, a.ID, "Privat", "geheim.txt", "geheim")
	if err := os.Symlink("..", filepath.Join(e.m.areas.AbsRoot(a), "Fotos", "up")); err != nil {
		t.Skip("symlinks not supported:", err)
	}
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Fotos", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Write})
	return e, a
}

// H2: Einem Symlink innerhalb des Bereichs folgt os.Root. Mit einem Recht auf Fotos darf Ben
// darüber weder an Privat noch an den internen Ordner kommen.
func TestSymlinkInsideAreaSignedIn(t *testing.T) {
	e, a := symlinkEnv(t)
	q := func(p string) string { return url.Values{"area": {fmt.Sprint(a.ID)}, "path": {p}}.Encode() }

	for _, p := range []string{"Fotos/up", "Fotos/up/Privat", "Fotos/up/.ferrumnix"} {
		if r := e.do(e.ben, "GET", "/list?"+q(p), nil); r.code == 200 {
			t.Errorf("list %s: %d %s", p, r.code, r.body)
		}
	}
	if r := e.do(e.ben, "GET", "/file?"+q("Fotos/up/Privat/geheim.txt"), nil); r.code == 200 || strings.Contains(string(r.body), "geheim") {
		t.Fatalf("read through symlink: %d %q", r.code, r.body)
	}
	if r, _ := e.getText(e.ben, a.ID, "Fotos/up/Privat/geheim.txt"); r.code == 200 {
		t.Fatalf("text through symlink: %d", r.code)
	}
	if r := e.putText(e.ben, a.ID, "Fotos/up/Privat/geheim.txt", "", "überschrieben", true); r.code == 200 {
		t.Fatalf("write through symlink: %d", r.code)
	}
	r := e.do(e.ben, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"Fotos/up/Privat/geheim.txt"}})
	var res struct {
		Done int `json:"done"`
	}
	r.json(t, &res)
	if res.Done != 0 {
		t.Fatalf("delete through symlink: %s", r.body)
	}
	if e.readDisk(a, "Privat/geheim.txt") != "geheim" {
		t.Fatal("file behind the symlink was changed")
	}
	r = e.do(e.ben, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"Fotos/up/Privat"}, ToArea: a.ID, ToPath: "Fotos"})
	r.json(t, &res)
	if res.Done != 0 {
		t.Fatalf("move through symlink: %s", r.body)
	}
	if r := e.upload(e.ben, a.ID, "Fotos", "up/neu.txt", "x"); r.code == 201 {
		t.Fatalf("upload through symlink: %d", r.code)
	}
	if _, err := os.Stat(filepath.Join(e.m.areas.AbsRoot(a), "neu.txt")); err == nil {
		t.Fatal("upload landed outside Fotos")
	}
	// Auch die Besitzerin kann über den Symlink weder Rechte setzen noch teilen.
	if r := e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Fotos/up/Privat", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read}); r.code == 200 {
		t.Fatalf("acl through symlink: %d", r.code)
	}
	if r := e.do(e.anna, "POST", "/shares", shareCreateReq{Area: a.ID, Path: "Fotos/up/Privat"}); r.code == 201 {
		t.Fatalf("share through symlink: %d", r.code)
	}
}

// H2, öffentlich: über eine Freigabe von Fotos ohne Konto an Wurzel, Papierkorb und Privat.
func TestSymlinkInsideAreaPublic(t *testing.T) {
	e, a := symlinkEnv(t)
	s := e.createShare(t, shareCreateReq{Area: a.ID, Path: "Fotos", AllowDownload: true})
	c := &pubClient{e: e, ip: "1.2.3.4"}
	base := "/s/" + s.Token
	for _, p := range []string{"up", "up/Privat", "up/.ferrumnix", "up/.ferrumnix/trash"} {
		if r := c.do("GET", base+"/list?path="+url.QueryEscape(p), nil); r.code == 200 {
			t.Errorf("public list %s: %d %s", p, r.code, r.body)
		}
	}
	if r := c.do("GET", base+"/file?path="+url.QueryEscape("up/Privat/geheim.txt"), nil); r.code == 200 || strings.Contains(string(r.body), "geheim") {
		t.Fatalf("public read through symlink: %d %q", r.code, r.body)
	}
	if r := c.do("GET", base+"/zip?path=up", nil); r.code == 200 {
		t.Fatalf("public zip through symlink: %d", r.code)
	}
	// Der geteilte Ordner selbst funktioniert weiter, ohne den Symlink zu zeigen.
	r := c.do("GET", base+"/list?path=", nil)
	if r.code != 200 || strings.Contains(string(r.body), `"up"`) {
		t.Fatalf("share root: %d %s", r.code, r.body)
	}
}

// M1: Versionen hängen am Papierkorbeintrag, nicht am Pfad.
func TestVersionsBelongToTrashEntry(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	ctx := context.Background()

	// Tagebuch.md mit einer Version, die den geheimen Eintrag enthält.
	e.putText(e.anna, a.ID, "Tagebuch.md", "", "geheimer eintrag", true)
	_, cur := e.getText(e.anna, a.ID, "Tagebuch.md")
	e.putText(e.anna, a.ID, "Tagebuch.md", cur["etag"].(string), "harmlos", false)
	old := e.versions(e.anna, a.ID, "Tagebuch.md")
	if len(old) != 1 {
		t.Fatalf("setup: %d versions", len(old))
	}
	e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"Tagebuch.md"}})

	// Szenario 1: neue Datei gleichen Namens, Ben darf sie lesen, sieht aber nichts Altes.
	e.putText(e.anna, a.ID, "Tagebuch.md", "", "neu", true)
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Tagebuch.md", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	if v := e.versions(e.ben, a.ID, "Tagebuch.md"); len(v) != 0 {
		t.Fatalf("ben sees %d old versions", len(v))
	}
	if r := e.do(e.ben, "GET", fmt.Sprintf("/versions/%d", old[0].ID), nil); r.code != 404 || strings.Contains(string(r.body), "geheimer") {
		t.Fatalf("ben reads old version: %d %s", r.code, r.body)
	}

	// Szenario 2: Leeren des Papierkorbs lässt die Versionen der neuen Datei in Ruhe.
	_, cur = e.getText(e.anna, a.ID, "Tagebuch.md")
	e.putText(e.anna, a.ID, "Tagebuch.md", cur["etag"].(string), "neu 2", false)
	if n := len(e.versions(e.anna, a.ID, "Tagebuch.md")); n != 1 {
		t.Fatalf("new file has %d versions", n)
	}
	if _, err := e.m.purgeTrash(ctx, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if n := len(e.versions(e.anna, a.ID, "Tagebuch.md")); n != 1 {
		t.Fatalf("purge took the versions of the new file: %d left", n)
	}
	var n int
	e.db.QueryRow("SELECT COUNT(*) FROM file_versions WHERE content = ?", "geheimer eintrag").Scan(&n)
	if n != 0 {
		t.Fatal("versions of the purged file are still stored")
	}

	// Szenario 3: wiederhergestellt unter "Tagebuch (2).md", die Versionen gehen mit.
	e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"Tagebuch.md"}})
	e.putText(e.anna, a.ID, "Tagebuch.md", "", "dritte", true)
	var items []trashItem
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", a.ID), nil).json(t, &items)
	if len(items) != 1 {
		t.Fatalf("trash: %+v", items)
	}
	r := e.do(e.anna, "POST", fmt.Sprintf("/trash/%d/restore", items[0].ID), nil)
	var restored map[string]string
	r.json(t, &restored)
	if restored["path"] != "Tagebuch (2).md" {
		t.Fatalf("restored to %q", restored["path"])
	}
	if v := e.versions(e.anna, a.ID, "Tagebuch (2).md"); len(v) != 1 {
		t.Fatalf("restored file has %d versions", len(v))
	}
	if v := e.versions(e.anna, a.ID, "Tagebuch.md"); len(v) != 0 {
		t.Fatalf("new file inherited %d versions", len(v))
	}
}

// M2: Ohne Download nur, was der Browser selbst anzeigt.
func TestShareWithoutDownloadServesOnlyViewable(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Ordner", "brief.docx", "PK-docx")
	e.upload(e.anna, a.ID, "Ordner", "paket.zip", "PK-zip")
	e.upload(e.anna, a.ID, "Ordner", "bild.jpg", "jpg")
	e.upload(e.anna, a.ID, "Ordner", "notiz.txt", "text")
	s := e.createShare(t, shareCreateReq{Area: a.ID, Path: "Ordner", AllowDownload: false})
	c := &pubClient{e: e, ip: "1.2.3.4"}
	for name, want := range map[string]int{"brief.docx": 403, "paket.zip": 403, "bild.jpg": 200, "notiz.txt": 200} {
		r := c.do("GET", "/s/"+s.Token+"/file?path="+name, nil)
		if r.code != want {
			t.Errorf("%s: %d, want %d", name, r.code, want)
		}
		if want == 403 && r.errCode() != "download_forbidden" {
			t.Errorf("%s: error %q", name, r.errCode())
		}
	}
}

// M3: Viele gleichzeitige falsche Kennwörter kommen nicht an der Sperre vorbei.
func TestShareUnlockConcurrentAttempts(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "x.txt", "x")
	s := e.createShare(t, shareCreateReq{Area: a.ID, Path: "x.txt", Password: "richtig-1"})
	var wg sync.WaitGroup
	var mu sync.Mutex
	checked := 0
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := &pubClient{e: e, ip: "7.7.7.7"}
			r := c.do("POST", "/s/"+s.Token+"/unlock", map[string]string{"password": "falsch"})
			if r.errCode() == "invalid_password" {
				mu.Lock()
				checked++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if checked > 10 {
		t.Fatalf("%d passwords were checked, at most 10 allowed", checked)
	}
}

// M4: "bericht.txt" in "Bericht.txt" umbenennen überschreibt nicht die andere Datei.
func TestRenameCaseOnlyKeepsOtherFile(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "bericht.txt", "entwurf")
	e.upload(e.anna, a.ID, "", "Bericht.txt", "WICHTIG")
	if _, entries := e.list(e.anna, a.ID, ""); len(entries) != 2 {
		t.Skip("file system does not distinguish case")
	}
	if r := e.do(e.anna, "POST", "/rename", locReq{Area: a.ID, Path: "bericht.txt", Name: "Bericht.txt"}); r.code != 409 {
		t.Fatalf("rename onto other file: %d %s", r.code, r.body)
	}
	if e.readDisk(a, "Bericht.txt") != "WICHTIG" || e.readDisk(a, "bericht.txt") != "entwurf" {
		t.Fatal("a file was overwritten")
	}
	// Nur die Schreibweise ändern, wenn kein anderer Eintrag da ist, geht weiter.
	if r := e.do(e.anna, "POST", "/rename", locReq{Area: a.ID, Path: "bericht.txt", Name: "BERICHT-alt.txt"}); r.code != 200 {
		t.Fatalf("plain rename: %d", r.code)
	}
}

// G1: Ein von außen gelöschter Eintrag steht noch im Index; Umbenennen auf seinen Namen klappt
// und lässt Rechte nicht am alten Namen zurück.
func TestRenameOntoStaleIndexEntry(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	ctx := context.Background()
	e.upload(e.anna, a.ID, "", "x.txt", "alt")
	e.upload(e.anna, a.ID, "", "y.txt", "neu")
	if _, err := e.m.index.ScanAll(ctx); err != nil {
		t.Fatal(err)
	}
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "y.txt", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	os.Remove(filepath.Join(e.m.areas.AbsRoot(a), "x.txt"))

	if r := e.do(e.anna, "POST", "/rename", locReq{Area: a.ID, Path: "y.txt", Name: "x.txt"}); r.code != 200 {
		t.Fatalf("rename onto stale entry: %d %s", r.code, r.body)
	}
	if r := e.do(e.ben, "GET", fmt.Sprintf("/file?area=%d&path=x.txt", a.ID), nil); r.code != 200 || string(r.body) != "neu" {
		t.Fatalf("right did not follow: %d %q", r.code, r.body)
	}
	var left int
	e.db.QueryRow("SELECT COUNT(*) FROM acl WHERE area_id = ? AND path = 'y.txt'", a.ID).Scan(&left)
	if left != 0 {
		t.Fatal("acl row stayed at the old name")
	}
}

// G2: Das Freischalt-Cookie gilt auch auf dem Server nur zwölf Stunden.
func TestShareUnlockCookieExpires(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "x.txt", "geheim")
	s := e.createShare(t, shareCreateReq{Area: a.ID, Path: "x.txt", Password: "richtig-1"})
	now := time.Now()
	e.m.now = func() time.Time { return now }
	c := &pubClient{e: e, ip: "1.2.3.4"}
	if r := c.do("POST", "/s/"+s.Token+"/unlock", map[string]string{"password": "richtig-1"}); r.code != 200 {
		t.Fatalf("unlock: %d", r.code)
	}
	if r := c.do("GET", "/s/"+s.Token+"/file", nil); r.code != 200 {
		t.Fatalf("right after unlock: %d", r.code)
	}
	now = now.Add(shareUnlockTTL + time.Minute)
	if r := c.do("GET", "/s/"+s.Token+"/file", nil); r.code != 401 {
		t.Fatalf("copied cookie after expiry: %d", r.code)
	}
	// Den Ablauf im Cookie zu verlängern zerstört die Signatur.
	for i, ck := range c.jar {
		if ck.Name == shareCookieName(s.ID) {
			_, mac, _ := strings.Cut(ck.Value, ".")
			c.jar[i] = &http.Cookie{Name: ck.Name, Value: fmt.Sprint(now.Add(time.Hour).Unix()) + "." + mac}
		}
	}
	if r := c.do("GET", "/s/"+s.Token+"/file", nil); r.code != 401 {
		t.Fatalf("cookie with extended expiry: %d", r.code)
	}
}

// G3: Hilfsprogramme bekommen nur gewöhnliche Dateien ohne Symlink auf dem Weg, als offene
// Datei statt als Pfad.
func TestOpenForTool(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Ordner", "a.pdf", "%PDF")
	abs := e.m.areas.AbsRoot(a)
	if err := os.Symlink("Ordner", filepath.Join(abs, "link")); err != nil {
		t.Skip("symlinks not supported:", err)
	}
	root, err := e.m.areas.Open(a)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if f, err := openForTool(root, "Ordner/a.pdf"); err != nil {
		t.Fatalf("regular file: %v", err)
	} else {
		f.Close()
	}
	if _, err := openForTool(root, "link/a.pdf"); err == nil {
		t.Fatal("file behind a symlink accepted")
	}
	if _, err := openForTool(root, "Ordner"); err == nil {
		t.Fatal("folder accepted")
	}
}

// G3: PDF-Text kommt weiter in die Suche, jetzt über den Dateideskriptor.
func TestPDFTextThroughDescriptor(t *testing.T) {
	if e := newEnv(t); e.m.index.pdfBin == "" || !toolsSupported() {
		t.Skip("pdftotext not installed")
	}
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "rechnung.pdf", pdfWithText("Zuckerfabrik"))
	if _, err := e.m.index.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	var hits []SearchHit
	e.do(e.anna, "GET", "/search?q=zuckerfabrik", nil).json(t, &hits)
	if len(hits) != 1 || hits[0].Path != "rechnung.pdf" {
		t.Fatalf("pdf text not indexed: %+v", hits)
	}
}

// pdfWithText baut ein einseitiges PDF mit einem Wort Text.
func pdfWithText(word string) string {
	stream := "BT /F1 24 Tf 72 720 Td (" + word + ") Tj ET"
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return b.String()
}

// G4: Der interne Ordner zählt auch in anderer Schreibweise als intern.
func TestInternalDirIgnoresCase(t *testing.T) {
	for _, p := range []string{".FerrumNix", ".FERRUMNIX/trash", ".ferrumNIX"} {
		if _, err := cleanRel(p); err == nil {
			t.Errorf("cleanRel(%q) accepted", p)
		}
	}
	if validName(".FerrumNix") == nil {
		t.Error("validName accepted .FerrumNix")
	}
	e := newEnv(t)
	a := e.personal(e.anna)
	os.MkdirAll(filepath.Join(e.m.areas.AbsRoot(a), ".FerrumNix", "trash"), 0o750)
	if _, entries := e.list(e.anna, a.ID, ""); len(entries) != 0 {
		t.Fatalf("listed: %s", names(entries))
	}
}

// Systemordner des NAS (Vorschaubilder, Papierkörbe, Schnappschüsse) erscheinen weder in der
// Liste noch im Index, auf keiner Ebene; schon indexierte fallen beim nächsten Abgleich heraus.
func TestNASSystemFoldersHidden(t *testing.T) {
	for _, n := range []string{"@eaDir", "#snapshot", "#recycle", ".Trash-1000", ".Trashes", "Thumbs.db", ".DS_Store", ".stfolder", ".stversions", ".stignore", ".nomedia", ".noimage", ".photoviewignore"} {
		if !isNASSystemName(n) {
			t.Errorf("%s not hidden", n)
		}
	}
	for _, n := range []string{"Fotos", "eaDir", "snapshot", "trash", "@home"} {
		if isNASSystemName(n) {
			t.Errorf("%s hidden", n)
		}
	}
	e := newEnv(t)
	a := e.personal(e.anna)
	abs := e.m.areas.AbsRoot(a)
	os.MkdirAll(filepath.Join(abs, "Fotos", "@eaDir", "bild.jpg"), 0o750)
	os.WriteFile(filepath.Join(abs, "Fotos", "@eaDir", "bild.jpg", "SYNOPHOTO_THUMB_M.jpg"), []byte("x"), 0o640)
	os.MkdirAll(filepath.Join(abs, "#snapshot"), 0o750)
	os.MkdirAll(filepath.Join(abs, ".Trash-1000", "files"), 0o750)
	os.WriteFile(filepath.Join(abs, "Fotos", "bild.jpg"), []byte("x"), 0o640)
	if _, err := e.m.index.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, entries := e.list(e.anna, a.ID, ""); len(entries) != 1 {
		t.Fatalf("root listed: %s", names(entries))
	}
	if _, entries := e.list(e.anna, a.ID, "Fotos"); len(entries) != 1 {
		t.Fatalf("Fotos listed: %s", names(entries))
	}
	var n int
	e.m.db.QueryRow("SELECT COUNT(*) FROM files WHERE area_id = ? AND (path LIKE '%@eaDir%' OR path LIKE '#snapshot%' OR path LIKE '.Trash%')", a.ID).Scan(&n)
	if n != 0 {
		t.Fatalf("%d hidden entries indexed", n)
	}
}

// G5: Der Versatz der Schnellfilter ist begrenzt; die Suche lädt nach, bis Treffer da sind,
// auch wenn viele höher bewertete Kandidaten durch die Rechte fallen.
func TestSearchFindsBeyondFirstCandidates(t *testing.T) {
	if clampKindOffset(-3) != 0 || clampKindOffset(500) != 500 || clampKindOffset(1<<30) != maxKindOffset {
		t.Fatal("clampKindOffset")
	}
	e := newEnv(t)
	a := e.personal(e.anna)
	abs := e.m.areas.AbsRoot(a)
	for i := 0; i < 300; i++ {
		os.WriteFile(filepath.Join(abs, fmt.Sprintf("zucker-%03d.txt", i)), []byte("x"), 0o640)
	}
	b := e.personal(e.ben)
	os.WriteFile(filepath.Join(e.m.areas.AbsRoot(b), "einkauf.txt"), []byte("zucker kaufen"), 0o640)
	if _, err := e.m.index.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	var hits []SearchHit
	e.do(e.ben, "GET", "/search?q=zucker&limit=1", nil).json(t, &hits)
	if len(hits) != 1 || hits[0].Path != "einkauf.txt" {
		t.Fatalf("ben finds %+v", hits)
	}
}

// G6: Ein Schreibrecht nur auf eine Datei genügt, um sie zu speichern und eine Version
// zurückzuholen; neue Dateien im Ordner entstehen damit nicht.
func TestWriteRightOnFileOnly(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.do(e.anna, "POST", "/mkdir", locReq{Area: a.ID, Name: "Ordner"})
	e.putText(e.anna, a.ID, "Ordner/Notiz.md", "", "eins", true)
	_, cur := e.getText(e.anna, a.ID, "Ordner/Notiz.md")
	e.putText(e.anna, a.ID, "Ordner/Notiz.md", cur["etag"].(string), "zwei", false)
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Ordner/Notiz.md", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Write})

	_, cur = e.getText(e.ben, a.ID, "Ordner/Notiz.md")
	if r := e.putText(e.ben, a.ID, "Ordner/Notiz.md", cur["etag"].(string), "drei von ben", false); r.code != 200 {
		t.Fatalf("ben saves: %d %s", r.code, r.body)
	}
	vs := e.versions(e.ben, a.ID, "Ordner/Notiz.md")
	if len(vs) == 0 {
		t.Fatal("no versions")
	}
	_, cur = e.getText(e.ben, a.ID, "Ordner/Notiz.md")
	if r := e.do(e.ben, "POST", fmt.Sprintf("/versions/%d/restore", vs[len(vs)-1].ID), map[string]string{"etag": cur["etag"].(string)}); r.code != 200 {
		t.Fatalf("ben restores: %d %s", r.code, r.body)
	}
	if r := e.putText(e.ben, a.ID, "Ordner/Neu.md", "", "x", true); r.code == 200 {
		t.Fatalf("ben creates a new file: %d", r.code)
	}
}

// G7: Kennwörter für Links haben eine Mindestlänge, und je Link gibt es eine Obergrenze über
// alle Absender.
func TestSharePasswordRules(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "x.txt", "x")
	if r := e.do(e.anna, "POST", "/shares", shareCreateReq{Area: a.ID, Path: "x.txt", Password: "abc"}); r.code != 400 || r.errCode() != "weak_password" {
		t.Fatalf("short password: %d %s", r.code, r.body)
	}
	s := e.createShare(t, shareCreateReq{Area: a.ID, Path: "x.txt", Password: "abcd"})
	if r := e.do(e.anna, "POST", fmt.Sprintf("/shares/%d", s.ID), shareUpdateReq{Password: "ab"}); r.code != 400 {
		t.Fatalf("short password on update: %d", r.code)
	}
	for i := 0; i < 5; i++ {
		c := &pubClient{e: e, ip: fmt.Sprintf("10.0.0.%d", i)}
		for j := 0; j < 10; j++ {
			c.do("POST", "/s/"+s.Token+"/unlock", map[string]string{"password": "falsch"})
		}
	}
	fresh := &pubClient{e: e, ip: "10.0.0.99"}
	if r := fresh.do("POST", "/s/"+s.Token+"/unlock", map[string]string{"password": "abcd"}); r.code != 429 {
		t.Fatalf("after 50 failures from many senders: %d", r.code)
	}
}
