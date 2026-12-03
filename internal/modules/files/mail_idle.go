package files

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"github.com/Bitpainter75/FerrumNix/internal/auth"
	"github.com/Bitpainter75/FerrumNix/internal/settings"
)

// Neue Mails sofort (IMAP IDLE, RFC 2177). Je Postfach und Ordner hält dieser Teil höchstens eine
// Verbindung offen, über die der Server neue Mails meldet:
//
//   - Abruf in den Eingang: für Postfächer mit eingeschaltetem Abruf auf den Abruf-Ordner. Meldet
//     der Server neue Mails, stößt eine kurze Sammelpause danach den gewöhnlichen Abruf genau
//     dieses Postfachs an (fetchMailbox, also dieselbe Sperre und derselbe Schutz durch mail_seen).
//   - Mail-Client: für Postfächer mit eingeschaltetem Client auf INBOX, solange das Konto in den
//     letzten 15 Minuten die App genutzt hat (NoteMailActivity). Jede Änderung im Posteingang geht
//     an den Mail-Client (SetMailChangeHook), der seinen Zwischenspeicher verwirft und einen Zähler
//     erhöht, den die Oberfläche abfragt.
//
// Ist der Abruf-Ordner INBOX, teilen sich beide Zwecke eine Verbindung (Schlüssel aus Postfach und
// Ordner). Der Job mail-fetch bleibt als Sicherheitsnetz, etwa für Server ohne IDLE oder verlorene
// Meldungen. Ins Log kommen nur Nummern von Postfächern und der Schritt, an dem es scheiterte,
// nie Adressen, Ordner, Betreffe oder Kennwörter.

// idleTimings sind die Abstände; in Tests verkürzt.
type idleTimings struct {
	restart      time.Duration // IDLE spätestens so oft neu beginnen (RFC: unter 29 Minuten)
	maxLife      time.Duration // Verbindung spätestens so oft neu aufbauen
	debounce     time.Duration // Sammelpause zwischen Meldung und Abruf
	backoffMin   time.Duration // erste Pause nach einem Abbruch
	backoffMax   time.Duration // längste Pause
	unsupported  time.Duration // Server ohne IDLE: so lange bis zur nächsten Prüfung
	reconcile    time.Duration // Abgleich mit Postfächern, Bereichen und Einstellung
	clientWindow time.Duration // so lange nach der letzten Nutzung bleibt die Verbindung des Clients
	stopWait     time.Duration // Warten auf die Antwort auf DONE bzw. auf SELECT
	maxConns     int           // Gesamtgrenze je Installation
}

var defaultIdleTimings = idleTimings{
	restart:      25 * time.Minute,
	maxLife:      2 * time.Hour,
	debounce:     5 * time.Second,
	backoffMin:   30 * time.Second,
	backoffMax:   15 * time.Minute,
	unsupported:  6 * time.Hour,
	reconcile:    time.Minute,
	clientWindow: 15 * time.Minute,
	stopWait:     30 * time.Second,
	maxConns:     100,
}

// Zwecke einer Verbindung (Bits).
const (
	idleForFetch  = 1
	idleForClient = 2
)

// idleKey: höchstens eine Verbindung je Postfach und Ordner.
type idleKey struct {
	mailbox int64
	folder  string
}

// idleConn ist eine laufende (oder auf einen neuen Versuch wartende) Verbindung.
type idleConn struct {
	key      idleKey
	owner    int64
	fp       string // Zugang und Rechte; ändert er sich, wird neu verbunden
	purposes atomic.Uint32
	cancel   context.CancelFunc
	live     atomic.Bool // angemeldet, Ordner gewählt, IDLE läuft
	noIdle   atomic.Bool // Server kann kein IDLE
}

type mailIdle struct {
	m *Module
	t idleTimings

	mu       sync.Mutex
	conns    map[idleKey]*idleConn
	active   map[int64]time.Time   // letzte Nutzung der App je Konto
	timers   map[int64]*time.Timer // Sammelpause je Postfach
	closed   bool                  // nach Wait keine neuen Abrufe mehr
	onChange func(owner, mailbox int64)
	// supports entscheidet, ob der Server IDLE kann (in Tests austauschbar).
	supports func(*mailClient) bool

	kickCh chan struct{}
	wg     sync.WaitGroup
	ctx    context.Context // aus Start; angestoßene Abrufe enden mit ihm
}

func newMailIdle(m *Module) *mailIdle {
	return &mailIdle{
		m:      m,
		t:      defaultIdleTimings,
		conns:  map[idleKey]*idleConn{},
		active: map[int64]time.Time{},
		timers: map[int64]*time.Timer{},
		supports: func(c *mailClient) bool {
			return idleCapable(c.Caps())
		},
		kickCh: make(chan struct{}, 1),
	}
}

// idleCapable: IDLE gehört zu IMAP4rev2 und ist sonst eine eigene Fähigkeit.
func idleCapable(caps imap.CapSet) bool { return caps.Has(imap.CapIdle) }

// SetMailChangeHook meldet Änderungen im Posteingang eines Postfachs an den Mail-Client.
func (m *Module) SetMailChangeHook(f func(owner, mailbox int64)) {
	m.mailIdle.mu.Lock()
	m.mailIdle.onChange = f
	m.mailIdle.mu.Unlock()
}

// NoteMailActivity merkt sich, dass das Konto die App gerade nutzt. Die Verbindungen des
// Mail-Clients bleiben danach clientWindow lang bestehen; beim ersten Mal entstehen sie sofort.
func (m *Module) NoteMailActivity(userID int64) {
	mi := m.mailIdle
	now := m.now()
	mi.mu.Lock()
	prev, ok := mi.active[userID]
	mi.active[userID] = now
	mi.mu.Unlock()
	if !ok || now.Sub(prev) > mi.t.clientWindow/2 {
		mi.kick()
	}
}

// MailClientActive sagt, ob das Konto die App in den letzten clientWindow genutzt hat (dann hält
// der Mail-Client seine IDLE-Verbindungen und lädt neue Mails vorab).
func (m *Module) MailClientActive(userID int64) bool {
	mi := m.mailIdle
	now := m.now()
	mi.mu.Lock()
	defer mi.mu.Unlock()
	at, ok := mi.active[userID]
	return ok && now.Sub(at) <= mi.t.clientWindow
}

// MailIdleAccounts sagt je Postfach des Kontos, ob gerade eine IDLE-Verbindung auf den
// Posteingang besteht. Fehlt ein Postfach oder steht dort false, muss die Oberfläche selbst
// abfragen.
func (m *Module) MailIdleAccounts(userID int64) map[int64]bool {
	mi := m.mailIdle
	out := map[int64]bool{}
	mi.mu.Lock()
	defer mi.mu.Unlock()
	for k, c := range mi.conns {
		if c.owner == userID && k.folder == "INBOX" && c.live.Load() {
			out[k.mailbox] = true
		}
	}
	return out
}

// kickMailIdle gleicht sofort ab (Postfach geändert oder gelöscht).
func (m *Module) kickMailIdle() { m.mailIdle.kick() }

func (mi *mailIdle) kick() {
	select {
	case mi.kickCh <- struct{}{}:
	default:
	}
}

// WaitMailIdle wartet nach dem Ende des Kontexts von Start, bis alle Verbindungen geschlossen
// und angestoßene Abrufe beendet sind.
func (m *Module) WaitMailIdle() {
	mi := m.mailIdle
	mi.mu.Lock()
	mi.closed = true
	for id, t := range mi.timers {
		t.Stop()
		delete(mi.timers, id)
	}
	mi.mu.Unlock()
	mi.wg.Wait()
}

// start lässt den Abgleich im Hintergrund laufen.
func (mi *mailIdle) start(ctx context.Context) {
	mi.mu.Lock()
	mi.ctx = ctx
	mi.wg.Add(1)
	mi.mu.Unlock()
	go func() {
		defer mi.wg.Done()
		mi.run(ctx)
	}()
}

// run gleicht regelmäßig und auf Anstoß ab; endet mit ctx und beendet dann alle Verbindungen.
func (mi *mailIdle) run(ctx context.Context) {
	t := time.NewTicker(mi.t.reconcile)
	defer t.Stop()
	for {
		mi.reconcile(ctx)
		select {
		case <-ctx.Done():
			mi.mu.Lock()
			for k, c := range mi.conns {
				c.cancel()
				delete(mi.conns, k)
			}
			mi.mu.Unlock()
			return
		case <-t.C:
		case <-mi.kickCh:
		}
	}
}

// idleWant ist eine gewünschte Verbindung.
type idleWant struct {
	key      idleKey
	mb       Mailbox
	admin    bool
	purposes uint32
	fp       string
}

func normFolder(f string) string {
	if strings.EqualFold(f, "INBOX") {
		return "INBOX"
	}
	return f
}

// desired berechnet, welche Verbindungen bestehen sollen. Fehler beim Lesen ergeben eine leere
// Liste nur dann, wenn nichts gelesen werden konnte; dann bleiben die bisherigen bestehen (ok
// false).
func (mi *mailIdle) desired(ctx context.Context) ([]*idleWant, bool) {
	m := mi.m
	if !m.cfg().BoolValue(ctx, settings.MailIdle) {
		return nil, true
	}
	list, err := m.mailboxes(ctx, "enabled = 1 OR client_enabled = 1")
	if err != nil {
		return nil, false
	}
	docsOff, err := auth.UsersWithSectionOff(ctx, m.db, auth.SectionDocs)
	if err != nil {
		return nil, false
	}
	mailOff, err := auth.UsersWithSectionOff(ctx, m.db, auth.SectionMail)
	if err != nil {
		return nil, false
	}
	now := m.now()
	mi.mu.Lock()
	active := map[int64]bool{}
	for id, at := range mi.active {
		if now.Sub(at) <= mi.t.clientWindow {
			active[id] = true
		} else {
			delete(mi.active, id)
		}
	}
	mi.mu.Unlock()

	admins := map[int64]bool{}
	known := map[int64]bool{}
	want := map[idleKey]*idleWant{}
	add := func(mb Mailbox, folder string, purpose uint32) {
		if !known[mb.ownerID] {
			known[mb.ownerID] = true
			if u, err := m.usersLookup(ctx, mb.ownerID); err == nil {
				admins[mb.ownerID] = u.IsAdmin
			}
		}
		k := idleKey{mb.ID, folder}
		w := want[k]
		if w == nil {
			admin := admins[mb.ownerID]
			w = &idleWant{key: k, mb: mb, admin: admin,
				fp: fmt.Sprintf("%s\x00%d\x00%s\x00%s\x00%s\x00%t", mb.Host, mb.Port, mb.TLS, mb.Username, mb.password, admin)}
			want[k] = w
		}
		w.purposes |= purpose
	}
	for _, mb := range list {
		if mb.password == "" {
			continue
		}
		if mb.Enabled && !docsOff[mb.ownerID] && mb.Folder != "" {
			add(mb, normFolder(mb.Folder), idleForFetch)
		}
		if mb.ClientEnabled && !mailOff[mb.ownerID] && active[mb.ownerID] {
			add(mb, "INBOX", idleForClient)
		}
	}
	out := make([]*idleWant, 0, len(want))
	for _, w := range want {
		out = append(out, w)
	}
	// Reihenfolge für die Gesamtgrenze: der Abruf in den Eingang zuerst, dann nach Nummer.
	sort.Slice(out, func(i, j int) bool {
		fi, fj := out[i].purposes&idleForFetch != 0, out[j].purposes&idleForFetch != 0
		if fi != fj {
			return fi
		}
		if out[i].key.mailbox != out[j].key.mailbox {
			return out[i].key.mailbox < out[j].key.mailbox
		}
		return out[i].key.folder < out[j].key.folder
	})
	if len(out) > mi.t.maxConns {
		// Der Rest fragt weiter im Abstand ab (Job bzw. Oberfläche).
		out = out[:mi.t.maxConns]
	}
	return out, true
}

// reconcile beendet, was nicht mehr gewünscht ist oder einen anderen Zugang hat, und startet,
// was fehlt.
func (mi *mailIdle) reconcile(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	want, ok := mi.desired(ctx)
	if !ok {
		return
	}
	byKey := map[idleKey]*idleWant{}
	for _, w := range want {
		byKey[w.key] = w
	}
	var start []*idleWant
	mi.mu.Lock()
	for k, c := range mi.conns {
		if w := byKey[k]; w == nil || w.fp != c.fp {
			c.cancel()
			delete(mi.conns, k)
		}
	}
	for _, w := range want {
		if c := mi.conns[w.key]; c != nil {
			c.purposes.Store(w.purposes)
			continue
		}
		start = append(start, w)
	}
	mi.mu.Unlock()
	for _, w := range start {
		password, err := mi.m.mailPassword(w.mb)
		if err != nil {
			continue
		}
		cctx, cancel := context.WithCancel(ctx)
		c := &idleConn{key: w.key, owner: w.mb.ownerID, fp: w.fp, cancel: cancel}
		c.purposes.Store(w.purposes)
		mi.mu.Lock()
		mi.conns[w.key] = c
		mi.wg.Add(1)
		mi.mu.Unlock()
		conn := mailConn{host: w.mb.Host, port: w.mb.Port, tls: w.mb.TLS, username: w.mb.Username, password: password, admin: w.admin}
		go func() {
			defer mi.wg.Done()
			mi.runConn(cctx, c, conn)
		}()
	}
}

// errIdleUnsupported: der Server nennt IDLE nicht unter seinen Fähigkeiten.
var errIdleUnsupported = errors.New("server does not support IDLE")

// idleStageError nennt den Schritt, an dem eine Sitzung scheiterte, ohne die Meldung des Servers
// (sie kann Adressen oder Ordner tragen).
type idleStageError struct {
	stage string
	err   error
}

func (e *idleStageError) Error() string { return e.stage + ": " + e.err.Error() }
func (e *idleStageError) Unwrap() error { return e.err }

// runConn hält die Verbindung, bis ctx endet: neu verbinden nach Ablauf der Lebensdauer sofort,
// nach Abbrüchen mit wachsender Pause.
func (mi *mailIdle) runConn(ctx context.Context, c *idleConn, conn mailConn) {
	fails := 0
	for ctx.Err() == nil {
		began := time.Now()
		err := mi.session(ctx, c, conn)
		if ctx.Err() != nil {
			return
		}
		var wait time.Duration
		switch {
		case err == nil:
			fails = 0
			continue
		case errors.Is(err, errIdleUnsupported):
			if !c.noIdle.Swap(true) {
				mi.m.log.Info("mail idle unsupported", "mailbox", c.key.mailbox)
			}
			wait = mi.t.unsupported
		default:
			if time.Since(began) > mi.t.backoffMax {
				fails = 0
			}
			fails++
			wait = idleBackoff(fails, mi.t.backoffMin, mi.t.backoffMax)
			if fails == 1 {
				stage := "connect"
				var se *idleStageError
				if errors.As(err, &se) {
					stage = se.stage
				}
				mi.m.log.Info("mail idle interrupted", "mailbox", c.key.mailbox, "stage", stage, "retry", wait.String())
			}
		}
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
	}
}

// idleBackoff verdoppelt die Pause je Fehlschlag in Folge, zwischen min und max.
func idleBackoff(fails int, min, max time.Duration) time.Duration {
	d := min
	for i := 1; i < fails && d < max; i++ {
		d *= 2
	}
	if d > max {
		d = max
	}
	return d
}

// idleEvent ist eine Meldung des Servers während IDLE.
type idleEvent struct {
	exists  bool
	num     uint32
	expunge bool
}

// session ist eine Verbindung von der Anmeldung bis zum Ende ihrer Lebensdauer (Rückgabe nil),
// bis ctx endet oder bis zu einem Fehler.
func (mi *mailIdle) session(ctx context.Context, c *idleConn, conn mailConn) error {
	events := make(chan idleEvent, 256)
	overflow := atomic.Bool{}
	push := func(e idleEvent) {
		select {
		case events <- e:
		default:
			overflow.Store(true)
		}
	}
	conn.handler = &imapclient.UnilateralDataHandler{
		Mailbox: func(d *imapclient.UnilateralDataMailbox) {
			if d.NumMessages != nil {
				push(idleEvent{exists: true, num: *d.NumMessages})
			}
		},
		Expunge: func(uint32) { push(idleEvent{expunge: true}) },
		Fetch: func(msg *imapclient.FetchMessageData) {
			msg.Collect() // läuft in eigener Goroutine; die Daten selbst braucht niemand
			push(idleEvent{})
		},
	}
	dctx, cancel := context.WithTimeout(ctx, mailConnectTimeout)
	client, err := mi.m.dial(dctx, conn)
	cancel()
	if err != nil {
		return &idleStageError{"connect", err}
	}
	// Endet ctx, schließt das die Verbindung, auch mitten in einem Befehl.
	stopWatch := make(chan struct{})
	defer close(stopWatch)
	go func() {
		select {
		case <-ctx.Done():
			client.Close()
		case <-stopWatch:
		}
	}()
	defer client.Close()

	if !mi.supports(client) {
		guarded(client, mi.t.stopWait, func() error { return client.Logout().Wait() })
		return errIdleUnsupported
	}
	c.noIdle.Store(false)
	var sel *imap.SelectData
	err = guarded(client, mi.t.stopWait, func() error {
		var err error
		sel, err = client.Select(c.key.folder, &imap.SelectOptions{ReadOnly: true}).Wait()
		return err
	})
	if err != nil {
		return &idleStageError{"select", err}
	}
	count := sel.NumMessages
	// Vor dieser Sitzung (Abbruch, oder bevor das Konto wieder aktiv war) kann etwas angekommen
	// sein, das niemand gemeldet hat; der Mail-Client lädt dann einmal nach.
	mi.changed(c)
	c.live.Store(true)
	defer c.live.Store(false)
	end := time.Now().Add(mi.t.maxLife)
	for {
		idle, err := client.Idle()
		if err != nil {
			return &idleStageError{"idle", err}
		}
		restart := time.NewTimer(min(mi.t.restart, time.Until(end)))
	wait:
		for {
			select {
			case <-ctx.Done():
				restart.Stop()
				return nil
			case <-client.Closed():
				restart.Stop()
				return &idleStageError{"idle", errors.New("connection closed")}
			case <-restart.C:
				break wait
			case e := <-events:
				newMail := false
				switch {
				case e.exists:
					newMail = e.num > count
					count = e.num
				case e.expunge:
					if count > 0 {
						count--
					}
				}
				if overflow.Swap(false) {
					newMail = true
				}
				if newMail && c.purposes.Load()&idleForFetch != 0 {
					mi.scheduleFetch(c.key.mailbox)
				}
				mi.changed(c)
			}
		}
		if err := guarded(client, mi.t.stopWait, func() error {
			if err := idle.Close(); err != nil {
				return err
			}
			return idle.Wait()
		}); err != nil {
			return &idleStageError{"idle", err}
		}
		if !time.Now().Before(end) {
			guarded(client, mi.t.stopWait, func() error { return client.Logout().Wait() })
			return nil
		}
	}
}

// guarded führt einen Befehl aus und schließt die Verbindung, wenn er nicht in d fertig wird
// (ein Server, der nicht mehr antwortet, hielte ihn sonst für immer fest).
func guarded(client *mailClient, d time.Duration, f func() error) error {
	t := time.AfterFunc(d, func() { client.Close() })
	defer t.Stop()
	return f()
}

// changed meldet eine Änderung im Posteingang an den Mail-Client.
func (mi *mailIdle) changed(c *idleConn) {
	if c.key.folder != "INBOX" {
		return
	}
	mi.mu.Lock()
	f := mi.onChange
	mi.mu.Unlock()
	if f != nil {
		f(c.owner, c.key.mailbox)
	}
}

// scheduleFetch stößt nach der Sammelpause den Abruf des Postfachs an; weitere Meldungen in der
// Pause gehen im selben Abruf auf.
func (mi *mailIdle) scheduleFetch(id int64) {
	mi.scheduleFetchAfter(id, mi.t.debounce, true)
}

func (mi *mailIdle) scheduleFetchAfter(id int64, d time.Duration, retry bool) {
	mi.mu.Lock()
	defer mi.mu.Unlock()
	if mi.closed || mi.timers[id] != nil {
		return
	}
	mi.timers[id] = time.AfterFunc(d, func() {
		mi.mu.Lock()
		delete(mi.timers, id)
		if mi.closed {
			mi.mu.Unlock()
			return
		}
		mi.wg.Add(1)
		mi.mu.Unlock()
		defer mi.wg.Done()
		if errors.Is(mi.fetchNow(id), errMailBusy) && retry {
			// Ein Lauf ist schon unterwegs (Job oder Knopf); was er nicht mehr sah, holt der
			// nächste.
			mi.scheduleFetchAfter(id, mi.t.backoffMin, false)
		}
	})
}

// fetchNow ruft ein Postfach ab, wenn es noch dazu eingeschaltet ist.
func (mi *mailIdle) fetchNow(id int64) error {
	m := mi.m
	mi.mu.Lock()
	base := mi.ctx
	mi.mu.Unlock()
	if base == nil {
		base = context.Background()
	}
	// Endet das Programm, bricht der Abruf ab (WaitMailIdle wartet darauf).
	ctx, cancel := context.WithTimeout(base, mailRunTimeout)
	defer cancel()
	mi.mu.Lock()
	var conn *idleConn
	for k, c := range mi.conns {
		if k.mailbox == id && c.purposes.Load()&idleForFetch != 0 {
			conn = c
		}
	}
	mi.mu.Unlock()
	if conn == nil {
		return nil
	}
	list, err := m.mailboxes(ctx, "id = ? AND enabled = 1", id)
	if err != nil || len(list) == 0 {
		return err
	}
	mb := list[0]
	if u, err := m.usersLookup(ctx, mb.ownerID); err != nil || !u.SectionOn(auth.SectionDocs) {
		return err
	}
	_, err = m.fetchMailbox(ctx, mb)
	return err
}
