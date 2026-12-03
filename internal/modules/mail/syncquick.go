package mail

import (
	"context"
	"sort"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// Schneller Abgleich eines Ordners. Der volle Abgleich (syncFolder) holt UIDs und Markierungen
// der neuesten 5000 Mails, bei jeder ersten Seite und nach jeder Meldung über IDLE (gemessen:
// 3000 Mails, 100 KB, etwa 0,3 s bei 2 MB/s). Meist hat sich aber nur wenig geändert:
//
//   - gleiche UIDVALIDITY, gleiches UIDNEXT, gleiche Zahl: keine Mail kam dazu, keine fiel weg;
//     nur die Markierungen der neuesten quickFlagWindow werden aufgefrischt.
//   - UIDNEXT und Zahl gestiegen, und die neuen UIDs (UID FETCH <altes UIDNEXT>:*) erklären den
//     Zuwachs genau: es fiel keine weg; die neuen kommen samt Kopfdaten im selben Rundlauf.
//
// In allen anderen Fällen (weggefallene Mails, unbekannter Stand) und spätestens alle
// quickFullEvery gleicht der volle Abgleich ab; er frischt auch die Markierungen älterer Mails
// auf. Nach eigenem Löschen und Verschieben zählt dropCached den Stand mit herunter, damit der
// schnelle Weg danach weiter passt. Den Zeitpunkt des letzten vollen Abgleichs hält nur der
// Arbeitsspeicher; nach einem Neustart gleicht der erste Abgleich voll ab.
const (
	quickFlagWindow = 500
	quickFullEvery  = 5 * time.Minute
)

func fullKey(account int64, folder string) string { return itoa(int(account)) + "\x00" + folder }

func (m *Module) recentFull(account int64, folder string) bool {
	m.syncs.mu.Lock()
	defer m.syncs.mu.Unlock()
	at, ok := m.syncs.full[fullKey(account, folder)]
	return ok && m.now().Sub(at) < quickFullEvery
}

func (m *Module) noteFull(account int64, folder string) {
	m.syncs.mu.Lock()
	m.syncs.full[fullKey(account, folder)] = m.now()
	m.syncs.mu.Unlock()
}

type folderState struct {
	validity, next uint32
	messages       int
}

// syncQuick versucht den schnellen Abgleich; done false heißt: voll abgleichen.
func (m *Module) syncQuick(ctx context.Context, pc *pconn, accountID int64, folder string, sel *imap.SelectData, st folderState) (bool, error) {
	n := int(sel.NumMessages)
	next := uint32(sel.UIDNext)
	if next == 0 || st.next == 0 || sel.UIDValidity != st.validity {
		return false, nil
	}
	grew := false
	switch {
	case next == st.next && n == st.messages:
	case next > st.next && n > st.messages:
		grew = true
	default:
		return false, nil
	}
	start := time.Now()
	// Beide Abrufe gehen zusammen hinaus (ein Rundlauf).
	var newCmd *imapclient.FetchCommand
	if grew {
		var us imap.UIDSet
		us.AddRange(imap.UID(st.next), 0)
		newCmd = (pc.client.Fetch(us, &imap.FetchOptions{
			UID: true, Flags: true, Envelope: true, InternalDate: true, RFC822Size: true,
			BodyStructure: &imap.FetchItemBodyStructure{},
		}))
	}
	var flagCmd *imapclient.FetchCommand
	if n > 0 {
		var seq imap.SeqSet
		seq.AddRange(uint32(max(1, n-quickFlagWindow+1)), uint32(n))
		flagCmd = (pc.client.Fetch(seq, &imap.FetchOptions{UID: true, Flags: true}))
	}
	var fresh []Header
	if newCmd != nil {
		msgs, err := newCmd.Collect()
		if err != nil {
			if flagCmd != nil {
				flagCmd.Collect()
			}
			return false, err
		}
		for _, msg := range msgs {
			if uint32(msg.UID) < st.next {
				continue // "*" liefert die letzte Mail, auch wenn sie älter ist
			}
			fresh = append(fresh, headerFrom(headerSource{uid: msg.UID, flags: msg.Flags, env: msg.Envelope,
				internal: msg.InternalDate, size: msg.RFC822Size, bs: msg.BodyStructure}))
		}
	}
	window := map[imap.UID][]imap.Flag{}
	minUID := imap.UID(0)
	if flagCmd != nil {
		msgs, err := flagCmd.Collect()
		if err != nil {
			return false, err
		}
		for _, msg := range msgs {
			window[msg.UID] = msg.Flags
			if minUID == 0 || msg.UID < minUID {
				minUID = msg.UID
			}
		}
	}
	pc.tr.addFetch(time.Since(start), 0)
	if st.messages+len(fresh) != n || len(window) != min(n, quickFlagWindow) {
		return false, nil
	}
	isNew := map[imap.UID]bool{}
	for _, h := range fresh {
		isNew[imap.UID(h.UID)] = true
	}
	// Bekannte Einträge im Fenster lesen (erst alle Zeilen, dann schreiben).
	type known struct{ seen, flagged, answered bool }
	cached := map[imap.UID]known{}
	rows, err := m.db.QueryContext(ctx, "SELECT uid, seen, flagged, answered FROM mail_headers WHERE mailbox_id = ? AND folder = ? AND uid >= ?",
		accountID, folder, uint32(minUID))
	if err != nil {
		return false, err
	}
	for rows.Next() {
		var uid uint32
		var k known
		if err := rows.Scan(&uid, &k.seen, &k.flagged, &k.answered); err != nil {
			rows.Close()
			return false, err
		}
		cached[imap.UID(uid)] = k
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return false, err
	}
	for uid := range window {
		if _, ok := cached[uid]; !ok && !isNew[uid] {
			return false, nil // der Zwischenspeicher kennt eine Mail nicht: voll abgleichen
		}
	}
	for uid := range cached {
		if _, ok := window[uid]; !ok {
			return false, nil // gespeichert, aber nicht mehr da
		}
	}
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	uids := make([]imap.UID, 0, len(window))
	for uid := range window {
		uids = append(uids, uid)
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
	for _, uid := range uids {
		k, ok := cached[uid]
		if !ok {
			continue
		}
		flags := window[uid]
		seen, flagged, answered := hasFlag(flags, imap.FlagSeen), hasFlag(flags, imap.FlagFlagged), hasFlag(flags, imap.FlagAnswered)
		if seen != k.seen || flagged != k.flagged || answered != k.answered {
			if _, err := tx.ExecContext(ctx, "UPDATE mail_headers SET seen = ?, flagged = ?, answered = ? WHERE mailbox_id = ? AND folder = ? AND uid = ?",
				seen, flagged, answered, accountID, folder, uint32(uid)); err != nil {
				return false, err
			}
		}
	}
	for _, h := range fresh {
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO mail_headers(mailbox_id, folder, uid, from_name, from_addr, to_text,
			subject, sent_at, size, seen, flagged, answered, attachment) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			accountID, folder, h.UID, h.FromName, h.FromAddr, h.To, h.Subject, h.Date, h.Size, h.Seen, h.Flagged, h.Answered, h.Attachment); err != nil {
			return false, err
		}
	}
	if len(fresh) > 0 {
		// Wie beim vollen Abgleich höchstens die neuesten maxCachedHeaders.
		if _, err := tx.ExecContext(ctx, `DELETE FROM mail_headers WHERE mailbox_id = ? AND folder = ? AND uid < (
			SELECT uid FROM mail_headers WHERE mailbox_id = ? AND folder = ? ORDER BY uid DESC LIMIT 1 OFFSET ?)`,
			accountID, folder, accountID, folder, maxCachedHeaders-1); err != nil {
			return false, err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE mail_folder_state SET uidnext = ?, messages = ?, synced_at = ? WHERE mailbox_id = ? AND folder = ?`,
		next, n, m.now().Unix(), accountID, folder); err != nil {
		return false, err
	}
	return true, tx.Commit()
}
