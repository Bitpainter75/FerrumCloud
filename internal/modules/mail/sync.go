package mail

import (
	"context"
	"sync"
	"time"
)

// Abgleich eines Ordners (syncFolder) ohne Stau: gleichzeitige Anfragen für denselben Ordner
// (Liste, Kachel der Übersicht, Vorausladen nach einer Meldung von IDLE) teilen sich einen Lauf,
// statt nacheinander je eine der zwei Verbindungen (pool.go) zu belegen. Ein Lauf, der gerade
// fertig wurde (listFreshFor), gilt für weitere Anfragen noch. Eine Meldung über IDLE
// (MailChanged) macht laufende und fertige Läufe des Postfachs ungültig: wer danach fragt,
// bekommt einen neuen Lauf.
//
// Der Lauf hängt nicht an der Anfrage, die ihn startete (eigener Kontext mit opTimeout): bricht
// sie ab, läuft er für die anderen weiter. Wer einen Zwischenspeicher hat, wartet höchstens
// syncSoftWait und bekommt dann die gespeicherte Liste (syncing in der Antwort); ist der Lauf
// danach fertig, steigt der Stand der Änderungen (changes.go), und die Oberfläche lädt nach.
const (
	listFreshFor = 3 * time.Second
	syncSoftWait = 2 * time.Second
)

type syncKey struct {
	key    poolKey
	folder string
}

type syncFlight struct {
	done      chan struct{}
	gen       uint64
	total     int
	err       error
	abandoned bool // ein Wartender ging vorher mit der gespeicherten Liste
}

type syncMark struct {
	at  time.Time
	gen uint64
}

type folderSyncs struct {
	mu      sync.Mutex
	flights map[syncKey]*syncFlight
	last    map[syncKey]syncMark
	gen     map[int64]uint64     // je Postfach, steigt mit jeder Meldung über IDLE
	full    map[string]time.Time // letzter voller Abgleich je Postfach und Ordner (syncquick.go)
	wg      sync.WaitGroup
	// runs zählt die gestarteten Läufe (für Tests).
	runs int
}

func newFolderSyncs() *folderSyncs {
	return &folderSyncs{flights: map[syncKey]*syncFlight{}, last: map[syncKey]syncMark{}, gen: map[int64]uint64{}, full: map[string]time.Time{}}
}

// invalidate: ein Postfach hat sich auf dem Server geändert (IDLE) oder durch eigene
// Schreibvorgänge; kein bisheriger Lauf gilt mehr als frisch.
func (s *folderSyncs) invalidate(account int64) {
	s.mu.Lock()
	s.gen[account]++
	s.mu.Unlock()
}

// baseCtx ist der Kontext aus Start (endet beim Herunterfahren), sonst Background.
func (m *Module) baseCtx() context.Context {
	m.prefetch.mu.Lock()
	defer m.prefetch.mu.Unlock()
	if m.prefetch.ctx != nil {
		return m.prefetch.ctx
	}
	return context.Background()
}

// forgetSync: nach eigenen Schreibvorgängen (verschieben, löschen, senden) gilt kein Lauf des
// Postfachs mehr als frisch.
func (m *Module) forgetSync(account int64) { m.syncs.invalidate(account) }

// startSync liefert den Lauf für den Ordner: einen laufenden derselben Generation, sonst einen
// neuen. fresh heißt: ein fertiger Lauf ist jünger als maxAge, es braucht keinen.
func (m *Module) startSync(key poolKey, folder string, maxAge time.Duration) (f *syncFlight, fresh bool) {
	s := m.syncs
	k := syncKey{key, folder}
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.gen[key.account]
	if l, ok := s.last[k]; ok && l.gen == g && maxAge > 0 && m.now().Sub(l.at) < maxAge {
		return nil, true
	}
	prev := s.flights[k]
	if prev != nil && prev.gen == g {
		return prev, false
	}
	f = &syncFlight{done: make(chan struct{}), gen: g}
	s.flights[k] = f
	s.runs++
	s.wg.Add(1)
	go m.runSync(k, f, prev)
	return f, false
}

func (m *Module) runSync(k syncKey, f *syncFlight, prev *syncFlight) {
	s := m.syncs
	defer s.wg.Done()
	base := m.baseCtx()
	// Ein älterer Lauf desselben Ordners (vor der letzten Meldung begonnen) endet erst; zwei
	// Läufe zugleich schrieben nur dasselbe doppelt.
	if prev != nil {
		select {
		case <-prev.done:
		case <-base.Done():
		}
	}
	start := m.now()
	tr := &reqTrace{}
	ctx, cancel := context.WithTimeout(withTrace(base, tr), opTimeout)
	defer cancel()
	var total int
	t0 := time.Now()
	err := m.withReadConn(ctx, k.key, func(pc *pconn) (err error) {
		total, err = m.syncFolder(ctx, pc, k.key.account, k.folder)
		return err
	})
	m.logSync(k.key.account, tr, time.Since(t0), err)
	s.mu.Lock()
	f.total, f.err = total, err
	if err == nil {
		if l, ok := s.last[k]; !ok || !l.at.After(start) {
			s.last[k] = syncMark{at: start, gen: f.gen}
		}
	}
	if s.flights[k] == f {
		delete(s.flights, k)
	}
	abandoned := f.abandoned
	close(f.done)
	s.mu.Unlock()
	// Jemand bekam vorher die gespeicherte Liste: die Oberfläche soll nachladen.
	if abandoned && err == nil {
		m.changes.bump(k.key.user, k.key.account)
	}
}

// syncShared gleicht den Ordner ab oder schließt sich einem laufenden Abgleich an. soft > 0:
// höchstens so lange warten; danach done false, und der Lauf geht im Hintergrund weiter. Ohne
// soft wartet es bis zum Ende des Laufs oder der Anfrage. total ist -1, wenn kein Lauf nötig war
// oder er noch läuft.
func (m *Module) syncShared(ctx context.Context, key poolKey, folder string, maxAge, soft time.Duration) (total int, done bool, err error) {
	f, fresh := m.startSync(key, folder, maxAge)
	if fresh {
		return -1, true, nil
	}
	var timeout <-chan time.Time
	if soft > 0 {
		t := time.NewTimer(soft)
		defer t.Stop()
		timeout = t.C
	}
	select {
	case <-f.done:
		if f.err != nil {
			return 0, true, f.err
		}
		return f.total, true, nil
	case <-timeout:
		m.syncs.mu.Lock()
		select {
		case <-f.done:
			m.syncs.mu.Unlock()
			if f.err != nil {
				return 0, true, f.err
			}
			return f.total, true, nil
		default:
		}
		f.abandoned = true
		m.syncs.mu.Unlock()
		return -1, false, nil
	case <-ctx.Done():
		return 0, true, ctx.Err()
	}
}
