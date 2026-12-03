package mail

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/emersion/go-imap/v2"
)

// Neue Mails vorab holen: meldet IDLE eine Änderung im Posteingang eines Postfachs mit
// eingeschaltetem Client, und hat das Konto die App gerade genutzt, gleicht der Server die
// Kopfliste ab und legt die neu eingetroffenen, ungelesenen Mails zerlegt in den
// Zwischenspeicher (bodycache.go). Öffnet man sie danach, kommt der Inhalt ohne neuen Abruf.
//
// Regeln: nur INBOX; nur Mails, deren UID nach dem letzten bekannten Stand (UIDNEXT) liegt;
// höchstens prefetchMaxMails je Meldung, je Mail höchstens prefetchMaxSize laut Kopfliste, je
// Lauf zusammen höchstens prefetchMaxBytes; immer mit BODY.PEEK (nie als gelesen markiert), über
// die gewöhnlichen Verbindungen (pool.go), aber nur, solange keine andere in Gebrauch ist
// (acquireBackground: die Oberfläche geht vor), nie über die IDLE-Verbindung. Bilder aus dem Netz
// lädt erst das Öffnen. Je Konto und Postfach läuft höchstens ein Lauf; kommt währenddessen eine
// weitere Meldung, folgt genau ein weiterer Lauf. Fehler landen ohne Inhalte, Adressen oder
// Betreffe nur im Log.
const (
	prefetchMaxMails = 10
	prefetchMaxSize  = 5 << 20
	prefetchMaxBytes = 25 << 20
	prefetchDelay    = 2 * time.Second // Sammelpause nach einer Meldung
)

type prefetchKey struct{ user, account int64 }

type prefetcher struct {
	mu      sync.Mutex
	ctx     context.Context // aus Start; endet beim Herunterfahren
	closed  bool
	delay   time.Duration
	running map[prefetchKey]bool // läuft oder wartet in der Sammelpause
	again   map[prefetchKey]bool // während des Laufs gemeldet: noch einmal
	wg      sync.WaitGroup
}

func newPrefetcher() *prefetcher {
	return &prefetcher{delay: prefetchDelay, running: map[prefetchKey]bool{}, again: map[prefetchKey]bool{}}
}

// Wait wartet nach dem Ende des Kontexts von Start auf laufende Vorausladungen; danach beginnt
// keine neue mehr.
func (m *Module) Wait() {
	p := m.prefetch
	p.mu.Lock()
	p.closed = true
	p.mu.Unlock()
	p.wg.Wait()
	m.syncs.wg.Wait()
}

// schedulePrefetch stößt nach der Sammelpause einen Lauf für das Postfach an.
func (m *Module) schedulePrefetch(owner, account int64) {
	p := m.prefetch
	k := prefetchKey{owner, account}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.ctx == nil || p.ctx.Err() != nil {
		return
	}
	if p.running[k] {
		p.again[k] = true
		return
	}
	p.running[k] = true
	p.wg.Add(1)
	go m.prefetchLoop(p.ctx, k)
}

func (m *Module) prefetchLoop(ctx context.Context, k prefetchKey) {
	p := m.prefetch
	defer p.wg.Done()
	for {
		if p.delay > 0 {
			t := time.NewTimer(p.delay)
			select {
			case <-ctx.Done():
				t.Stop()
			case <-t.C:
			}
		}
		if ctx.Err() == nil {
			m.prefetchRun(ctx, k)
		}
		p.mu.Lock()
		if p.again[k] && ctx.Err() == nil {
			delete(p.again, k)
			p.mu.Unlock()
			continue
		}
		delete(p.again, k)
		delete(p.running, k)
		p.mu.Unlock()
		return
	}
}

// prefetchRun gleicht den Posteingang ab und holt die neuen, ungelesenen Mails.
func (m *Module) prefetchRun(ctx context.Context, k prefetchKey) {
	const folder = "INBOX"
	if m.accounts == nil || m.idle == nil || !m.idle.MailClientActive(k.user) {
		return
	}
	// Nur eigene Postfächer mit eingeschaltetem Client (sonst liefert MailAccount einen Fehler).
	if _, err := m.accounts.MailAccount(ctx, k.user, k.account); err != nil {
		return
	}
	var admin bool
	if err := m.db.QueryRowContext(ctx, "SELECT is_admin FROM users WHERE id = ?", k.user).Scan(&admin); err != nil {
		return
	}
	key := poolKey{user: k.user, account: k.account, admin: admin}
	// Stand vor dem Abgleich: was ab UIDNEXT liegt, ist neu.
	var oldValidity, oldNext uint32
	known := m.db.QueryRowContext(ctx, "SELECT uidvalidity, uidnext FROM mail_folder_state WHERE mailbox_id = ? AND folder = ?",
		k.account, folder).Scan(&oldValidity, &oldNext) == nil
	// Abgleich gemeinsam mit einer gleichzeitigen Liste der Oberfläche (sync.go); die
	// UIDVALIDITY steht danach im Stand des Ordners.
	if _, _, err := m.syncShared(ctx, key, folder, m.listFresh, 0); err != nil {
		m.logPrefetch(ctx, k.account, "sync", err)
		return
	}
	var validity uint32
	m.db.QueryRowContext(ctx, "SELECT uidvalidity FROM mail_folder_state WHERE mailbox_id = ? AND folder = ?",
		k.account, folder).Scan(&validity)
	if validity == 0 {
		return
	}
	// Ohne früheren Stand (oder mit anderer UIDVALIDITY) gilt jede ungelesene als neu; die
	// Grenzen halten das klein.
	minUID := uint32(0)
	if known && oldValidity == validity {
		minUID = oldNext
	}
	uids, err := m.prefetchCandidates(ctx, k.account, folder, minUID)
	if err != nil {
		m.logPrefetch(ctx, k.account, "select", err)
		return
	}
	var total int64
	for _, c := range uids {
		if ctx.Err() != nil || total+c.size > prefetchMaxBytes {
			return
		}
		bk := bodyKey{user: k.user, account: k.account, folder: folder, validity: validity, uid: c.uid}
		if _, ok := m.bodies.get(bk); ok {
			continue
		}
		var raw []byte
		var got uint32
		// Nur mit freier Verbindung (pool.go): Anfragen der Oberfläche gehen vor. Ist keine frei,
		// endet der Lauf; was fehlt, holt das Öffnen.
		err := m.withBackgroundConn(ctx, key, func(pc *pconn) (err error) {
			raw, _, err = fetchRaw(pc, folder, imap.UID(c.uid), prefetchMaxSize)
			if pc.sel != nil {
				got = pc.sel.UIDValidity
			}
			return err
		})
		if errors.Is(err, errTooLarge) || errors.Is(err, errNotFound) {
			continue
		}
		if errors.Is(err, errPoolBusy) {
			return
		}
		if err != nil {
			m.logPrefetch(ctx, k.account, "fetch", err)
			return
		}
		if got != validity {
			return
		}
		total += int64(len(raw))
		p, err := parseMail(raw, false)
		if err != nil {
			continue
		}
		m.bodies.put(bk, p)
	}
}

type prefetchCandidate struct {
	uid  uint32
	size int64
}

// prefetchCandidates nennt die neuesten ungelesenen Mails ab minUID, die klein genug sind.
func (m *Module) prefetchCandidates(ctx context.Context, account int64, folder string, minUID uint32) ([]prefetchCandidate, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT uid, size FROM mail_headers WHERE mailbox_id = ? AND folder = ? AND seen = 0
		AND uid >= ? AND size <= ? ORDER BY sent_at DESC, uid DESC LIMIT ?`, account, folder, minUID, prefetchMaxSize, prefetchMaxMails)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []prefetchCandidate
	for rows.Next() {
		var c prefetchCandidate
		if err := rows.Scan(&c.uid, &c.size); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// logPrefetch schreibt einen Fehlschlag ohne Fehlertext (er könnte Adressen oder Betreffe des
// Servers tragen); beim Herunterfahren gar nichts.
func (m *Module) logPrefetch(ctx context.Context, account int64, step string, err error) {
	if ctx.Err() != nil || errors.Is(err, context.Canceled) {
		return
	}
	kind := "connection"
	if isServerReply(err) {
		kind = "server"
	}
	m.log.Info("mail prefetch failed", "mailbox", account, "step", step, "kind", kind)
}
