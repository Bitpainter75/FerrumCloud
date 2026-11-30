package calendar

import (
	"context"
	"database/sql"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/emersion/go-ical"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Verweise eines Termins auf Mails: eigene Eigenschaft X-FERRUMNIX-MAIL am Haupteintrag, je
// Mail eine. Der Wert ist die Message-ID (ohne spitze Klammern; UIDs ändern sich beim
// Verschieben, die Message-ID nicht), X-ACCOUNT die Nummer des Postfachs, X-SUBJECT der Betreff
// zur Anzeige. CalDAV-Programme führen die Eigenschaft mit; versandte Einladungen entfernen sie
// wie alle Angaben X-FERRUMNIX-*.
const propMail = "X-FERRUMNIX-MAIL"

const (
	maxMailLinks     = 20
	maxMessageIDLen  = 500
	maxMailSubjectLn = 200
)

// MailLink ist ein Verweis auf eine Mail. Own sagt, ob das Postfach dem anfragenden Konto
// gehört (nur dann kann die Oberfläche die Mail öffnen); es kommt nur vom Server.
type MailLink struct {
	Account   int64  `json:"account"`
	MessageID string `json:"messageId"`
	Subject   string `json:"subject,omitempty"`
	Own       bool   `json:"own,omitempty"`
}

// MailEventRef ist ein Termin, der auf eine Mail verweist (für den Mail-Client).
type MailEventRef struct {
	ID         int64  `json:"id"`
	CalendarID int64  `json:"calendarId"`
	Summary    string `json:"summary"`
	Start      string `json:"start"`
	AllDay     bool   `json:"allDay"`
}

// mailOwner ist der Teil des Mail-Clients, der sagt, ob ein Postfach einem Konto gehört.
type mailOwner interface {
	OwnsMailAccount(ctx context.Context, userID, accountID int64) bool
}

// ownsMail fragt den Mail-Client; ohne ihn (Tests, Mail-Client fehlt) gilt kein Postfach als
// eigenes.
func (m *Module) ownsMail(ctx context.Context, userID, accountID int64) bool {
	if o, ok := m.inviter.(mailOwner); ok && accountID > 0 {
		return o.OwnsMailAccount(ctx, userID, accountID)
	}
	return false
}

// cleanMessageID entfernt spitze Klammern und Leerraum; leer oder mit Zeilenumbrüchen ungültig.
func cleanMessageID(s string) (string, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(strings.TrimPrefix(s, "<"), ">")
	s = strings.TrimSpace(s)
	if s == "" || len(s) > maxMessageIDLen || strings.ContainsAny(s, "\r\n\x00<> ") {
		return "", false
	}
	return s, true
}

// cleanSubject macht den Betreff für einen Parameter tauglich: keine Anführungszeichen, keine
// Steuerzeichen, begrenzte Länge.
func cleanSubject(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '"':
			b.WriteRune('\'')
		case r < 0x20 || r == 0x7f:
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	out := strings.TrimSpace(b.String())
	if r := []rune(out); len(r) > maxMailSubjectLn {
		out = string(r[:maxMailSubjectLn])
	}
	return out
}

// mailLinks liest die Verweise eines Eintrags.
func mailLinks(c *ical.Component) []MailLink {
	if c == nil {
		return nil
	}
	var out []MailLink
	for _, p := range c.Props.Values(propMail) {
		id, ok := cleanMessageID(p.Value)
		if !ok {
			continue
		}
		acc, _ := strconv.ParseInt(p.Params.Get("X-ACCOUNT"), 10, 64)
		out = append(out, MailLink{Account: acc, MessageID: id, Subject: p.Params.Get("X-SUBJECT")})
	}
	return out
}

// setMailLinks ersetzt die Verweise eines Eintrags.
func setMailLinks(c *ical.Component, links []MailLink) {
	c.Props.Del(propMail)
	for _, l := range links {
		p := ical.NewProp(propMail)
		p.Value = l.MessageID
		p.Params.Set("X-ACCOUNT", strconv.FormatInt(l.Account, 10))
		if s := cleanSubject(l.Subject); s != "" {
			p.Params.Set("X-SUBJECT", s)
		}
		c.Props.Add(p)
	}
}

func sameMail(a, b MailLink) bool { return a.Account == b.Account && a.MessageID == b.MessageID }

// checkMailLinks prüft gewünschte Verweise: höchstens 20, gültige Message-ID, keine doppelten.
// Neue Verweise (nicht schon am Termin) nur auf eigene Postfächer; vorhandene, auch fremde aus
// einem geteilten Kalender, bleiben erhalten. Liefert die bereinigte Liste.
func (m *Module) checkMailLinks(ctx context.Context, userID int64, old, want []MailLink) ([]MailLink, error) {
	if len(want) > maxMailLinks {
		return nil, errInvalid("too_many_mail_links")
	}
	out := make([]MailLink, 0, len(want))
	for _, l := range want {
		id, ok := cleanMessageID(l.MessageID)
		if !ok || l.Account <= 0 {
			return nil, errInvalid("invalid_mail_link")
		}
		l.MessageID, l.Subject, l.Own = id, cleanSubject(l.Subject), false
		dup := false
		for _, x := range out {
			if sameMail(x, l) {
				dup = true
			}
		}
		if dup {
			continue
		}
		known := false
		for _, o := range old {
			if sameMail(o, l) {
				known = true
				if l.Subject == "" {
					l.Subject = o.Subject
				}
			}
		}
		if !known && !m.ownsMail(ctx, userID, l.Account) {
			return nil, errInvalid("invalid_mail_link")
		}
		out = append(out, l)
	}
	return out, nil
}

// markOwn setzt Own für die Postfächer des Kontos.
func (m *Module) markOwn(ctx context.Context, userID int64, links []MailLink) []MailLink {
	for i := range links {
		links[i].Own = m.ownsMail(ctx, userID, links[i].Account)
	}
	return links
}

type mailLinkReq struct {
	Account   int64  `json:"account"`
	MessageID string `json:"messageId"`
	Subject   string `json:"subject"`
}

// handleMailLinkAdd hängt eine Mail an einen Termin (Schreibrecht, eigenes Postfach).
func (m *Module) handleMailLinkAdd(w http.ResponseWriter, r *http.Request) {
	var req mailLinkReq
	if err := readJSON(r, &req); err != nil {
		m.fail(w, err)
		return
	}
	m.changeMailLinks(w, r, func(old []MailLink) ([]MailLink, error) {
		return append(append([]MailLink{}, old...), MailLink{Account: req.Account, MessageID: req.MessageID, Subject: req.Subject}), nil
	})
}

// handleMailLinkRemove löst eine Verknüpfung (Schreibrecht; auch fremde Postfächer).
func (m *Module) handleMailLinkRemove(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	acc, _ := strconv.ParseInt(q.Get("account"), 10, 64)
	id, ok := cleanMessageID(q.Get("messageId"))
	if !ok || acc <= 0 {
		m.fail(w, errInvalid("invalid_mail_link"))
		return
	}
	m.changeMailLinks(w, r, func(old []MailLink) ([]MailLink, error) {
		out := []MailLink{}
		found := false
		for _, l := range old {
			if sameMail(l, MailLink{Account: acc, MessageID: id}) {
				found = true
				continue
			}
			out = append(out, l)
		}
		if !found {
			return nil, errNotFound
		}
		return out, nil
	})
}

func (m *Module) changeMailLinks(w http.ResponseWriter, r *http.Request, change func([]MailLink) ([]MailLink, error)) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	u := currentUser(r)
	o, c, lvl, err := m.objectFor(r.Context(), u.ID, id)
	if err != nil {
		m.fail(w, err)
		return
	}
	if lvl < levelWrite {
		m.fail(w, errForbidden)
		return
	}
	cal, err := parseCalendar([]byte(o.Data))
	if err != nil {
		m.fail(w, err)
		return
	}
	mst := master(cal)
	if mst == nil {
		m.fail(w, errBadICal)
		return
	}
	old := mailLinks(mst)
	want, err := change(old)
	if err != nil {
		m.fail(w, err)
		return
	}
	links, err := m.checkMailLinks(r.Context(), u.ID, old, want)
	if err != nil {
		m.fail(w, err)
		return
	}
	setMailLinks(mst, links)
	touch(mst, m.now())
	saved, err := m.saveObject(r.Context(), c.ID, o.ID, o.Name, cal, o.ETag)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"etag": saved.ETag, "mails": m.markOwn(r.Context(), u.ID, links)})
}

// EventsForMail sucht die Termine in den Kalendern, die das Konto lesen darf, die auf die Mail
// mit dieser Message-ID verweisen (höchstens 20, nach Beginn).
func (m *Module) EventsForMail(ctx context.Context, u auth.User, messageID string) ([]MailEventRef, error) {
	id, ok := cleanMessageID(messageID)
	if !ok {
		return []MailEventRef{}, nil
	}
	cals, err := m.calendarsFor(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	out := []MailEventRef{}
	if len(cals) == 0 {
		return out, nil
	}
	ids := make([]string, 0, len(cals))
	args := []any{}
	for _, c := range cals {
		if c.ID <= 0 {
			continue // Geburtstage haben keine Objekte
		}
		ids = append(ids, "?")
		args = append(args, c.ID)
	}
	if len(ids) == 0 {
		return out, nil
	}
	// Vorauswahl über den Text (LIKE), die genaue Prüfung macht der Leser der Eigenschaft.
	args = append(args, "%"+likeEscape(id)+"%")
	rows, err := m.objectsOf(ctx, "calendar_id IN ("+strings.Join(ids, ",")+") AND data LIKE ? ESCAPE '\\' LIMIT 200", args...)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	for _, o := range rows {
		cal, err := parseCalendar([]byte(o.Data))
		if err != nil {
			continue
		}
		mst := master(cal)
		hit := false
		for _, l := range mailLinks(mst) {
			if l.MessageID == id {
				hit = true
			}
		}
		if !hit {
			continue
		}
		in, err := m.zone.itemFromObject(cal)
		if err != nil {
			continue
		}
		start := in.Start
		if start == "" {
			start = in.Due
		}
		out = append(out, MailEventRef{ID: o.ID, CalendarID: o.CalendarID, Summary: in.Summary, Start: start, AllDay: in.AllDay})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start < out[j].Start })
	if len(out) > 20 {
		out = out[:20]
	}
	return out, nil
}

func likeEscape(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// handleEventsForMail: GET /by-mail?messageId= für die Oberfläche.
func (m *Module) handleEventsForMail(w http.ResponseWriter, r *http.Request) {
	out, err := m.EventsForMail(r.Context(), currentUser(r), r.URL.Query().Get("messageId"))
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}
