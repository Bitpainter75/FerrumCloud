package backup

import (
	"context"
	"errors"
	"time"
)

// Vorausladen der Archivlisten (Patrick, 2026-12-03): etwa eine Minute nach dem Start und nach
// jedem Aufruf, der eine Liste ungültig gemacht hat, holt FerrumNix fehlende oder zu alte
// Listen, damit die Seite Archive sofort steht. Nur ein Repository zur Zeit (Storage Boxen
// erlauben wenige SSH-Verbindungen zugleich), mit Pause dazwischen; Repositorys mit laufendem
// Aufruf werden übersprungen. Will ein Lauf das Repository, bricht das Vorausladen ab und gibt
// die Sperre frei (lockRepo, tryLockRepo). Archivinhalte werden nie vorausgeladen. Fehler nur ins
// Log, ohne Meldung von Borg (sie kann Pfade tragen), und ein Repository mit Fehler erst nach
// einer Stunde wieder.

const prefetchRetryAfter = time.Hour

// prefetchJob ist ein laufendes Vorausladen auf einem Repository.
type prefetchJob struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// kickPrefetch stößt einen Durchgang an, ohne zu warten.
func (m *Module) kickPrefetch() {
	if m.prefetchKick == nil {
		return
	}
	select {
	case m.prefetchKick <- struct{}{}:
	default:
	}
}

// preemptPrefetch bricht ein Vorausladen auf der Adresse ab; der Kanal schließt, sobald es die
// Sperre freigegeben hat. nil: es läuft keins.
func (m *Module) preemptPrefetch(url string) chan struct{} {
	m.mu.Lock()
	j := m.prefetchJobs[url]
	m.mu.Unlock()
	if j == nil {
		return nil
	}
	j.cancel()
	return j.done
}

// prefetchRunning nennt ein laufendes Vorausladen auf der Adresse (oder nil).
func (m *Module) prefetchRunning(url string) chan struct{} {
	m.mu.Lock()
	defer m.mu.Unlock()
	if j := m.prefetchJobs[url]; j != nil {
		return j.done
	}
	return nil
}

func (m *Module) prefetchLoop(ctx context.Context) {
	wait := time.NewTimer(m.prefetchDelay)
	defer wait.Stop()
	select {
	case <-ctx.Done():
		return
	case <-wait.C:
	}
	for {
		m.prefetchPass(ctx)
		every := time.NewTimer(m.prefetchEvery)
		select {
		case <-ctx.Done():
			every.Stop()
			return
		case <-m.prefetchKick:
		case <-every.C:
		}
		every.Stop()
		// Kurz warten: ein Lauf mit mehreren Repositorys nimmt gleich das nächste.
		select {
		case <-ctx.Done():
			return
		case <-time.After(m.prefetchPause):
		}
	}
}

// prefetchPass holt nacheinander jede fehlende oder zu alte Liste.
func (m *Module) prefetchPass(ctx context.Context) {
	repos, err := m.listRepos(ctx)
	if err != nil {
		return
	}
	fetched := false
	for _, repo := range repos {
		if ctx.Err() != nil {
			return
		}
		if _, ok := m.cachedArchives(repo); ok {
			continue
		}
		m.mu.Lock()
		failed := m.prefetchFailed[repo.ID]
		m.mu.Unlock()
		if !failed.IsZero() && m.now().Sub(failed) < prefetchRetryAfter {
			continue
		}
		if fetched {
			select {
			case <-ctx.Done():
				return
			case <-time.After(m.prefetchPause):
			}
		}
		if m.prefetchRepo(ctx, repo) {
			fetched = true
		}
	}
}

// prefetchRepo holt die Liste eines Repositorys, wenn es gerade frei ist. true: Borg lief.
func (m *Module) prefetchRepo(ctx context.Context, repo Repository) bool {
	acc, err := m.repoAccess(ctx, repo.ID)
	if err != nil {
		return false
	}
	ch := m.repoChan(repo.URL)
	select {
	case ch <- struct{}{}:
	default:
		return false // läuft gerade etwas: nächstes Mal
	}
	jctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	j := &prefetchJob{cancel: cancel, done: make(chan struct{})}
	m.mu.Lock()
	m.prefetchJobs[repo.URL] = j
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.prefetchJobs, repo.URL)
		m.mu.Unlock()
		cancel()
		<-ch
		close(j.done)
	}()
	// Die Liste kann inzwischen jemand anderes geholt haben.
	if _, ok := m.cachedArchives(repo); ok {
		return false
	}
	list, err := m.fetchArchives(jctx, acc)
	if err != nil {
		if jctx.Err() != nil {
			return true // abgebrochen: ein Lauf wollte das Repository
		}
		code, msgid := "borg_failed", ""
		var ae apiError
		if errors.As(err, &ae) {
			code, msgid = ae.code, ae.msgid
		}
		attrs := []any{"repo", repo.ID, "error", code}
		if msgid != "" {
			// Kennung der Meldung von Borg (etwa LockTimeout, Repository.DoesNotExist).
			attrs = append(attrs, "msgid", msgid)
		}
		m.log.Warn("backup: prefetch archive list failed", attrs...)
		m.mu.Lock()
		m.prefetchFailed[repo.ID] = m.now()
		m.mu.Unlock()
		return true
	}
	m.mu.Lock()
	delete(m.prefetchFailed, repo.ID)
	m.mu.Unlock()
	m.storeArchives(repo, list)
	return true
}
