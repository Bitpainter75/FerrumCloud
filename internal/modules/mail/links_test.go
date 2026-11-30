package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/modules/calendar"
	"github.com/Bitpainter75/FerrumCloud/internal/modules/contacts"
	"github.com/Bitpainter75/FerrumCloud/internal/modules/files"
)

// fakeFiling ersetzt die Ablage: belegte Namen in taken, geschriebene Dateien in written.
type fakeFiling struct {
	mu      sync.Mutex
	taken   map[string]bool
	written map[string]string
	inbox   []byte
	sender  string
	inboxID int64
}

func (f *fakeFiling) MailToInbox(ctx context.Context, u auth.User, mailboxID, inboxID int64, raw []byte, sender string) (files.InboxResult, error) {
	if u.ID != 1 || mailboxID != 10 {
		return files.InboxResult{}, fmt.Errorf("unexpected %d %d", u.ID, mailboxID)
	}
	f.inbox, f.sender, f.inboxID = raw, sender, inboxID
	return files.InboxResult{InboxID: 3, Name: "Eingang", Files: []string{"Eingang/mail.pdf"}}, nil
}

func (f *fakeFiling) WriteFileResolved(ctx context.Context, u auth.User, areaID int64, dir, name string, r io.Reader, mode, newName string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, _ := io.ReadAll(r)
	target := name
	switch {
	case f.taken[name] && mode == "skip":
		return "", files.ErrSkipped
	case f.taken[name] && mode == "rename":
		target = newName
	case f.taken[name] && mode != "replace":
		target = strings.TrimSuffix(name, ".txt") + " (2).txt"
	}
	f.written[dir+"/"+target] = string(data)
	return dir + "/" + target, nil
}

type fakeContacts struct{}

func (fakeContacts) Suggest(ctx context.Context, userID int64, q string, limit int) ([]contacts.Suggestion, error) {
	return []contacts.Suggestion{{Name: "Ben Bäcker", Email: "ben@example.org", ContactID: 5},
		{Name: "Familie", Group: "Familie", Members: []string{"ben@example.org", "cara@example.org"}}}, nil
}
func (fakeContacts) ContactByEmail(ctx context.Context, userID int64, email string) (contacts.ContactRef, bool, error) {
	if email == "info@stadtwerke.example" {
		return contacts.ContactRef{ID: 9, BookID: 1, Name: "Stadtwerke"}, true, nil
	}
	return contacts.ContactRef{}, false, nil
}
func (fakeContacts) WritableBooks(ctx context.Context, userID int64) ([]contacts.Book, error) {
	return []contacts.Book{{ID: 1, Name: "Kontakte", Own: true, IsDefault: true, CanWrite: true}}, nil
}
func (fakeContacts) AddFromMail(ctx context.Context, userID, bookID int64, name, email string) (contacts.ContactRef, error) {
	return contacts.ContactRef{ID: 11, BookID: 1, Name: name}, nil
}

const attachmentMail = `From: Stadtwerke <info@stadtwerke.example>
To: anna@example.org
Subject: Belege
Message-ID: <belege@example>
Date: Sun, 29 Nov 2026 10:00:00 +0100
MIME-Version: 1.0
Content-Type: multipart/mixed; boundary="B"

--B
Content-Type: text/plain; charset=utf-8

Anbei.
--B
Content-Type: text/plain; name="beleg.txt"
Content-Disposition: attachment; filename="beleg.txt"

eins
--B
Content-Type: text/plain; name="rechnung.txt"
Content-Disposition: attachment; filename="rechnung.txt"

zwei
--B--
`

func TestSaveAttachmentsWithConflicts(t *testing.T) {
	e := newEnv(t)
	f := &fakeFiling{taken: map[string]bool{"beleg.txt": true, "rechnung.txt": true}, written: map[string]string{}}
	e.m.SetFiling(f)
	e.put("INBOX", attachmentMail)
	body := map[string]any{"folder": "INBOX", "uid": 1, "area": 4, "path": "Belege",
		"resolutions": map[string]any{"beleg.txt": map[string]string{"action": "skip"}, "rechnung.txt": map[string]string{"action": "rename", "name": "re.txt"}}}
	r := e.do(1, "POST", "/accounts/10/save-attachments", body)
	if r.code != 200 {
		t.Fatalf("save: %d %s", r.code, r.body)
	}
	var out struct {
		Saved   []savedFile `json:"saved"`
		Skipped []string    `json:"skipped"`
	}
	r.decode(t, &out)
	if len(out.Skipped) != 1 || out.Skipped[0] != "beleg.txt" || len(out.Saved) != 1 || out.Saved[0].Path != "Belege/re.txt" {
		t.Fatalf("out = %+v", out)
	}
	if f.written["Belege/re.txt"] != "zwei" {
		t.Fatalf("written = %v", f.written)
	}
	// Nur ein Anhang (Nummer 0), ohne Entscheidung: freier Name.
	r = e.do(1, "POST", "/accounts/10/save-attachments", map[string]any{"folder": "INBOX", "uid": 1, "area": 4, "path": "X", "indexes": []int{0}})
	r.decode(t, &out)
	if len(out.Saved) != 1 || out.Saved[0].Path != "X/beleg (2).txt" {
		t.Fatalf("index 0 = %+v", out)
	}
	// Fremdes Konto: nicht gefunden.
	if r := e.do(2, "POST", "/accounts/10/save-attachments", body); r.code != 404 {
		t.Fatalf("foreign: %d", r.code)
	}
}

func TestToInboxAndMove(t *testing.T) {
	e := newEnv(t)
	f := &fakeFiling{written: map[string]string{}}
	e.m.SetFiling(f)
	e.put("INBOX", mailText(1, "Rechnung"))
	e.put("Erledigt")
	r := e.do(1, "POST", "/accounts/10/to-inbox", map[string]any{"folder": "INBOX", "uid": 1, "inbox": 0, "moveTo": "Erledigt"})
	if r.code != 200 {
		t.Fatalf("to-inbox: %d %s", r.code, r.body)
	}
	if f.sender != "info@stadtwerke.example" || !bytes.Contains(f.inbox, []byte("Subject: Rechnung")) {
		t.Fatalf("filing got sender %q", f.sender)
	}
	if n := len(e.folderMails("Erledigt")); n != 1 {
		t.Fatalf("moved = %d", n)
	}
	if r := e.do(1, "POST", "/accounts/10/to-inbox", map[string]any{"folder": "INBOX", "uid": 1, "moveTo": "INBOX"}); r.code != 400 {
		t.Fatalf("move to same folder: %d", r.code)
	}
}

func TestRecipientsIncludeContactsAndGroups(t *testing.T) {
	e := newEnv(t)
	e.m.SetContacts(fakeContacts{})
	e.m.rememberRecipients(context.Background(), 1, []Address{{Name: "", Addr: "ben@example.org"}})
	var list []recipientOut
	e.do(1, "GET", "/recipients?q=be", nil).decode(t, &list)
	if len(list) != 2 || list[0].Addr != "ben@example.org" || list[0].Name != "Ben Bäcker" || !list[0].Contact {
		t.Fatalf("list = %+v", list)
	}
	if list[1].Group != "Familie" || len(list[1].Members) != 2 {
		t.Fatalf("group = %+v", list[1])
	}
	// Absender als Kontakt und Anlegen.
	e.put("INBOX", mailText(1, "Hallo"))
	var msg messageOut
	e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=1", nil).decode(t, &msg)
	if msg.FromContact == nil || msg.FromContact.ID != 9 {
		t.Fatalf("fromContact = %+v", msg.FromContact)
	}
	var lookup struct {
		Found bool `json:"found"`
		Books []struct {
			ID int64 `json:"id"`
		} `json:"books"`
	}
	e.do(1, "GET", "/contact?email=neu@example.org", nil).decode(t, &lookup)
	if lookup.Found || len(lookup.Books) != 1 {
		t.Fatalf("lookup = %+v", lookup)
	}
	if r := e.do(1, "POST", "/contacts", map[string]any{"email": "neu@example.org", "name": "Neu"}); r.code != 200 {
		t.Fatalf("add: %d %s", r.code, r.body)
	}
	if r := e.do(1, "POST", "/contacts", map[string]any{"email": "kaputt", "name": "Neu"}); r.code != 400 {
		t.Fatalf("invalid add: %d", r.code)
	}
}

// --- Einladungen ---

func inviteMail(from, method, ics string) string {
	ics = strings.TrimSpace(ics) // put wandelt die Zeilenenden um
	return fmt.Sprintf(`From: %s
To: anna@example.org
Subject: Einladung
Message-ID: <inv-%s-%d@example>
Date: Sun, 29 Nov 2026 10:00:00 +0100
MIME-Version: 1.0
Content-Type: multipart/alternative; boundary="B"

--B
Content-Type: text/plain; charset=utf-8

Bitte kommen.
--B
Content-Type: text/calendar; charset=utf-8; method=%s

%s
--B--
`, from, method, len(ics), method, ics)
}

func requestICS(uid, organizer string, seq int, summary string) string {
	return fmt.Sprintf(`BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Test//EN
METHOD:REQUEST
BEGIN:VEVENT
UID:%s
SEQUENCE:%d
DTSTAMP:20261129T090000Z
DTSTART:20261210T140000Z
DTEND:20261210T150000Z
SUMMARY:%s
LOCATION:Raum 1
ORGANIZER;CN=Bob:mailto:%s
ATTENDEE;PARTSTAT=NEEDS-ACTION;RSVP=TRUE:mailto:anna@example.org
ATTENDEE;PARTSTAT=ACCEPTED:mailto:%s
END:VEVENT
END:VCALENDAR`, uid, seq, summary, organizer, organizer)
}

func calEnv(t *testing.T) (*env, *calendar.Module, http.Handler) {
	e := newEnv(t)
	cal := calendar.New(e.db, nil)
	e.m.SetCalendar(cal)
	cal.SetInviter(e.m)
	return e, cal, cal.Routes()
}

func calDo(t *testing.T, h http.Handler, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rd)
	req = req.WithContext(auth.WithUser(req.Context(), auth.User{ID: 1, Username: "anna"}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	out := map[string]any{}
	json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func calendarID(t *testing.T, e *env) int64 {
	t.Helper()
	var id int64
	if err := e.db.QueryRow("SELECT id FROM calendars WHERE owner_id = 1 ORDER BY id LIMIT 1").Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func storedEvent(t *testing.T, e *env, uid string) string {
	t.Helper()
	var data string
	e.db.QueryRow("SELECT data FROM cal_objects WHERE uid = ?", uid).Scan(&data)
	return data
}

func TestIncomingInviteAcceptAndSecurity(t *testing.T) {
	e, _, _ := calEnv(t)
	e.put("INBOX",
		inviteMail("Bob <bob@example.net>", "REQUEST", requestICS("evt-1@example.net", "bob@example.net", 0, "Planung")),
		// Gleiche UID, aber der Absender ist nicht der Organisator.
		inviteMail("Mallory <mallory@evil.example>", "REQUEST", requestICS("evt-1@example.net", "bob@example.net", 5, "Gekapert")),
		// Gleiche UID, Absender ist Organisator dieser Mail, aber nicht des gespeicherten Termins.
		inviteMail("Mallory <mallory@evil.example>", "REQUEST", requestICS("evt-1@example.net", "mallory@evil.example", 6, "Gekapert")),
	)
	var msg messageOut
	r := e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=1", nil)
	r.decode(t, &msg)
	if msg.Invite == nil || msg.Invite.Method != "REQUEST" || msg.Invite.Summary != "Planung" || !msg.Invite.FromOrganizer ||
		msg.Invite.MyStatus != "NEEDS-ACTION" || !msg.Invite.CanApply || msg.Invite.ObjectID != 0 {
		t.Fatalf("invite = %+v", msg.Invite)
	}
	cid := calendarID(t, e)
	r = e.do(1, "POST", "/accounts/10/invite", map[string]any{"folder": "INBOX", "uid": 1, "action": "accept", "calendarId": cid})
	if r.code != 200 {
		t.Fatalf("accept: %d %s", r.code, r.body)
	}
	data := storedEvent(t, e, "evt-1@example.net")
	if !strings.Contains(data, "PARTSTAT=ACCEPTED") || strings.Contains(data, "METHOD:") || !strings.Contains(data, "SUMMARY:Planung") {
		t.Fatalf("stored = %s", data)
	}
	// Antwort an den Organisator mit REPLY und eigenem PARTSTAT.
	if len(e.acc.sent) != 1 || e.acc.sent[0].rcpts[0] != "bob@example.net" {
		t.Fatalf("sent = %+v", e.acc.sent)
	}
	reply := string(e.acc.sent[0].raw)
	if !strings.Contains(reply, "method=REPLY") || !strings.Contains(reply, "invite.ics") {
		t.Fatalf("reply mail = %s", reply)
	}
	_, p := parsed(t, e.acc.sent[0].raw)
	if !bytes.Contains(p.calendar, []byte("METHOD:REPLY")) || !bytes.Contains(p.calendar, []byte("PARTSTAT=ACCEPTED")) ||
		!bytes.Contains(p.calendar, []byte("mailto:anna@example.org")) || bytes.Contains(p.calendar, []byte("bob@example.net;")) {
		t.Fatalf("reply ics = %s", p.calendar)
	}
	// Fremde Absender ändern den Termin nicht.
	for _, uid := range []int{2, 3} {
		e.do(1, "GET", fmt.Sprintf("/accounts/10/message?folder=INBOX&uid=%d", uid), nil).decode(t, &msg)
		if msg.Invite == nil || msg.Invite.CanApply {
			t.Fatalf("forged %d canApply: %+v", uid, msg.Invite)
		}
		r = e.do(1, "POST", "/accounts/10/invite", map[string]any{"folder": "INBOX", "uid": uid, "action": "accept", "calendarId": cid})
		if r.code != 400 || !strings.Contains(string(r.body), "invite_not_from_organizer") {
			t.Fatalf("forged %d: %d %s", uid, r.code, r.body)
		}
	}
	if !strings.Contains(storedEvent(t, e, "evt-1@example.net"), "SUMMARY:Planung") {
		t.Fatal("forged invite changed the event")
	}
	// Absage des Organisators entfernt den Termin.
	cancel := strings.Replace(requestICS("evt-1@example.net", "bob@example.net", 1, "Planung"), "METHOD:REQUEST", "METHOD:CANCEL", 1)
	e.put("INBOX", inviteMail("Bob <bob@example.net>", "CANCEL", cancel))
	r = e.do(1, "POST", "/accounts/10/invite", map[string]any{"folder": "INBOX", "uid": 4, "action": "apply"})
	if r.code != 200 {
		t.Fatalf("cancel: %d %s", r.code, r.body)
	}
	if storedEvent(t, e, "evt-1@example.net") != "" {
		t.Fatal("cancelled event still there")
	}
}

func TestOutgoingInvitesAndReplies(t *testing.T) {
	e, _, h := calEnv(t)
	code, out := calDo(t, h, "GET", "/calendars", nil)
	if code != 200 {
		t.Fatalf("calendars: %d", code)
	}
	cid := calendarID(t, e)
	item := map[string]any{"calendarId": cid, "kind": "event", "summary": "Treffen", "start": "2026-12-10T14:00:00Z", "end": "2026-12-10T15:00:00Z",
		"attendees": []map[string]string{{"email": "ben@example.org"}, {"email": "cara@example.org"}},
		"invite":    map[string]any{"accountId": 10, "send": true}}
	code, out = calDo(t, h, "POST", "/objects", item)
	if code != 201 || out["warning"] != nil {
		t.Fatalf("create: %d %v", code, out)
	}
	id := int64(out["id"].(float64))
	if len(e.acc.sent) != 1 {
		t.Fatalf("sent = %d", len(e.acc.sent))
	}
	first := e.acc.sent[0]
	if len(first.rcpts) != 2 || !strings.Contains(string(first.raw), "method=REQUEST") {
		t.Fatalf("request = %v %s", first.rcpts, first.raw)
	}
	_, p := parsed(t, first.raw)
	if !bytes.Contains(p.calendar, []byte("ORGANIZER;CN=Anna Muster:mailto:anna@example.org")) || !bytes.Contains(p.calendar, []byte("SEQUENCE:1")) ||
		bytes.Contains(p.calendar, []byte("X-FERRUMNIX")) {
		t.Fatalf("request ics = %s", p.calendar)
	}
	// Ändern ohne Cara: REQUEST an Ben mit SEQUENCE 2, CANCEL an Cara.
	_, got := calDo(t, h, "GET", fmt.Sprintf("/objects/%d", id), nil)
	item["attendees"] = []map[string]string{{"email": "ben@example.org"}}
	item["etag"] = got["etag"]
	item["summary"] = "Treffen neu"
	if code, out = calDo(t, h, "PUT", fmt.Sprintf("/objects/%d", id), item); code != 200 {
		t.Fatalf("update: %d %v", code, out)
	}
	if len(e.acc.sent) != 3 {
		t.Fatalf("sent after update = %d", len(e.acc.sent))
	}
	_, p = parsed(t, e.acc.sent[1].raw)
	if e.acc.sent[1].rcpts[0] != "ben@example.org" || !bytes.Contains(p.calendar, []byte("SEQUENCE:2")) {
		t.Fatalf("update request = %v %s", e.acc.sent[1].rcpts, p.calendar)
	}
	_, p = parsed(t, e.acc.sent[2].raw)
	if e.acc.sent[2].rcpts[0] != "cara@example.org" || !bytes.Contains(p.calendar, []byte("METHOD:CANCEL")) {
		t.Fatalf("cancel to removed = %v %s", e.acc.sent[2].rcpts, p.calendar)
	}
	// Antwort von Ben übernehmen; eine gefälschte Antwort (anderer Absender) nicht.
	uid := ""
	e.db.QueryRow("SELECT uid FROM cal_objects WHERE id = ?", id).Scan(&uid)
	replyICS := fmt.Sprintf(`BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Test//EN
METHOD:REPLY
BEGIN:VEVENT
UID:%s
SEQUENCE:2
DTSTAMP:20261129T090000Z
DTSTART:20261210T140000Z
ORGANIZER:mailto:anna@example.org
ATTENDEE;PARTSTAT=ACCEPTED:mailto:ben@example.org
END:VEVENT
END:VCALENDAR`, uid)
	e.put("INBOX", inviteMail("Carl <carl@example.org>", "REPLY", replyICS), inviteMail("Ben <ben@example.org>", "REPLY", replyICS))
	var msg messageOut
	e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=2", nil).decode(t, &msg)
	if msg.Invite == nil || msg.Invite.Method != "REPLY" || !msg.Invite.CanApply || msg.Invite.Replier == nil || msg.Invite.Replier.Status != "ACCEPTED" {
		t.Fatalf("reply card = %+v", msg.Invite)
	}
	if r := e.do(1, "POST", "/accounts/10/invite", map[string]any{"folder": "INBOX", "uid": 1, "action": "apply"}); r.code != 400 {
		t.Fatalf("forged reply: %d %s", r.code, r.body)
	}
	if r := e.do(1, "POST", "/accounts/10/invite", map[string]any{"folder": "INBOX", "uid": 2, "action": "apply"}); r.code != 200 {
		t.Fatalf("reply: %d %s", r.code, r.body)
	}
	if data := storedEvent(t, e, uid); !strings.Contains(data, "PARTSTAT=ACCEPTED:mailto:ben@example.org") {
		t.Fatalf("partstat not updated: %s", data)
	}
	// Löschen schickt Ben eine Absage.
	if code, out = calDo(t, h, "DELETE", fmt.Sprintf("/objects/%d", id), nil); code != 200 {
		t.Fatalf("delete: %d %v", code, out)
	}
	last := e.acc.sent[len(e.acc.sent)-1]
	_, p = parsed(t, last.raw)
	if last.rcpts[0] != "ben@example.org" || !bytes.Contains(p.calendar, []byte("METHOD:CANCEL")) || !bytes.Contains(p.calendar, []byte("STATUS:CANCELLED")) {
		t.Fatalf("cancel on delete = %v %s", last.rcpts, p.calendar)
	}
	// Ohne SMTP: Einladungen gehen nicht, Speichern meldet den Fehler vorher.
	item2 := map[string]any{"calendarId": cid, "kind": "event", "summary": "X", "start": "2026-12-11T14:00:00Z", "end": "2026-12-11T15:00:00Z",
		"attendees": []map[string]string{{"email": "ben@example.org"}}, "invite": map[string]any{"accountId": 99, "send": true}}
	if code, out = calDo(t, h, "POST", "/objects", item2); code != 400 || out["error"] != "invalid_invite_mailbox" {
		t.Fatalf("foreign mailbox: %d %v", code, out)
	}
}
