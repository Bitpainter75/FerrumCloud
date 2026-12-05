package mail

import (
	"context"
	"sync"
)

// Zahl am Symbol der installierten App: ungelesene Mails im Posteingang aller eigenen Postfächer
// mit Mail-Client. Für Push-Nachrichten fragt der Server nie den IMAP-Server (das würde jede
// Nachricht verzögern), sondern nimmt je Postfach den zuletzt bekannten Stand:
//   - die Zahl aus STATUS der letzten Abfrage von /unread, solange seitdem keine Änderung des
//     Postfachs gemeldet wurde (IDLE, eigene Aktionen; changeLog),
//   - sonst den Zwischenspeicher der Kopfdaten des Posteingangs, wenn er abgeglichen ist und alle
//     Mails des Ordners umfasst,
//   - sonst ist der Stand unbekannt, und es gibt keine Zahl.

// statusSeen ist die zuletzt über STATUS gelesene Zahl eines Postfachs mit dem Stand des
// Änderungszählers, der beim Lesen galt.
type statusSeen struct {
	unseen  int
	version int64
}

type badgeState struct {
	mu   sync.Mutex
	seen map[int64]map[int64]statusSeen // Konto -> Postfach -> letzter Stand
}

func (b *badgeState) put(owner, account int64, s statusSeen) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.seen == nil {
		b.seen = map[int64]map[int64]statusSeen{}
	}
	if b.seen[owner] == nil {
		b.seen[owner] = map[int64]statusSeen{}
	}
	b.seen[owner][account] = s
}

func (b *badgeState) get(owner, account int64) (statusSeen, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	s, ok := b.seen[owner][account]
	return s, ok
}

// drop vergisst die Stände eines Kontos (eigene Aktionen wie Markieren, Verschieben, Löschen).
func (b *badgeState) drop(owner int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.seen, owner)
}

// version nennt den Stand der letzten Änderung eines Postfachs (0: keine seit dem Start).
func (c *changeLog) version(owner, account int64) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.acc[owner][account]
}

// CachedUnread liefert die Zahl der ungelesenen Mails im Posteingang aller eigenen Postfächer mit
// Mail-Client aus zwischengespeicherten Ständen, ohne IMAP. ok ist false, wenn der Stand eines
// Postfachs unbekannt ist. Ohne Postfach ist die Zahl 0.
func (m *Module) CachedUnread(ctx context.Context, userID int64) (int, bool) {
	if m.accounts == nil {
		return 0, false
	}
	list, err := m.accounts.MailAccounts(ctx, userID)
	if err != nil {
		return 0, false
	}
	total := 0
	for _, a := range list {
		if s, ok := m.badge.get(userID, a.ID); ok && s.version == m.changes.version(userID, a.ID) {
			total += s.unseen
			continue
		}
		n, ok := m.headerUnread(ctx, a.ID)
		if !ok {
			return 0, false
		}
		total += n
	}
	return total, true
}

// headerUnread zählt die ungelesenen im Zwischenspeicher der Kopfdaten des Posteingangs. Er gilt
// nur, wenn er abgeglichen ist (synced_at, eine Meldung über IDLE setzt es auf 0) und den ganzen
// Ordner umfasst (höchstens maxCachedHeaders Mails).
func (m *Module) headerUnread(ctx context.Context, account int64) (int, bool) {
	var messages, syncedAt int64
	err := m.db.QueryRowContext(ctx, "SELECT messages, synced_at FROM mail_folder_state WHERE mailbox_id = ? AND folder = 'INBOX'",
		account).Scan(&messages, &syncedAt)
	if err != nil || syncedAt == 0 || messages > maxCachedHeaders {
		return 0, false
	}
	var n int
	if err := m.db.QueryRowContext(ctx, "SELECT count(*) FROM mail_headers WHERE mailbox_id = ? AND folder = 'INBOX' AND seen = 0",
		account).Scan(&n); err != nil {
		return 0, false
	}
	return n, true
}
