package mail

import (
	"net/http"
	"sort"
	"time"
)

// Neueste Mails für die Kachel der Übersicht: aus dem Posteingang jedes Postfachs mit
// eingeschaltetem Mail-Client die neuesten, zusammen nach Datum. Der Posteingang wird wie beim
// Blättern höchstens einmal je Minute mit dem Server abgeglichen, sonst kommt die Liste aus dem
// Zwischenspeicher der Kopfdaten. Ein Postfach, das nicht antwortet, fehlt nur (failed).

const maxLatest = 20

type latestItem struct {
	Header
	Account     int64  `json:"account"`
	AccountName string `json:"accountName"`
	// UIDVALIDITY des Posteingangs, damit die Oberfläche Mails vorab in ihren Speicher legen kann.
	UIDValidity uint32 `json:"uidValidity,omitempty"`
}

func (m *Module) handleLatest(w http.ResponseWriter, r *http.Request) {
	limit, err := intParam(r, "limit", 8, 1, maxLatest)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	u := currentUser(r)
	m.noteActivity(r)
	out := struct {
		Items  []latestItem `json:"items"`
		Failed []int64      `json:"failed"`
	}{Items: []latestItem{}, Failed: []int64{}}
	if m.accounts == nil {
		writeJSON(w, http.StatusOK, out)
		return
	}
	list, err := m.accounts.MailAccounts(r.Context(), u.ID)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	const folder = "INBOX"
	for _, a := range list {
		key := poolKey{user: u.ID, account: a.ID, admin: u.IsAdmin}
		var synced int64
		var validity uint32
		err := m.db.QueryRowContext(r.Context(), "SELECT synced_at, uidvalidity FROM mail_folder_state WHERE mailbox_id = ? AND folder = ?",
			a.ID, folder).Scan(&synced, &validity)
		if have := err == nil; !have || m.now().Unix()-synced > 60 {
			// Gemeinsam mit der Liste (sync.go); mit Zwischenspeicher höchstens syncSoftWait,
			// danach die gespeicherte Liste (fertig steigt der Stand von /changes).
			soft := time.Duration(0)
			if have {
				soft = m.syncWait
			}
			if _, _, err := m.syncShared(r.Context(), key, folder, time.Minute, soft); err != nil {
				out.Failed = append(out.Failed, a.ID)
				continue
			}
			m.db.QueryRowContext(r.Context(), "SELECT uidvalidity FROM mail_folder_state WHERE mailbox_id = ? AND folder = ?",
				a.ID, folder).Scan(&validity)
		}
		items, err := m.cachedPage(r.Context(), a.ID, folder, 0, limit)
		if err != nil {
			out.Failed = append(out.Failed, a.ID)
			continue
		}
		for _, h := range items {
			out.Items = append(out.Items, latestItem{Header: h, Account: a.ID, AccountName: a.Name, UIDValidity: validity})
		}
	}
	sort.SliceStable(out.Items, func(i, j int) bool { return out.Items[i].Date > out.Items[j].Date })
	if len(out.Items) > limit {
		out.Items = out.Items[:limit]
	}
	writeJSON(w, http.StatusOK, out)
}
