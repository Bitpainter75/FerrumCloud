package mail

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"sync"
)

// Neue Mails sofort: die Ablage hält je Postfach eine IDLE-Verbindung auf den Posteingang und
// meldet jede Änderung (neue, gelöschte, anders markierte Mail) über MailChanged. Dann gelten die
// zwischengespeicherte Zahl der ungelesenen und die erste Seite der Liste nicht mehr, und ein
// Zähler steigt. Die Oberfläche fragt GET /changes?since=<stand> alle paar Sekunden; die Antwort
// kommt ohne IMAP sofort und nennt die geänderten Postfächer sowie die, für die IDLE läuft. Für
// die anderen bleibt es beim Abfragen jede Minute.

// Idle ist der Teil der Ablage, der die IDLE-Verbindungen hält.
type Idle interface {
	// NoteMailActivity: das Konto nutzt die App; seine Verbindungen bleiben noch eine Weile.
	NoteMailActivity(userID int64)
	// MailIdleAccounts: für welche Postfächer des Kontos gerade IDLE auf den Posteingang läuft.
	MailIdleAccounts(userID int64) map[int64]bool
	// MailClientActive: hat das Konto die App in den letzten 15 Minuten genutzt?
	MailClientActive(userID int64) bool
}

// SetIdle verbindet das Modul mit den IDLE-Verbindungen der Ablage.
func (m *Module) SetIdle(i Idle) { m.idle = i }

// changeLog hält je Konto und Postfach den Stand der letzten Änderung. Der Zähler beginnt bei der
// Startzeit in Millisekunden, damit ein Stand von vor einem Neustart nie größer ist als ein neuer.
type changeLog struct {
	mu  sync.Mutex
	seq int64
	acc map[int64]map[int64]int64 // Konto -> Postfach -> Stand
}

func (c *changeLog) bump(owner, account int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seq++
	if c.acc[owner] == nil {
		c.acc[owner] = map[int64]int64{}
	}
	c.acc[owner][account] = c.seq
}

// since nennt den aktuellen Stand und die Postfächer des Kontos, die sich danach geändert haben.
func (c *changeLog) since(owner, since int64) (int64, []int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := []int64{}
	for id, v := range c.acc[owner] {
		if v > since {
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return c.seq, out
}

// MailChanged nimmt eine Meldung der Ablage an: Zwischenspeicher verwerfen, Stand erhöhen.
func (m *Module) MailChanged(owner, account int64) {
	m.unreadMu.Lock()
	delete(m.unread, owner)
	m.unreadMu.Unlock()
	// Die erste Seite gleicht ohnehin immer ab; synced_at 0 lässt auch die Kachel der Übersicht
	// sofort neu abgleichen.
	m.db.ExecContext(context.Background(), "UPDATE mail_folder_state SET synced_at = 0 WHERE mailbox_id = ? AND folder = 'INBOX'", account)
	// Laufende und eben fertige Abgleiche gelten nicht mehr (sync.go).
	m.syncs.invalidate(account)
	m.changes.bump(owner, account)
	// Neue Mails gleich vorab holen (prefetch.go), weil man sie vermutlich als erstes ansieht.
	m.schedulePrefetch(owner, account)
}

// noteActivity hält die IDLE-Verbindungen des Kontos am Leben.
func (m *Module) noteActivity(r *http.Request) {
	if m.idle != nil {
		m.idle.NoteMailActivity(currentUser(r).ID)
	}
}

// handleChanges: GET /changes?since=<stand>. Ohne since nur der Stand. idle nennt je eigenem
// Postfach, ob Änderungen sofort gemeldet werden.
func (m *Module) handleChanges(w http.ResponseWriter, r *http.Request) {
	var since int64
	if q := r.URL.Query().Get("since"); q != "" {
		v, err := strconv.ParseInt(q, 10, 64)
		if err != nil || v < 0 {
			m.fail(w, r, badRequest("invalid_since"))
			return
		}
		since = v
	}
	u := currentUser(r)
	m.noteActivity(r)
	version, changed := m.changes.since(u.ID, since)
	if since == 0 {
		changed = []int64{}
	}
	idle := map[string]bool{}
	if m.idle != nil && m.accounts != nil {
		on := m.idle.MailIdleAccounts(u.ID)
		list, err := m.accounts.MailAccounts(r.Context(), u.ID)
		if err != nil {
			m.fail(w, r, err)
			return
		}
		for _, a := range list {
			idle[strconv.FormatInt(a.ID, 10)] = on[a.ID]
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version": version,
		"changed": changed,
		// since größer als der Stand: der Server wurde neu gestartet, alles neu laden.
		"reset": since > version,
		"idle":  idle,
	})
}
