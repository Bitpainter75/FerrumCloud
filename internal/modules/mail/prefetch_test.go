package mail

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
)

// appendMail legt eine Mail im Ordner ab, wahlweise mit Markierungen.
func (e *env) appendMail(folder, raw string, flags ...imap.Flag) {
	e.t.Helper()
	c := e.client()
	defer c.Close()
	raw = strings.ReplaceAll(raw, "\n", "\r\n")
	cmd := c.Append(folder, int64(len(raw)), &imap.AppendOptions{Flags: flags})
	cmd.Write([]byte(raw))
	cmd.Close()
	if _, err := cmd.Wait(); err != nil {
		e.t.Fatal(err)
	}
}

// waitPrefetch wartet, bis kein Lauf mehr ansteht.
func (e *env) waitPrefetch() {
	e.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		e.m.prefetch.mu.Lock()
		n := len(e.m.prefetch.running)
		e.m.prefetch.mu.Unlock()
		if n == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	e.t.Fatal("prefetch did not finish")
}

func (e *env) cachedUIDs() map[uint32]bool {
	e.m.bodies.mu.Lock()
	defer e.m.bodies.mu.Unlock()
	out := map[uint32]bool{}
	for k := range e.m.bodies.items {
		out[k.uid] = true
	}
	return out
}

// TestPrefetchNewMails: nach einer Meldung von IDLE liegen neue, ungelesene Mails zerlegt im
// Zwischenspeicher, ohne auf dem Server als gelesen markiert zu werden; Öffnen braucht danach
// keinen Abruf des Inhalts mehr. Gelesene, zu große und schon bekannte Mails bleiben außen vor.
func TestPrefetchNewMails(t *testing.T) {
	e := newEnv(t)
	e.m.prefetch.delay = 0
	idle := &fakeIdle{on: map[int64]bool{10: true}}
	e.m.SetIdle(idle)
	e.put("INBOX", mailText(1, "Alt"))
	if r := e.do(1, "GET", "/accounts/10/messages", nil); r.code != 200 {
		t.Fatalf("messages: %d %s", r.code, r.body)
	}
	e.appendMail("INBOX", mailText(2, "Neu"))
	e.appendMail("INBOX", mailText(3, "Gelesen"), imap.FlagSeen)
	big := mailText(4, "Groß") + strings.Repeat("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcde\n", (prefetchMaxSize/64)+10)
	e.appendMail("INBOX", big)

	e.m.MailChanged(1, 10)
	e.waitPrefetch()
	got := e.cachedUIDs()
	if !got[2] || got[1] || got[3] || got[4] || len(got) != 1 {
		t.Fatalf("cached uids: %v", got)
	}
	// Nicht als gelesen markiert.
	c := e.client()
	c.Select("INBOX", nil).Wait()
	fetched, _ := c.Fetch(imap.UIDSetNum(2), &imap.FetchOptions{Flags: true}).Collect()
	if len(fetched) != 1 || hasFlag(fetched[0].Flags, imap.FlagSeen) {
		t.Fatalf("prefetch marked the mail as seen: %+v", fetched)
	}
	// Auf dem Server endgültig weg, ohne dass das Modul es weiß: der Inhalt kommt trotzdem, also
	// ohne FETCH aus dem Zwischenspeicher.
	c.Store(imap.UIDSetNum(2), &imap.StoreFlags{Op: imap.StoreFlagsAdd, Silent: true, Flags: []imap.Flag{imap.FlagDeleted}}, nil).Close()
	c.UIDExpunge(imap.UIDSetNum(2)).Close()
	c.Close()
	var msg messageOut
	r := e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=2", nil)
	r.decode(t, &msg)
	if r.code != 200 || msg.Subject != "Neu" || msg.Seen {
		t.Fatalf("prefetched read: %d %+v", r.code, msg)
	}
}

// TestPrefetchLimits: höchstens die neuesten zehn je Meldung; ohne aktives Konto nichts.
func TestPrefetchLimits(t *testing.T) {
	e := newEnv(t)
	e.m.prefetch.delay = 0
	idle := &fakeIdle{on: map[int64]bool{10: true}, inactive: true}
	e.m.SetIdle(idle)
	e.put("INBOX", mailText(1, "Alt"))
	e.do(1, "GET", "/accounts/10/messages", nil)
	for i := 2; i <= 13; i++ {
		e.appendMail("INBOX", mailText(i, fmt.Sprint("Neu ", i)))
	}
	e.m.MailChanged(1, 10)
	e.waitPrefetch()
	if got := e.cachedUIDs(); len(got) != 0 {
		t.Fatalf("inactive account prefetched: %v", got)
	}
	idle.mu.Lock()
	idle.inactive = false
	idle.mu.Unlock()
	e.m.MailChanged(1, 10)
	e.waitPrefetch()
	// Ohne aktives Konto blieb der Stand unverändert: jetzt kommen die neuesten zehn der zwölf.
	got := e.cachedUIDs()
	if len(got) != prefetchMaxMails || got[2] || got[3] || !got[4] || !got[13] {
		t.Fatalf("after activation: %v", got)
	}
	// Schon bekannte Mails gelten beim nächsten Mal nicht mehr als neu.
	e.m.bodies.drop(func(bodyKey) bool { return true })
	e.m.MailChanged(1, 10)
	e.waitPrefetch()
	if got := e.cachedUIDs(); len(got) != 0 {
		t.Fatalf("known mails prefetched: %v", got)
	}
	for i := 14; i <= 25; i++ {
		e.appendMail("INBOX", mailText(i, fmt.Sprint("Neu ", i)))
	}
	e.m.MailChanged(1, 10)
	e.waitPrefetch()
	got = e.cachedUIDs()
	if len(got) != prefetchMaxMails {
		t.Fatalf("cached %d, want %d: %v", len(got), prefetchMaxMails, got)
	}
	for uid := uint32(16); uid <= 25; uid++ {
		if !got[uid] {
			t.Fatalf("newest uid %d missing: %v", uid, got)
		}
	}
	// Fremdes Konto oder fremdes Postfach: nichts.
	e.m.bodies.drop(func(bodyKey) bool { return true })
	e.m.MailChanged(2, 10)
	e.m.MailChanged(1, 11)
	e.waitPrefetch()
	if got := e.cachedUIDs(); len(got) != 0 {
		t.Fatalf("foreign prefetch: %v", got)
	}
}

// TestPrefetchStopsOnShutdown: das Ende des Kontexts bricht eine wartende Vorausladung ab,
// Wait kehrt zurück, und danach beginnt keine neue mehr.
func TestPrefetchStopsOnShutdown(t *testing.T) {
	e := newEnv(t)
	e.m.SetIdle(&fakeIdle{})
	e.m.prefetch.delay = time.Hour
	ctx, cancel := context.WithCancel(context.Background())
	e.m.Start(ctx)
	e.m.MailChanged(1, 10)
	cancel()
	done := make(chan struct{})
	go func() { e.m.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Wait did not return after shutdown")
	}
	e.m.MailChanged(1, 10)
	e.m.prefetch.mu.Lock()
	n := len(e.m.prefetch.running)
	e.m.prefetch.mu.Unlock()
	if n != 0 {
		t.Fatalf("prefetch started after shutdown: %d", n)
	}
}
