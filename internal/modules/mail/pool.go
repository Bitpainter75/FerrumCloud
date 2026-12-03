package mail

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// Verbindungen zum IMAP-Server: höchstens zwei je Konto und Postfach, unbenutzte schließt der
// Hausmeister nach fünf Minuten. Ohne offene Mail-Seite gibt es also nach kurzer Zeit keine
// Verbindung mehr. Eine Verbindung lebt höchstens acht Minuten, weil der Mailabruf ihr beim
// Aufbau eine Frist von zehn Minuten setzt (mailRunTimeout im Modul files).
const (
	poolPerKey  = 2
	poolIdleFor = 5 * time.Minute
	poolMaxAge  = 8 * time.Minute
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
}

type keyPool struct {
	sem  chan struct{}
	idle []*pconn
}

type connPool struct {
	mu     sync.Mutex
	keys   map[poolKey]*keyPool
	dial   func(ctx context.Context, key poolKey) (*imapclient.Client, error)
	now    func() time.Time
	closed bool
}

func newConnPool(dial func(ctx context.Context, key poolKey) (*imapclient.Client, error)) *connPool {
	return &connPool{keys: map[poolKey]*keyPool{}, dial: dial, now: time.Now}
}

func (p *connPool) keyPool(key poolKey) *keyPool {
	p.mu.Lock()
	defer p.mu.Unlock()
	kp := p.keys[key]
	if kp == nil {
		kp = &keyPool{sem: make(chan struct{}, poolPerKey)}
		p.keys[key] = kp
	}
	return kp
}

// acquire liefert eine Verbindung; sind schon zwei unterwegs, wartet es (höchstens bis zum Ende
// des Kontexts).
func (p *connPool) acquire(ctx context.Context, key poolKey) (*pconn, error) {
	kp := p.keyPool(key)
	select {
	case kp.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return p.take(ctx, key, kp)
}

// errPoolBusy: für Arbeit im Hintergrund ist gerade keine Verbindung frei.
var errPoolBusy = apiError{status: http.StatusTooManyRequests, code: "mail_busy"}

// acquireBackground ist acquire für Vorausladen: es wartet nie und nimmt eine Verbindung nur,
// wenn keine andere des Schlüssels in Gebrauch ist. So bleibt immer eine für Anfragen der
// Oberfläche frei (Liste, Öffnen), und Vorausladen staut sie nie (Hänger am 2026-12-03:
// GET /messages wartete über 30 s).
func (p *connPool) acquireBackground(ctx context.Context, key poolKey) (*pconn, error) {
	kp := p.keyPool(key)
	select {
	case kp.sem <- struct{}{}:
	default:
		return nil, errPoolBusy
	}
	if len(kp.sem) > 1 {
		<-kp.sem
		return nil, errPoolBusy
	}
	return p.take(ctx, key, kp)
}

// take liefert nach belegtem Platz eine unbenutzte oder neue Verbindung.
func (p *connPool) take(ctx context.Context, key poolKey, kp *keyPool) (*pconn, error) {
	now := p.now()
	p.mu.Lock()
	for len(kp.idle) > 0 {
		pc := kp.idle[len(kp.idle)-1]
		kp.idle = kp.idle[:len(kp.idle)-1]
		if now.Sub(pc.created) < poolMaxAge {
			p.mu.Unlock()
			return pc, nil
		}
		go pc.client.Close()
	}
	p.mu.Unlock()
	client, err := p.dial(ctx, key)
	if err != nil {
		<-kp.sem
		return nil, err
	}
	return &pconn{client: client, created: now, lastUsed: now}, nil
}

// release gibt die Verbindung zurück; broken (Fehler auf der Leitung) schließt sie.
func (p *connPool) release(key poolKey, pc *pconn, broken bool) {
	kp := p.keyPool(key)
	now := p.now()
	p.mu.Lock()
	if broken || p.closed || now.Sub(pc.created) >= poolMaxAge {
		p.mu.Unlock()
		go pc.client.Close()
	} else {
		pc.lastUsed = now
		kp.idle = append(kp.idle, pc)
		p.mu.Unlock()
	}
	<-kp.sem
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
		if len(kp.idle) == 0 && len(kp.sem) == 0 {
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
	return m.useConn(ctx, key, false, fn)
}

// withBackgroundConn ist withConn für Vorausladen: ohne freie Verbindung sofort errPoolBusy
// (acquireBackground).
func (m *Module) withBackgroundConn(ctx context.Context, key poolKey, fn func(pc *pconn) error) error {
	return m.useConn(ctx, key, true, fn)
}

func (m *Module) useConn(ctx context.Context, key poolKey, background bool, fn func(pc *pconn) error) error {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	var pc *pconn
	var err error
	if background {
		pc, err = m.pool.acquireBackground(ctx, key)
	} else {
		pc, err = m.pool.acquire(ctx, key)
	}
	if err != nil {
		return err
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
	m.pool.release(key, pc, b)
	return err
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
	data, err := pc.client.Select(folder, nil).Wait()
	if err != nil {
		return nil, err
	}
	pc.folder, pc.sel = folder, data
	return data, nil
}
