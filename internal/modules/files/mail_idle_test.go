package files

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"github.com/Bitpainter75/FerrumNix/internal/auth"
	"github.com/Bitpainter75/FerrumNix/internal/settings"
)

const (
	idleUser = "anna@example.org"
	idlePass = "imap-geheim"
)

// startIdle verkürzt die Abstände und startet die IDLE-Verbindungen; am Ende des Tests werden
// sie beendet.
func startIdle(t *testing.T, e *mailEnv, tweak ...func(*idleTimings)) {
	t.Helper()
	e.m.mailIdle.t = idleTimings{
		restart:      300 * time.Millisecond,
		maxLife:      time.Hour,
		debounce:     50 * time.Millisecond,
		backoffMin:   50 * time.Millisecond,
		backoffMax:   200 * time.Millisecond,
		unsupported:  time.Hour,
		reconcile:    50 * time.Millisecond,
		clientWindow: time.Hour,
		stopWait:     5 * time.Second,
		maxConns:     100,
	}
	for _, f := range tweak {
		f(&e.m.mailIdle.t)
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.m.mailIdle.start(ctx)
	t.Cleanup(func() {
		cancel()
		e.m.WaitMailIdle()
	})
}

func waitIdle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", what)
}

func (e *mailEnv) idleConn(id int64, folder string) *idleConn {
	e.m.mailIdle.mu.Lock()
	defer e.m.mailIdle.mu.Unlock()
	return e.m.mailIdle.conns[idleKey{id, folder}]
}

func (e *mailEnv) idleCount() int {
	e.m.mailIdle.mu.Lock()
	defer e.m.mailIdle.mu.Unlock()
	return len(e.m.mailIdle.conns)
}

func (e *mailEnv) idleLive(id int64, folder string) bool {
	c := e.idleConn(id, folder)
	return c != nil && c.live.Load()
}

// Eine neue Mail im Abruf-Ordner stößt den Abruf sofort an, ohne den Job.
func TestMailIdleNewMailTriggersFetch(t *testing.T) {
	e := newMailEnv(t)
	e.imap.put(t, idleUser, idlePass, "Consume")
	mb := e.createMailbox(t, nil)
	startIdle(t, e)
	waitIdle(t, "idle connection", func() bool { return e.idleLive(mb.ID, "Consume") })

	e.imap.put(t, idleUser, idlePass, "Consume", testMail(1))
	waitIdle(t, "fetched mail", func() bool { return len(e.inboxFiles(t)) == 2 })
	waitIdle(t, "mail moved", func() bool { return e.imap.count(t, idleUser, idlePass, "Consume") == 0 })

	// Eine zweite Mail kommt über dieselbe Verbindung, nie doppelt abgelegt.
	e.imap.put(t, idleUser, idlePass, "Consume", testMail(2))
	waitIdle(t, "second mail", func() bool { return len(e.inboxFiles(t)) == 4 })
	time.Sleep(200 * time.Millisecond)
	if n := e.converts.Load(); n != 2 {
		t.Fatalf("converted %d times, want 2", n)
	}
	if e.idleCount() != 1 {
		t.Fatalf("connections: %d", e.idleCount())
	}
}

// Ohne IDLE beim Server keine Meldungen; der Job holt die Mails wie bisher.
func TestMailIdleUnsupportedFallsBackToJob(t *testing.T) {
	e := newMailEnv(t)
	e.m.mailIdle.supports = func(*mailClient) bool { return false }
	e.imap.put(t, idleUser, idlePass, "Consume")
	mb := e.createMailbox(t, nil)
	startIdle(t, e)
	waitIdle(t, "unsupported noted", func() bool {
		c := e.idleConn(mb.ID, "Consume")
		return c != nil && c.noIdle.Load()
	})
	e.imap.put(t, idleUser, idlePass, "Consume", testMail(1))
	time.Sleep(300 * time.Millisecond)
	if len(e.inboxFiles(t)) != 0 || e.idleLive(mb.ID, "Consume") {
		t.Fatal("fetched without IDLE")
	}
	if _, err := e.m.fetchAllMail(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(e.inboxFiles(t)) != 2 {
		t.Fatalf("job did not fetch: %v", e.inboxFiles(t))
	}
}

func TestIdleCapable(t *testing.T) {
	if idleCapable(imap.CapSet{imap.CapIMAP4rev1: {}}) {
		t.Fatal("rev1 without IDLE")
	}
	if !idleCapable(imap.CapSet{imap.CapIMAP4rev1: {}, imap.CapIdle: {}}) || !idleCapable(imap.CapSet{imap.CapIMAP4rev2: {}}) {
		t.Fatal("IDLE not recognized")
	}
}

// Abschalten (Postfach, Bereich, Einstellung) beendet die Verbindung.
func TestMailIdleStopsWhenDisabled(t *testing.T) {
	e := newMailEnv(t)
	e.imap.put(t, idleUser, idlePass, "Consume")
	mb := e.createMailbox(t, nil)
	startIdle(t, e)
	ctx := context.Background()
	waitIdle(t, "idle connection", func() bool { return e.idleLive(mb.ID, "Consume") })
	c := e.idleConn(mb.ID, "Consume")

	// Bereich Dokumente aus.
	users := auth.NewUsers(e.db)
	if _, err := users.SetDisabledSections(ctx, e.anna.ID, []string{"docs"}); err != nil {
		t.Fatal(err)
	}
	waitIdle(t, "stop on section off", func() bool { return e.idleCount() == 0 && !c.live.Load() })
	if _, err := users.SetDisabledSections(ctx, e.anna.ID, nil); err != nil {
		t.Fatal(err)
	}
	waitIdle(t, "restart", func() bool { return e.idleLive(mb.ID, "Consume") })

	// Einstellung aus.
	st := settings.New(e.db)
	if err := st.Set(ctx, settings.MailIdle, "false"); err != nil {
		t.Fatal(err)
	}
	waitIdle(t, "stop on setting off", func() bool { return e.idleCount() == 0 })
	if err := st.Set(ctx, settings.MailIdle, "true"); err != nil {
		t.Fatal(err)
	}
	waitIdle(t, "restart", func() bool { return e.idleLive(mb.ID, "Consume") })

	// Abruf aus über die Oberfläche: sofort weg.
	r := e.do(e.anna, "PUT", fmt.Sprintf("/mail/%d", mb.ID), map[string]any{"name": "Privat", "host": "imap.example.org",
		"port": 993, "tls": "tls", "username": idleUser, "enabled": false})
	if r.code != 200 {
		t.Fatalf("update: %d %s", r.code, r.body)
	}
	waitIdle(t, "stop on disabled mailbox", func() bool { return e.idleCount() == 0 })

	// Gelöscht: ebenso.
	e.do(e.anna, "PUT", fmt.Sprintf("/mail/%d", mb.ID), map[string]any{"name": "Privat", "host": "imap.example.org",
		"port": 993, "tls": "tls", "username": idleUser, "enabled": true})
	waitIdle(t, "restart", func() bool { return e.idleLive(mb.ID, "Consume") })
	if r := e.do(e.anna, "DELETE", fmt.Sprintf("/mail/%d", mb.ID), nil); r.code != 200 {
		t.Fatalf("delete: %d", r.code)
	}
	waitIdle(t, "stop on delete", func() bool { return e.idleCount() == 0 })
}

// Bricht die Verbindung ab, wird sie nach einer Pause neu aufgebaut, und Meldungen kommen wieder.
func TestMailIdleReconnects(t *testing.T) {
	e := newMailEnv(t)
	var mu sync.Mutex
	var clients []*imapclient.Client
	inner := e.m.mailDial
	e.m.mailDial = func(ctx context.Context, c mailConn) (*mailClient, error) {
		cl, err := inner(ctx, c)
		if err == nil && c.handler != nil {
			mu.Lock()
			clients = append(clients, cl)
			mu.Unlock()
		}
		return cl, err
	}
	e.imap.put(t, idleUser, idlePass, "Consume")
	mb := e.createMailbox(t, nil)
	startIdle(t, e)
	waitIdle(t, "idle connection", func() bool { return e.idleLive(mb.ID, "Consume") })
	mu.Lock()
	clients[0].Close()
	mu.Unlock()
	waitIdle(t, "reconnect", func() bool {
		mu.Lock()
		n := len(clients)
		mu.Unlock()
		return n >= 2 && e.idleLive(mb.ID, "Consume")
	})
	e.imap.put(t, idleUser, idlePass, "Consume", testMail(1))
	waitIdle(t, "fetched after reconnect", func() bool { return len(e.inboxFiles(t)) == 2 })
}

// Der Mail-Client bekommt eine Verbindung auf INBOX erst nach Nutzung der App; Änderungen gehen an
// den Haken. Ist der Abruf-Ordner INBOX, teilen sich beide Zwecke eine Verbindung.
func TestMailIdleClientChangesAndSharing(t *testing.T) {
	e := newMailEnv(t)
	var changes atomic.Int32
	e.m.SetMailChangeHook(func(owner, mailbox int64) {
		if owner == e.anna.ID {
			changes.Add(1)
		}
	})
	e.imap.put(t, idleUser, idlePass, "Consume")
	e.imap.put(t, idleUser, idlePass, "INBOX")
	mb := e.createMailbox(t, map[string]any{"clientEnabled": true})
	startIdle(t, e)
	waitIdle(t, "fetch connection", func() bool { return e.idleLive(mb.ID, "Consume") })
	if e.idleConn(mb.ID, "INBOX") != nil {
		t.Fatal("client connection without activity")
	}
	if len(e.m.MailIdleAccounts(e.anna.ID)) != 0 {
		t.Fatal("idle reported without INBOX connection")
	}
	e.m.NoteMailActivity(e.anna.ID)
	waitIdle(t, "client connection", func() bool { return e.idleLive(mb.ID, "INBOX") })
	if !e.m.MailIdleAccounts(e.anna.ID)[mb.ID] || e.m.MailIdleAccounts(e.ben.ID)[mb.ID] {
		t.Fatal("idle state per account")
	}
	before := changes.Load() // eine Meldung je Beginn einer Sitzung
	e.imap.put(t, idleUser, idlePass, "INBOX", testMail(5))
	waitIdle(t, "change hook", func() bool { return changes.Load() > before })
	// Neue Mail im Posteingang ist hier kein Abruf (der Abruf-Ordner ist Consume).
	time.Sleep(200 * time.Millisecond)
	if e.converts.Load() != 0 {
		t.Fatal("client connection fetched")
	}

	// Abruf-Ordner INBOX: eine Verbindung für beide Zwecke.
	r := e.do(e.anna, "PUT", fmt.Sprintf("/mail/%d", mb.ID), map[string]any{"name": "Privat", "host": "imap.example.org",
		"port": 993, "tls": "tls", "username": idleUser, "folder": "INBOX", "after": "seen", "clientEnabled": true})
	if r.code != 200 {
		t.Fatalf("update: %d %s", r.code, r.body)
	}
	waitIdle(t, "shared connection", func() bool {
		c := e.idleConn(mb.ID, "INBOX")
		return e.idleCount() == 1 && c != nil && c.purposes.Load() == idleForFetch|idleForClient
	})
	e.imap.put(t, idleUser, idlePass, "INBOX", testMail(6))
	waitIdle(t, "fetched from INBOX", func() bool { return e.converts.Load() >= 1 })
}

func TestIdleBackoff(t *testing.T) {
	min, max := 30*time.Second, 15*time.Minute
	want := []time.Duration{30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute, 15 * time.Minute, 15 * time.Minute}
	for i, w := range want {
		if got := idleBackoff(i+1, min, max); got != w {
			t.Fatalf("fails %d: %v, want %v", i+1, got, w)
		}
	}
}

// Die Gesamtgrenze lässt den Rest beim Abfragen; der Abruf in den Eingang geht vor.
func TestMailIdleLimit(t *testing.T) {
	e := newMailEnv(t)
	e.imap.put(t, idleUser, idlePass, "Consume")
	e.createMailbox(t, map[string]any{"name": "Eins"})
	e.createMailbox(t, map[string]any{"name": "Zwei"})
	e.m.mailIdle.t = defaultIdleTimings
	e.m.mailIdle.t.maxConns = 1
	want, ok := e.m.mailIdle.desired(context.Background())
	if !ok || len(want) != 1 {
		t.Fatalf("want %d", len(want))
	}
}

// Nach der Lebensdauer wird die Verbindung ohne Pause neu aufgebaut.
func TestMailIdleRenewsAfterMaxLife(t *testing.T) {
	e := newMailEnv(t)
	var dials atomic.Int32
	inner := e.m.mailDial
	e.m.mailDial = func(ctx context.Context, c mailConn) (*mailClient, error) {
		if c.handler != nil {
			dials.Add(1)
		}
		return inner(ctx, c)
	}
	e.imap.put(t, idleUser, idlePass, "Consume")
	mb := e.createMailbox(t, nil)
	startIdle(t, e, func(t *idleTimings) { t.maxLife = 200 * time.Millisecond })
	waitIdle(t, "renewed", func() bool { return dials.Load() >= 3 })
	waitIdle(t, "live again", func() bool { return e.idleLive(mb.ID, "Consume") })
}
