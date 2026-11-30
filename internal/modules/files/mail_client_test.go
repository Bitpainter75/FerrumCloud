package files

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMailToInboxStoresFilesAndSender(t *testing.T) {
	e := newMailEnv(t)
	mb := e.createMailbox(t, nil)
	ctx := context.Background()
	res, err := e.m.MailToInbox(ctx, e.anna, mb.ID, 0, []byte(strings.ReplaceAll(testMail(7), "\n", "\r\n")), " Info@Stadtwerke.Example ")
	if err != nil {
		t.Fatal(err)
	}
	if res.Name != personalInboxName || len(res.Files) != 2 {
		t.Fatalf("result = %+v", res)
	}
	if got := e.inboxFiles(t); len(got) != 2 || !strings.Contains(got[0], "Rechnung 7") {
		t.Fatalf("inbox files = %v", got)
	}
	// Absender je Datei für die Regel "Absender ist", klein geschrieben.
	for _, p := range res.Files {
		var sender string
		if err := e.db.QueryRow("SELECT sender FROM doc_origins WHERE area_id = ? AND path = ?", res.AreaID, p).Scan(&sender); err != nil {
			t.Fatalf("doc_origins for %s: %v", p, err)
		}
		if sender != "info@stadtwerke.example" {
			t.Fatalf("sender = %q", sender)
		}
	}
	// Fremdes Postfach: nicht gefunden.
	if _, err := e.m.MailToInbox(ctx, e.ben, mb.ID, 0, []byte(testMail(8)), ""); err != errNotFound {
		t.Fatalf("foreign mailbox: %v", err)
	}
	// Gemeinsamer Eingang: nur mit Schreibrecht, dann auch ohne Administratorrechte.
	shared, err := e.m.areas.CreateShared(ctx, "Haushalt")
	if err != nil {
		t.Fatal(err)
	}
	r, _ := e.db.Exec("INSERT INTO inboxes(area_id, path, name, created_at) VALUES(?, '', 'Haushalt', 1)", shared.ID)
	inboxID, _ := r.LastInsertId()
	if _, err := e.m.MailToInbox(ctx, e.anna, mb.ID, inboxID, []byte(testMail(9)), ""); err != errBadMailInbx {
		t.Fatalf("shared inbox without right: %v", err)
	}
	if err := e.m.access.Set(ctx, shared.ID, "", PrincipalUser, e.anna.ID, Write); err != nil {
		t.Fatal(err)
	}
	res, err = e.m.MailToInbox(ctx, e.anna, mb.ID, inboxID, []byte(testMail(9)), "")
	if err != nil || res.Name != "Haushalt" || len(res.Files) != 2 {
		t.Fatalf("shared inbox with right: %+v %v", res, err)
	}
	// Ohne Umwandlung: eigener Fehler für die Oberfläche.
	e.m.mailConvert = func(context.Context, []byte, string, bool) (mailOutput, error) { return mailOutput{}, errNoMail2PDF }
	if _, err := e.m.MailToInbox(ctx, e.anna, mb.ID, 0, []byte(testMail(10)), ""); err != errNoConverter {
		t.Fatalf("no converter: %v", err)
	}
}

func TestWriteFileResolvedConflicts(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.personal(e.anna)
	root := e.m.areas.AbsRoot(a)
	write := func(mode, newName, content string) (string, error) {
		return e.m.WriteFileResolved(ctx, e.anna, a.ID, "", "beleg.txt", strings.NewReader(content), mode, newName)
	}
	if p, err := write("", "", "eins"); err != nil || p != "beleg.txt" {
		t.Fatalf("first: %q %v", p, err)
	}
	if p, err := write("keep", "", "zwei"); err != nil || p != "beleg (2).txt" {
		t.Fatalf("keep: %q %v", p, err)
	}
	if _, err := write("skip", "", "drei"); !errors.Is(err, ErrSkipped) {
		t.Fatalf("skip: %v", err)
	}
	if p, err := write("rename", "anders.txt", "vier"); err != nil || p != "anders.txt" {
		t.Fatalf("rename: %q %v", p, err)
	}
	if _, err := write("rename", "anders.txt", "fünf"); err == nil {
		t.Fatal("rename onto taken name accepted")
	}
	if p, err := write("replace", "", "neu"); err != nil || p != "beleg.txt" {
		t.Fatalf("replace: %q %v", p, err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "beleg.txt")); string(b) != "neu" {
		t.Fatalf("replaced content = %q", b)
	}
	// Die alte Fassung liegt im Papierkorb.
	var n int
	e.db.QueryRow("SELECT COUNT(*) FROM trash WHERE area_id = ? AND orig_path = 'beleg.txt'", a.ID).Scan(&n)
	if n != 1 {
		t.Fatalf("trash entries = %d", n)
	}
	if _, err := write("bogus", "", "x"); err == nil {
		t.Fatal("unknown mode accepted")
	}
	// Fremder Bereich: nicht gefunden.
	if _, err := e.m.WriteFileResolved(ctx, e.ben, a.ID, "", "x.txt", strings.NewReader("x"), "", ""); err == nil {
		t.Fatal("foreign area accepted")
	}
}
