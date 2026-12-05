package mail

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// Verbindungen zum IMAP-Server: höchstens zwei je Konto und Postfach (weitere Anfragen warten
// höchstens poolWaitTimeout in einer Schlange, dann 429 mail_busy), unbenutzte schließt der
// Hausmeister nach fünf Minuten. Ohne offene Mail-Seite gibt es also nach kurzer Zeit keine
// Verbindung mehr. Eine Verbindung lebt höchstens acht Minuten, weil der Mailabruf ihr beim
// Aufbau eine Frist von zehn Minuten setzt (mailRunTimeout im Modul files).
//
// Eine Verbindung, die länger als poolProbeAfter unbenutzt war, prüft take vor dem Ausleihen mit
// NOOP (höchstens poolProbeTimeout): nach einer Unterbrechung der Leitung (Router, Server
// schließt unbenutzte Verbindungen) wartete sonst die nächste Anfrage bis zur Frist oder scheiterte
// mit "unexpected EOF" (NAS, 2026-12-03). Scheitert eine lesende Anfrage trotzdem an der Leitung,
// wiederholt withReadConn sie einmal mit einer neuen Verbindung.
const (
	poolPerKey       = 2
	poolIdleFor      = 5 * time.Minute
	poolMaxAge       = 8 * time.Minute
	poolProbeAfter   = 60 * time.Second
	poolProbeTimeout = 5 * time.Second
	poolWaitTimeout  = 15 * time.Second
)

type poolKey struct {
	user, account int64
	admin         bool
}

// pconn ist eine Verbindung samt gewähltem Ordner.
type pconn struct {
	client   *imapclient.Client
	created  time.Time
	lastUsed time.Time
	folder   string // gewählter Ordner, leer: keiner
	sel      *imap.SelectData
	reused   bool      // aus dem Vorrat, nicht eben aufgebaut
	tr       *reqTrace // Zeiten der laufenden Anfrage (trace.go), kann nil sein
}

type keyPool struct {
	inUse   int // ausgeliehene Verbindungen (auch solche, die gerade aufgebaut werden)
	idle    []*pconn
	waiters []*poolWaiter // in der Reihenfolge des Eintreffens
}

// poolWaiter ist eine Anfrage, die auf einen freien Platz wartet. granted setzt grantLocked unter
// connPool.mu, bevor es ch schließt.
type poolWaiter struct {
	ch         chan struct{}
	background bool
	granted    bool
}

// canTake: darf jetzt ein Platz vergeben werden? Arbeit im Hintergrund nur, wenn keine andere
// Verbindung des Schlüssels in Gebrauch ist; so bleibt immer eine für die Oberfläche frei.
func (kp *keyPool) canTake(background bool) bool {
	if background {
		return kp.inUse == 0
	}
	return kp.inUse < poolPerKey
}

// queuedAhead: wartet schon jemand, der vor einer neuen Anfrage dran wäre? Anfragen der
// Oberfläche überholen wartende Hintergrundarbeit, aber keine andere Anfrage der Oberfläche.
func (kp *keyPool) queuedAhead(background bool) bool {
	for _, w := range kp.waiters {
		if background || !w.background {
			return true
		}
	}
	return false
}

// grantLocked vergibt freie Plätze an Wartende: zuerst die der Oberfläche in ihrer Reihenfolge,
// dann Hintergrundarbeit. Nur unter connPool.mu aufrufen.
func (kp *keyPool) grantLocked() {
	for {
		idx := -1
		for i, w := range kp.waiters {
			if !w.background && kp.canTake(false) {
				idx = i
				break
			}
		}
		if idx < 0 {
			for i, w := range kp.waiters {
				if w.background && kp.canTake(true) {
					idx = i
					break
				}
			}
		}
		if idx < 0 {
			return
		}
		w := kp.waiters[idx]
		kp.waiters = append(kp.waiters[:idx], kp.waiters[idx+1:]...)
		kp.inUse++
		w.granted = true
		close(w.ch)
	}
}

// removeWaiter nimmt einen Wartenden aus der Schlange (Frist abgelaufen, Anfrage abgebrochen).
func (kp *keyPool) removeWaiter(w *poolWaiter) {
	for i, x := range kp.waiters {
		if x == w {
			kp.waiters = append(kp.waiters[:i], kp.waiters[i+1:]...)
			return
		}
	}
}

type connPool struct {
	mu     sync.Mutex
	keys   map[poolKey]*keyPool
	dial   func(ctx context.Context, key poolKey) (*imapclient.Client, error)
	now    func() time.Time
	closed bool
	// probe prüft eine länger unbenutzte Verbindung (Tests ersetzen es).
	probe func(c *imapclient.Client) error
	// wait: so lange wartet eine Anfrage höchstens auf einen freien Platz (Tests verkürzen es).
	wait time.Duration
}

func newConnPool(dial func(ctx context.Context, key poolKey) (*imapclient.Client, error)) *connPool {
	return &connPool{keys: map[poolKey]*keyPool{}, dial: dial, now: time.Now, probe: probeConn, wait: poolWaitTimeout}
}

// probeConn schickt NOOP; antwortet der Server nicht in poolProbeTimeout, gilt die Leitung als tot.
func probeConn(c *imapclient.Client) error {
	done := make(chan error, 1)
	go func() { done <- c.Noop().Wait() }()
	t := time.NewTimer(poolProbeTimeout)
	defer t.Stop()
	select {
	case err := <-done:
		return err
	case <-t.C:
		c.Close()
		return context.DeadlineExceeded
	}
}

// keyPoolLocked liefert den Vorrat eines Schlüssels; nur unter p.mu. Platz belegen und Vorrat
// nachschlagen geschehen in derselben Sperre, damit sweep keinen Vorrat entfernt, auf den eine
// Anfrage gerade zugreift.
func (p *connPool) keyPoolLocked(key poolKey) *keyPool {
	kp := p.keys[key]
	if kp == nil {
		kp = &keyPool{}
		p.keys[key] = kp
	}
	return kp
}

// errPoolBusy: in poolWaitTimeout wurde keine Verbindung frei.
var errPoolBusy = apiError{status: http.StatusTooManyRequests, code: "mail_busy"}

// acquire liefert eine Verbindung. Sind schon zwei unterwegs, wartet es in einer Schlange, bis
// eine frei wird: höchstens p.wait (dann errPoolBusy) und nie über das Ende des Kontexts hinaus.
// Während des Wartens hält es keine Sperre. Eine Anfrage holt nie zwei Verbindungen zugleich
// (sonst könnten sich zwei Anfragen gegenseitig blockieren).
func (p *connPool) acquire(ctx context.Context, key poolKey) (*pconn, error) {
	return p.acquireSlot(ctx, key, false)
}

// acquireBackground ist acquire für Vorausladen: es nimmt eine Verbindung nur, wenn keine andere
// des Schlüssels in Gebrauch ist, und lässt wartenden Anfragen der Oberfläche den Vortritt. So
// bleibt immer eine für die Oberfläche frei (Liste, Öffnen), und Vorausladen staut sie nie (Hänger
// am 2026-12-03: GET /messages wartete über 30 s). Es wartet wie acquire höchstens p.wait.
func (p *connPool) acquireBackground(ctx context.Context, key poolKey) (*pconn, error) {
	return p.acquireSlot(ctx, key, true)
}

func (p *connPool) acquireSlot(ctx context.Context, key poolKey, background bool) (*pconn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p.mu.Lock()
	kp := p.keyPoolLocked(key)
	if kp.canTake(background) && !kp.queuedAhead(background) {
		kp.inUse++
		p.mu.Unlock()
		return p.take(ctx, key, kp)
	}
	w := &poolWaiter{ch: make(chan struct{}), background: background}
	kp.waiters = append(kp.waiters, w)
	p.mu.Unlock()

	t := time.NewTimer(p.wait)
	defer t.Stop()
	var err error
	select {
	case <-w.ch:
	case <-ctx.Done():
		err = ctx.Err()
	case <-t.C:
		err = errPoolBusy
	}
	if err != nil {
		p.mu.Lock()
		if !w.granted {
			kp.removeWaiter(w)
			p.mu.Unlock()
			return nil, err
		}
		// Gleichzeitig mit dem Ende der Frist vergeben: bei abgebrochener Anfrage zurückgeben,
		// sonst den Platz nutzen.
		if ctx.Err() != nil {
			kp.inUse--
			kp.grantLocked()
			p.mu.Unlock()
			return nil, ctx.Err()
		}
		p.mu.Unlock()
	}
	return p.take(ctx, key, kp)
}

// giveBack gibt einen Platz ohne Verbindung zurück (Aufbau gescheitert) und weckt Wartende.
func (p *connPool) giveBack(kp *keyPool) {
	p.mu.Lock()
	kp.inUse--
	kp.grantLocked()
	p.mu.Unlock()
}

// take liefert nach belegtem Platz eine unbenutzte oder neue Verbindung.
func (p *connPool) take(ctx context.Context, key poolKey, kp *keyPool) (*pconn, error) {
	tr := traceFrom(ctx)
	now := p.now()
	p.mu.Lock()
	for len(kp.idle) > 0 {
		pc := kp.idle[len(kp.idle)-1]
		kp.idle = kp.idle[:len(kp.idle)-1]
		if now.Sub(pc.created) >= poolMaxAge {
			go pc.client.Close()
			continue
		}
		if now.Sub(pc.lastUsed) < poolProbeAfter {
			p.mu.Unlock()
			pc.reused, pc.tr = true, tr
			return pc, nil
		}
		// Länger unbenutzt: erst prüfen, ob die Leitung noch steht.
		p.mu.Unlock()
		start := time.Now()
		err := p.probe(pc.client)
		tr.add(&tr.probeNS, time.Since(start))
		if err == nil {
			pc.reused, pc.tr = true, tr
			return pc, nil
		}
		go pc.client.Close()
		p.mu.Lock()
	}
	p.mu.Unlock()
	start := time.Now()
	client, err := p.dial(ctx, key)
	if tr != nil {
		tr.dials.Add(1)
		tr.add(&tr.dialNS, time.Since(start))
	}
	if err != nil {
		p.giveBack(kp)
		return nil, err
	}
	return &pconn{client: client, created: now, lastUsed: now, tr: tr}, nil
}

// dropIdle schließt alle unbenutzten Verbindungen eines Schlüssels (nach einer toten Leitung sind
// die anderen meist auch tot).
func (p *connPool) dropIdle(key poolKey) {
	p.mu.Lock()
	var old []*pconn
	if kp := p.keys[key]; kp != nil {
		old = kp.idle
		kp.idle = nil
	}
	p.mu.Unlock()
	for _, pc := range old {
		go pc.client.Close()
	}
}

// release gibt die Verbindung zurück; broken (Fehler auf der Leitung) schließt sie.
func (p *connPool) release(key poolKey, pc *pconn, broken bool) {
	now := p.now()
	p.mu.Lock()
	kp := p.keyPoolLocked(key)
	if broken || p.closed || now.Sub(pc.created) >= poolMaxAge {
		go pc.client.Close()
	} else {
		pc.lastUsed = now
		pc.tr = nil
		kp.idle = append(kp.idle, pc)
	}
	kp.inUse--
	kp.grantLocked()
	p.mu.Unlock()
}

// sweep schließt unbenutzte und zu alte Verbindungen.
func (p *connPool) sweep() {
	now := p.now()
	var old []*pconn
	p.mu.Lock()
	for key, kp := range p.keys {
		keep := kp.idle[:0]
		for _, pc := range kp.idle {
			if p.closed || now.Sub(pc.lastUsed) >= poolIdleFor || now.Sub(pc.created) >= poolMaxAge {
				old = append(old, pc)
			} else {
				keep = append(keep, pc)
			}
		}
		kp.idle = keep
		if len(kp.idle) == 0 && kp.inUse == 0 && len(kp.waiters) == 0 {
			delete(p.keys, key)
		}
	}
	p.mu.Unlock()
	for _, pc := range old {
		pc.client.Logout().Wait()
		pc.client.Close()
	}
}

func (p *connPool) janitor(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			p.mu.Lock()
			p.closed = true
			p.mu.Unlock()
			p.sweep()
			return
		case <-t.C:
			p.sweep()
		}
	}
}

// idleCount ist für Tests.
func (p *connPool) idleCount(key poolKey) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	if kp := p.keys[key]; kp != nil {
		return len(kp.idle)
	}
	return 0
}

// withConn führt fn mit einer Verbindung aus. Scheitert fn mit einem Fehler, der nicht vom
// Server als Antwort kam (Leitung, Frist), wird die Verbindung verworfen.
func (m *Module) withConn(ctx context.Context, key poolKey, fn func(pc *pconn) error) error {
	_, err := m.useConn(ctx, key, false, fn)
	return err
}

// withReadConn ist withConn für Anfragen, die nur lesen (oder deren Wiederholung nichts schadet,
// etwa \Seen setzen): scheitert eine schon benutzte Verbindung an der Leitung (Server hat sie
// geschlossen, Unterbrechung), wird fn einmal mit einer neuen Verbindung wiederholt.
func (m *Module) withReadConn(ctx context.Context, key poolKey, fn func(pc *pconn) error) error {
	reused, err := m.useConn(ctx, key, false, fn)
	if err == nil || !reused || isServerReply(err) || ctx.Err() != nil {
		return err
	}
	if tr := traceFrom(ctx); tr != nil {
		tr.retries.Add(1)
	}
	m.pool.dropIdle(key)
	_, err = m.useConn(ctx, key, false, fn)
	return err
}

// withBackgroundConn ist withConn für Vorausladen: nimmt eine Verbindung nur, wenn keine andere in
// Gebrauch ist, und wartet darauf höchstens poolWaitTimeout (acquireBackground).
func (m *Module) withBackgroundConn(ctx context.Context, key poolKey, fn func(pc *pconn) error) error {
	_, err := m.useConn(ctx, key, true, fn)
	return err
}

// useConn liefert zusätzlich, ob die Verbindung schon vorher benutzt war (für withReadConn).
func (m *Module) useConn(ctx context.Context, key poolKey, background bool, fn func(pc *pconn) error) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	var pc *pconn
	var err error
	tr := traceFrom(ctx)
	start := time.Now()
	var before int64
	if tr != nil {
		before = tr.dialNS.Load() + tr.probeNS.Load()
	}
	if background {
		pc, err = m.pool.acquireBackground(ctx, key)
	} else {
		pc, err = m.pool.acquire(ctx, key)
	}
	if tr != nil {
		tr.account.Store(key.account)
		tr.conns.Add(1)
		// Warten auf einen Platz, ohne Aufbau und Prüfung der Verbindung.
		tr.add(&tr.waitNS, time.Since(start)-time.Duration(tr.dialNS.Load()+tr.probeNS.Load()-before))
	}
	if err != nil {
		return false, err
	}
	// Bricht die Anfrage ab, darf die Verbindung nicht mitten in einer Antwort hängen bleiben:
	// dann wird sie geschlossen statt zurückgegeben.
	done := make(chan struct{})
	broken := false
	var mu sync.Mutex
	go func() {
		select {
		case <-ctx.Done():
			mu.Lock()
			broken = true
			mu.Unlock()
			pc.client.Close()
		case <-done:
		}
	}()
	err = fn(pc)
	close(done)
	mu.Lock()
	if err != nil && !isServerReply(err) {
		broken = true
	}
	b := broken
	mu.Unlock()
	reused := pc.reused
	m.pool.release(key, pc, b)
	return reused, err
}

// isServerReply sagt, ob der Fehler eine ordentliche Antwort des Servers ist (NO, BAD); dann
// bleibt die Verbindung brauchbar.
func isServerReply(err error) bool {
	var ie *imap.Error
	if ok := asIMAPError(err, &ie); ok {
		return true
	}
	var ae apiError
	return asAPIError(err, &ae)
}

// selectFolder wählt den Ordner, wenn er nicht schon gewählt ist; fresh wählt ihn in jedem Fall
// neu (frische Zahlen für die Liste).
func selectFolder(pc *pconn, folder string, fresh bool) (*imap.SelectData, error) {
	if !fresh && pc.folder == folder && pc.sel != nil {
		return pc.sel, nil
	}
	pc.folder, pc.sel = "", nil
	start := time.Now()
	data, err := pc.client.Select(folder, nil).Wait()
	pc.tr.addSelect(time.Since(start))
	if err != nil {
		return nil, err
	}
	pc.folder, pc.sel = folder, data
	return data, nil
}
