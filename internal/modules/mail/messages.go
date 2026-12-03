package mail

import (
	"context"
	"database/sql"
	"mime"
	"sort"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-message/charset"
)

// Header ist ein Eintrag der Nachrichtenliste.
type Header struct {
	UID        uint32 `json:"uid"`
	Folder     string `json:"folder,omitempty"` // nur bei der Suche über alle Ordner
	FromName   string `json:"fromName"`
	FromAddr   string `json:"fromAddr"`
	To         string `json:"to"`
	Subject    string `json:"subject"`
	Date       int64  `json:"date"`
	Size       int64  `json:"size"`
	Seen       bool   `json:"seen"`
	Flagged    bool   `json:"flagged"`
	Answered   bool   `json:"answered"`
	Attachment bool   `json:"attachment"`
}

var wordDecoder = mime.WordDecoder{CharsetReader: charset.Reader}

// decodeWords löst kodierte Wörter (RFC 2047) auf, die der IMAP-Client mangels Zeichensatz
// stehen ließ.
func decodeWords(s string) string {
	if !strings.Contains(s, "=?") {
		return s
	}
	if d, err := wordDecoder.DecodeHeader(s); err == nil {
		return d
	}
	return s
}

func hasFlag(flags []imap.Flag, f imap.Flag) bool {
	for _, x := range flags {
		if strings.EqualFold(string(x), string(f)) {
			return true
		}
	}
	return false
}

// hasAttachment sagt anhand der Struktur, ob die Mail Anhänge hat: Teile mit Disposition
// "attachment" oder mit Dateinamen, die nicht der Text der Mail sind.
func hasAttachment(bs imap.BodyStructure) bool {
	if bs == nil {
		return false
	}
	found := false
	bs.Walk(func(path []int, part imap.BodyStructure) bool {
		sp, ok := part.(*imap.BodyStructureSinglePart)
		if !ok {
			return true
		}
		if d := sp.Disposition(); d != nil && strings.EqualFold(d.Value, "attachment") {
			found = true
			return false
		}
		mt := strings.ToLower(sp.MediaType())
		if sp.Filename() != "" && mt != "text/plain" && mt != "text/html" && !(strings.HasPrefix(mt, "image/") && sp.ID != "") {
			found = true
			return false
		}
		return true
	})
	return found
}

func headerFrom(buf headerSource) Header {
	h := Header{UID: uint32(buf.uid), Size: buf.size, Date: buf.internal.Unix()}
	h.Seen = hasFlag(buf.flags, imap.FlagSeen)
	h.Flagged = hasFlag(buf.flags, imap.FlagFlagged)
	h.Answered = hasFlag(buf.flags, imap.FlagAnswered)
	if e := buf.env; e != nil {
		h.Subject = decodeWords(e.Subject)
		if len(e.From) > 0 {
			h.FromName = decodeWords(e.From[0].Name)
			h.FromAddr = e.From[0].Addr()
		}
		var to []string
		for _, a := range e.To {
			if a.Name != "" {
				to = append(to, decodeWords(a.Name))
			} else {
				to = append(to, a.Addr())
			}
			if len(to) >= 5 {
				break
			}
		}
		h.To = strings.Join(to, ", ")
		if !e.Date.IsZero() && e.Date.Year() > 1970 {
			h.Date = e.Date.Unix()
		}
	}
	h.Attachment = hasAttachment(buf.bs)
	if len(h.Subject) > 1000 {
		h.Subject = h.Subject[:1000]
	}
	return h
}

type headerSource struct {
	uid      imap.UID
	flags    []imap.Flag
	env      *imap.Envelope
	internal time.Time
	size     int64
	bs       imap.BodyStructure
}

// fetchHeaders holt die Kopfdaten zu UIDs in Portionen; alle Portionen gehen auf einmal hinaus
// (ein Rundlauf statt einer je 200 Mails).
func fetchHeaders(pc *pconn, uids []imap.UID) ([]Header, error) {
	out := make([]Header, 0, len(uids))
	var cmds []*imapclient.FetchCommand
	for start := 0; start < len(uids); start += 200 {
		end := min(start+200, len(uids))
		cmds = append(cmds, pc.client.Fetch(imap.UIDSetNum(uids[start:end]...), &imap.FetchOptions{
			UID: true, Flags: true, Envelope: true, InternalDate: true, RFC822Size: true,
			BodyStructure: &imap.FetchItemBodyStructure{},
		}))
	}
	var firstErr error
	for _, cmd := range cmds {
		msgs, err := cmd.Collect()
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		for _, msg := range msgs {
			out = append(out, headerFrom(headerSource{uid: msg.UID, flags: msg.Flags, env: msg.Envelope,
				internal: msg.InternalDate, size: msg.RFC822Size, bs: msg.BodyStructure}))
		}
	}
	if firstErr != nil {
		return nil, firstErr
	}
	return out, nil
}

// syncFolder gleicht den Zwischenspeicher eines Ordners mit dem Server ab: neue Mails holen,
// verschwundene entfernen, Markierungen auffrischen. Gespeichert werden höchstens die neuesten
// maxCachedHeaders. Liefert die Zahl der Mails im Ordner.
func (m *Module) syncFolder(ctx context.Context, pc *pconn, accountID int64, folder string) (int, error) {
	sel, err := selectFolder(pc, folder, true)
	if err != nil {
		return 0, err
	}
	var st folderState
	err = m.db.QueryRowContext(ctx, "SELECT uidvalidity, uidnext, messages FROM mail_folder_state WHERE mailbox_id = ? AND folder = ?",
		accountID, folder).Scan(&st.validity, &st.next, &st.messages)
	if err != nil && err != sql.ErrNoRows {
		return 0, err
	}
	validity := st.validity
	if err == nil && m.recentFull(accountID, folder) {
		done, err := m.syncQuick(ctx, pc, accountID, folder, sel, st)
		if err != nil {
			return 0, err
		}
		if done {
			pc.tr.setMode("quick")
			return int(sel.NumMessages), nil
		}
	}
	pc.tr.setMode("full")
	if validity != sel.UIDValidity {
		// Andere UIDVALIDITY: alle UIDs gelten nicht mehr.
		if _, err := m.db.ExecContext(ctx, "DELETE FROM mail_headers WHERE mailbox_id = ? AND folder = ?", accountID, folder); err != nil {
			return 0, err
		}
		m.bodies.dropFolder(accountID, folder, false)
	}
	total := int(sel.NumMessages)
	present := map[imap.UID][]imap.Flag{}
	if total > 0 {
		first := uint32(1)
		if sel.NumMessages > maxCachedHeaders {
			first = sel.NumMessages - maxCachedHeaders + 1
		}
		var seq imap.SeqSet
		seq.AddRange(first, sel.NumMessages)
		t0 := time.Now()
		msgs, err := pc.client.Fetch(seq, &imap.FetchOptions{UID: true, Flags: true}).Collect()
		pc.tr.addFetch(time.Since(t0), 0)
		if err != nil {
			return 0, err
		}
		for _, msg := range msgs {
			present[msg.UID] = msg.Flags
		}
	}
	// Bekannte Einträge lesen (erst alle Zeilen, dann weitere Abfragen: nur eine Verbindung).
	type known struct{ seen, flagged, answered bool }
	cached := map[imap.UID]known{}
	rows, err := m.db.QueryContext(ctx, "SELECT uid, seen, flagged, answered FROM mail_headers WHERE mailbox_id = ? AND folder = ?", accountID, folder)
	if err != nil {
		return 0, err
	}
	for rows.Next() {
		var uid uint32
		var k known
		if err := rows.Scan(&uid, &k.seen, &k.flagged, &k.answered); err != nil {
			rows.Close()
			return 0, err
		}
		cached[imap.UID(uid)] = k
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	var missing []imap.UID
	for uid := range present {
		if _, ok := cached[uid]; !ok {
			missing = append(missing, uid)
		}
	}
	sort.Slice(missing, func(i, j int) bool { return missing[i] < missing[j] })
	fresh, err := fetchHeaders(pc, missing)
	if err != nil {
		return 0, err
	}
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	for uid := range cached {
		if _, ok := present[uid]; !ok {
			if _, err := tx.ExecContext(ctx, "DELETE FROM mail_headers WHERE mailbox_id = ? AND folder = ? AND uid = ?", accountID, folder, uint32(uid)); err != nil {
				return 0, err
			}
		}
	}
	for uid, flags := range present {
		k, ok := cached[uid]
		if !ok {
			continue
		}
		seen, flagged, answered := hasFlag(flags, imap.FlagSeen), hasFlag(flags, imap.FlagFlagged), hasFlag(flags, imap.FlagAnswered)
		if seen != k.seen || flagged != k.flagged || answered != k.answered {
			if _, err := tx.ExecContext(ctx, "UPDATE mail_headers SET seen = ?, flagged = ?, answered = ? WHERE mailbox_id = ? AND folder = ? AND uid = ?",
				seen, flagged, answered, accountID, folder, uint32(uid)); err != nil {
				return 0, err
			}
		}
	}
	for _, h := range fresh {
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO mail_headers(mailbox_id, folder, uid, from_name, from_addr, to_text,
			subject, sent_at, size, seen, flagged, answered, attachment) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			accountID, folder, h.UID, h.FromName, h.FromAddr, h.To, h.Subject, h.Date, h.Size, h.Seen, h.Flagged, h.Answered, h.Attachment); err != nil {
			return 0, err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO mail_folder_state(mailbox_id, folder, uidvalidity, uidnext, messages, synced_at)
		VALUES(?, ?, ?, ?, ?, ?) ON CONFLICT(mailbox_id, folder) DO UPDATE SET uidvalidity = excluded.uidvalidity,
		uidnext = excluded.uidnext, messages = excluded.messages, synced_at = excluded.synced_at`,
		accountID, folder, sel.UIDValidity, uint32(sel.UIDNext), total, m.now().Unix()); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	m.noteFull(accountID, folder)
	return total, nil
}

// cachedPage liest eine Seite aus dem Zwischenspeicher, neueste zuerst.
func (m *Module) cachedPage(ctx context.Context, accountID int64, folder string, offset, limit int) ([]Header, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT uid, from_name, from_addr, to_text, subject, sent_at, size, seen, flagged,
		answered, attachment FROM mail_headers WHERE mailbox_id = ? AND folder = ? ORDER BY sent_at DESC, uid DESC LIMIT ? OFFSET ?`,
		accountID, folder, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Header{}
	for rows.Next() {
		var h Header
		if err := rows.Scan(&h.UID, &h.FromName, &h.FromAddr, &h.To, &h.Subject, &h.Date, &h.Size, &h.Seen, &h.Flagged,
			&h.Answered, &h.Attachment); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// updateCachedFlags hält den Zwischenspeicher nach eigenen Änderungen gleich, ohne neuen Abgleich.
func (m *Module) updateCachedFlags(ctx context.Context, accountID int64, folder string, uids []imap.UID, column string, value bool) {
	if column != "seen" && column != "flagged" && column != "answered" {
		return
	}
	for _, uid := range uids {
		m.db.ExecContext(ctx, "UPDATE mail_headers SET "+column+" = ? WHERE mailbox_id = ? AND folder = ? AND uid = ?",
			value, accountID, folder, uint32(uid))
	}
}

// dropCached nach eigenem Löschen oder Verschieben (auf dem Server schon geschehen): Einträge weg
// und die Zahl im Stand des Ordners mitzählen, damit der schnelle Abgleich (syncquick.go) danach
// passt. Stimmt die Zahl nicht (eine UID gab es schon nicht mehr), gleicht der nächste Abgleich
// voll ab.
func (m *Module) dropCached(ctx context.Context, accountID int64, folder string, uids []imap.UID) {
	for _, uid := range uids {
		m.db.ExecContext(ctx, "DELETE FROM mail_headers WHERE mailbox_id = ? AND folder = ? AND uid = ?", accountID, folder, uint32(uid))
	}
	m.db.ExecContext(ctx, "UPDATE mail_folder_state SET messages = max(0, messages - ?) WHERE mailbox_id = ? AND folder = ?",
		len(uids), accountID, folder)
	m.bodies.dropUIDs(accountID, folder, uids)
}

// SearchQuery sind die Bedingungen einer Suche; alle angegebenen müssen passen.
type SearchQuery struct {
	Text    string
	From    string
	To      string
	Subject string
	Since   time.Time
	Before  time.Time
	Unseen  bool
	Flagged bool
}

func (q SearchQuery) empty() bool {
	return q.Text == "" && q.From == "" && q.To == "" && q.Subject == "" && q.Since.IsZero() && q.Before.IsZero() && !q.Unseen && !q.Flagged
}

func (q SearchQuery) criteria() *imap.SearchCriteria {
	c := &imap.SearchCriteria{}
	if q.Text != "" {
		c.Text = []string{q.Text}
	}
	if q.From != "" {
		c.Header = append(c.Header, imap.SearchCriteriaHeaderField{Key: "From", Value: q.From})
	}
	if q.To != "" {
		c.Header = append(c.Header, imap.SearchCriteriaHeaderField{Key: "To", Value: q.To})
	}
	if q.Subject != "" {
		c.Header = append(c.Header, imap.SearchCriteriaHeaderField{Key: "Subject", Value: q.Subject})
	}
	c.Since, c.Before = q.Since, q.Before
	if q.Unseen {
		c.NotFlag = append(c.NotFlag, imap.FlagSeen)
	}
	if q.Flagged {
		c.Flag = append(c.Flag, imap.FlagFlagged)
	}
	return c
}

// searchFolder sucht in einem Ordner auf dem Server und holt die Kopfdaten der neuesten Treffer.
func searchFolder(pc *pconn, folder string, q SearchQuery, limit int) ([]Header, error) {
	if _, err := selectFolder(pc, folder, false); err != nil {
		return nil, err
	}
	data, err := pc.client.UIDSearch(q.criteria(), nil).Wait()
	if err != nil {
		return nil, err
	}
	uids := data.AllUIDs()
	sort.Slice(uids, func(i, j int) bool { return uids[i] > uids[j] })
	if len(uids) > limit {
		uids = uids[:limit]
	}
	hs, err := fetchHeaders(pc, uids)
	if err != nil {
		return nil, err
	}
	for i := range hs {
		hs[i].Folder = folder
	}
	return hs, nil
}

func sortHeaders(hs []Header) {
	sort.SliceStable(hs, func(i, j int) bool {
		if hs[i].Date != hs[j].Date {
			return hs[i].Date > hs[j].Date
		}
		return hs[i].UID > hs[j].UID
	})
}

// uidSet baut eine UID-Menge aus der Anfrage und prüft die Grenzen.
func uidSet(uids []uint32) (imap.UIDSet, []imap.UID, error) {
	if len(uids) == 0 || len(uids) > maxUIDsPerAction {
		return nil, nil, badRequest("invalid_uids")
	}
	list := make([]imap.UID, 0, len(uids))
	for _, u := range uids {
		if u == 0 {
			return nil, nil, badRequest("invalid_uids")
		}
		list = append(list, imap.UID(u))
	}
	return imap.UIDSetNum(list...), list, nil
}
