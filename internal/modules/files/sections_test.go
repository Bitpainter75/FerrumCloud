package files

import (
	"context"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Abruf in Eingänge gehört zu den Dokumenten: ist der Bereich für den Besitzer aus, ruht sein
// Postfach im Job, die Mails bleiben auf dem Server; nach dem Einschalten holt der Job sie.
func TestMailFetchRestsWithoutDocs(t *testing.T) {
	e := newMailEnv(t)
	e.imap.put(t, "anna@example.org", "imap-geheim", "Consume", testMail(1))
	e.createMailbox(t, nil)
	users := auth.NewUsers(e.db)
	if _, err := users.SetDisabledSections(context.Background(), e.anna.ID, []string{"docs"}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.m.fetchAllMail(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c := e.imap.count(t, "anna@example.org", "imap-geheim", "Consume"); c != 1 || e.converts.Load() != 0 {
		t.Fatalf("fetched although docs off: %d left, %d converted", c, e.converts.Load())
	}
	if _, err := users.SetDisabledSections(context.Background(), e.anna.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := e.m.fetchAllMail(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c := e.imap.count(t, "anna@example.org", "imap-geheim", "Consume"); c != 0 {
		t.Fatalf("not fetched after enable: %d left", c)
	}
}

// Freigabelinks eines Kontos ohne Ablage gelten als weg (wie bei verlorenem Leserecht).
func TestPublicLinksNeedOwnerSections(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "notiz.txt", "Hallo Welt")
	s := e.createShare(t, shareCreateReq{Area: a.ID, Path: "notiz.txt"})
	c := &pubClient{e: e, ip: "1.2.3.4"}
	if r := c.do("GET", "/s/"+s.Token, nil); r.code != 200 {
		t.Fatalf("public on: %d %s", r.code, r.body)
	}
	users := auth.NewUsers(e.db)
	users.SetDisabledSections(context.Background(), e.anna.ID, []string{"files"})
	if r := c.do("GET", "/s/"+s.Token, nil); r.code != 404 {
		t.Fatalf("public without files: %d %s", r.code, r.body)
	}
	users.SetDisabledSections(context.Background(), e.anna.ID, nil)
	if r := c.do("GET", "/s/"+s.Token, nil); r.code != 200 {
		t.Fatalf("public after enable: %d %s", r.code, r.body)
	}
}
