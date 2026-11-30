package contacts

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/emersion/go-vcard"
)

// Kontakte als Adressbuch für den Mail-Client und den Kalender (Etappe 3 des Mail-Clients):
// Vorschläge für Empfänger und Teilnehmer aus allen lesbaren Adressbüchern, Gruppen als
// Verteiler, einen Absender finden und als Kontakt anlegen. Das Modul mail ruft diese
// Funktionen direkt auf, nicht über HTTP; der Kalender nutzt GET /suggest.

// Suggestion ist ein Vorschlag: eine Adresse eines Kontakts oder eine Gruppe mit allen Adressen
// ihrer Mitglieder (Group gesetzt, Members gefüllt).
type Suggestion struct {
	Name      string   `json:"name"`
	Email     string   `json:"email,omitempty"`
	ContactID int64    `json:"contactId,omitempty"`
	Group     string   `json:"group,omitempty"`
	Members   []string `json:"members,omitempty"`
}

// ContactRef ist ein gefundener oder angelegter Kontakt.
type ContactRef struct {
	ID     int64  `json:"id"`
	BookID int64  `json:"addressBookId"`
	Name   string `json:"name"`
}

const (
	maxSuggestions     = 20
	maxGroupMembers    = 100
	maxSuggestScanRows = 2000
)

// readableBookIDs sind die Nummern aller Adressbücher, die das Konto lesen darf.
func (m *Module) readableBookIDs(ctx context.Context, userID int64) ([]int64, error) {
	books, err := m.books(ctx, userID)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(books))
	for _, b := range books {
		ids = append(ids, b.ID)
	}
	return ids, nil
}

func inList(ids []int64) (string, []any) {
	args := make([]any, len(ids))
	marks := make([]string, len(ids))
	for i, id := range ids {
		args[i], marks[i] = id, "?"
	}
	return "(" + strings.Join(marks, ",") + ")", args
}

func likePattern(q string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(strings.ToLower(q)) + "%"
}

type contactLite struct {
	id     int64
	name   string
	emails []string
	groups []string
}

// liteContacts lädt Name, Mails und Gruppen der Kontakte in den Adressbüchern, die zu q passen
// (Name, Mail oder Gruppe); erst alle Zeilen lesen, dann weiter (eine Verbindung).
func (m *Module) liteContacts(ctx context.Context, ids []int64, q string) ([]contactLite, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	in, args := inList(ids)
	query := "SELECT id, name, emails, groups FROM contacts WHERE addressbook_id IN " + in + " AND emails != ''"
	if q != "" {
		like := likePattern(q)
		query += ` AND (lower(name) LIKE ? ESCAPE '\' OR lower(emails) LIKE ? ESCAPE '\' OR lower(groups) LIKE ? ESCAPE '\')`
		args = append(args, like, like, like)
	}
	query += " ORDER BY sort_key, id LIMIT " + strconv.Itoa(maxSuggestScanRows)
	rows, err := m.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	var out []contactLite
	for rows.Next() {
		var c contactLite
		var mails, groups string
		if err := rows.Scan(&c.id, &c.name, &mails, &groups); err != nil {
			rows.Close()
			return nil, err
		}
		c.emails = splitLines(mails)
		c.groups = cleanGroups(splitLines(groups))
		out = append(out, c)
	}
	rows.Close()
	return out, rows.Err()
}

func splitLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// Suggest liefert Vorschläge für q aus allen lesbaren Adressbüchern: je Kontakt jede Adresse,
// dazu passende Gruppen mit allen Adressen ihrer Mitglieder (auch aus Kontakten, deren Name
// nicht passt). Fremde Adressbücher kommen nie vor.
func (m *Module) Suggest(ctx context.Context, userID int64, q string, limit int) ([]Suggestion, error) {
	q = strings.TrimSpace(q)
	if len(q) > 100 {
		q = q[:100]
	}
	if limit <= 0 || limit > maxSuggestions {
		limit = maxSuggestions
	}
	ids, err := m.readableBookIDs(ctx, userID)
	if err != nil {
		return nil, err
	}
	list, err := m.liteContacts(ctx, ids, q)
	if err != nil {
		return nil, err
	}
	lq := strings.ToLower(q)
	out := []Suggestion{}
	seen := map[string]bool{}
	groupNames := map[string]string{} // klein geschrieben auf Anzeige
	for _, c := range list {
		nameHit := lq == "" || strings.Contains(strings.ToLower(c.name), lq)
		for _, e := range c.emails {
			key := strings.ToLower(e)
			if seen[key] || len(out) >= limit {
				continue
			}
			if nameHit || strings.Contains(key, lq) {
				seen[key] = true
				out = append(out, Suggestion{Name: c.name, Email: e, ContactID: c.id})
			}
		}
		for _, g := range c.groups {
			if lq != "" && strings.Contains(strings.ToLower(g), lq) {
				groupNames[strings.ToLower(g)] = g
			}
		}
	}
	if len(groupNames) == 0 {
		return out, nil
	}
	// Gruppen: Mitglieder über alle Kontakte suchen, nicht nur die, deren Name passt.
	keys := make([]string, 0, len(groupNames))
	for k := range groupNames {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		members, err := m.groupMembers(ctx, ids, groupNames[k])
		if err != nil {
			return nil, err
		}
		if len(members) > 0 {
			out = append(out, Suggestion{Name: groupNames[k], Group: groupNames[k], Members: members})
		}
	}
	return out, nil
}

// groupMembers liefert die ersten Adressen aller Kontakte einer Gruppe (höchstens
// maxGroupMembers, je Kontakt die erste Mail).
func (m *Module) groupMembers(ctx context.Context, ids []int64, group string) ([]string, error) {
	list, err := m.liteContacts(ctx, ids, group)
	if err != nil {
		return nil, err
	}
	var out []string
	seen := map[string]bool{}
	for _, c := range list {
		member := false
		for _, g := range c.groups {
			if strings.EqualFold(g, group) {
				member = true
				break
			}
		}
		if !member || len(c.emails) == 0 {
			continue
		}
		e := c.emails[0]
		if seen[strings.ToLower(e)] {
			continue
		}
		seen[strings.ToLower(e)] = true
		out = append(out, e)
		if len(out) >= maxGroupMembers {
			break
		}
	}
	return out, nil
}

// ContactByEmail sucht einen Kontakt mit dieser Adresse in den lesbaren Adressbüchern.
func (m *Module) ContactByEmail(ctx context.Context, userID int64, email string) (ContactRef, bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 320 {
		return ContactRef{}, false, nil
	}
	ids, err := m.readableBookIDs(ctx, userID)
	if err != nil || len(ids) == 0 {
		return ContactRef{}, false, err
	}
	in, args := inList(ids)
	args = append(args, likePattern(email))
	rows, err := m.db.QueryContext(ctx, "SELECT id, addressbook_id, name, emails FROM contacts WHERE addressbook_id IN "+in+
		` AND lower(emails) LIKE ? ESCAPE '\' ORDER BY id LIMIT 50`, args...)
	if err != nil {
		return ContactRef{}, false, err
	}
	var found ContactRef
	ok := false
	for rows.Next() && !ok {
		var c ContactRef
		var mails string
		if err := rows.Scan(&c.ID, &c.BookID, &c.Name, &mails); err != nil {
			rows.Close()
			return ContactRef{}, false, err
		}
		for _, e := range splitLines(mails) {
			if strings.EqualFold(e, email) {
				found, ok = c, true
				break
			}
		}
	}
	rows.Close()
	return found, ok, rows.Err()
}

// WritableBooks nennt die Adressbücher, in die das Konto schreiben darf (Auswahl beim
// "Zu Kontakten hinzufügen").
func (m *Module) WritableBooks(ctx context.Context, userID int64) ([]Book, error) {
	books, err := m.books(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := []Book{}
	for _, b := range books {
		if b.CanWrite {
			b.Shares = nil
			out = append(out, b)
		}
	}
	return out, nil
}

// AddFromMail legt einen Kontakt mit Name und Adresse an (Absender einer Mail). bookID 0 heißt
// das eigene Hauptadressbuch. Gibt es die Adresse schon in einem lesbaren Adressbuch, wird
// dieser Kontakt geliefert statt eines doppelten.
func (m *Module) AddFromMail(ctx context.Context, userID, bookID int64, name, email string) (ContactRef, error) {
	email = strings.TrimSpace(email)
	name = strings.TrimSpace(name)
	if email == "" || len(email) > 320 || !strings.Contains(email, "@") || strings.ContainsAny(email, " \r\n<>") || len(name) > 300 {
		return ContactRef{}, ErrInvalid
	}
	if ref, ok, err := m.ContactByEmail(ctx, userID, email); err != nil {
		return ContactRef{}, err
	} else if ok {
		return ref, nil
	}
	books, err := m.books(ctx, userID)
	if err != nil {
		return ContactRef{}, err
	}
	var target *Book
	for i := range books {
		b := &books[i]
		if (bookID == 0 && b.Own && b.IsDefault) || (bookID != 0 && b.ID == bookID) {
			target = b
			break
		}
	}
	if target == nil {
		return ContactRef{}, ErrNotFound
	}
	if !target.CanWrite {
		return ContactRef{}, ErrForbidden
	}
	f := Fields{Emails: []Typed{{Type: "other", Value: email}}}
	if name != "" {
		f.FormattedName = name
		if i := strings.LastIndex(name, " "); i > 0 {
			f.Given, f.Family = strings.TrimSpace(name[:i]), strings.TrimSpace(name[i+1:])
		} else {
			f.Given = name
		}
	}
	card := vcard.Card{}
	card.SetValue(vcard.FieldVersion, "3.0")
	uid := newUID()
	card.SetValue(vcard.FieldUID, uid)
	if err := f.Apply(card); err != nil {
		return ContactRef{}, err
	}
	c, _, err := m.putCard(ctx, target.ID, uid+".vcf", card, "", true)
	if err != nil {
		return ContactRef{}, err
	}
	return ContactRef{ID: c.ID, BookID: c.BookID, Name: c.Name}, nil
}

// handleSuggest: GET /suggest?q= für Teilnehmer im Kalender und andere Eingaben in der
// Oberfläche (dieselben Vorschläge wie im Mail-Client).
func (m *Module) handleSuggest(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	list, err := m.Suggest(r.Context(), u.ID, r.URL.Query().Get("q"), maxSuggestions)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}
