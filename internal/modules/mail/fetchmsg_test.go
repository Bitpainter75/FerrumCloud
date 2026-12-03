package mail

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// complexMail: über partsFrom groß, mit verschachteltem Aufbau, Text, HTML, eingebetteten
// Bildern (eines davon zu groß für das Einbetten), Anhängen verschiedener Art, einer Einladung
// und einer angehängten Mail.
func complexMail() string {
	img := b64Lines(fakePNG(20 << 10))
	hugeImg := b64Lines(fakePNG(11 << 20)) // über maxInlineTotal: wird Anhang
	pdf := b64Lines(fakePDF(900 << 10))
	txt := b64Lines([]byte(strings.Repeat("Zeile mit Umlauten äöü\n", 200)))
	ics := "BEGIN:VCALENDAR\nMETHOD:REQUEST\nBEGIN:VEVENT\nUID:x@example\nSUMMARY:Treffen\nDTSTART:20261210T100000Z\nEND:VEVENT\nEND:VCALENDAR\n"
	return `From: Anna <anna@example.org>
To: Ben <ben@example.org>
Subject: =?utf-8?q?Gro=C3=9Fe_Mail?=
Message-ID: <complex@example>
Date: Wed, 2 Dec 2026 10:00:00 +0100
MIME-Version: 1.0
Content-Type: multipart/mixed; boundary="outer"

Vorspann, der nicht zählt.
--outer
Content-Type: multipart/related; boundary="rel"

--rel
Content-Type: multipart/alternative; boundary="alt"

--alt
Content-Type: text/plain; charset=utf-8
Content-Transfer-Encoding: quoted-printable

Hallo Ben, sch=C3=B6ne Gr=C3=BC=C3=9Fe.
--alt
Content-Type: text/html; charset=utf-8

<p>Hallo <b>Ben</b></p><img src="cid:logo"><img src="cid:big"><script>alert(1)</script>
--alt--
--rel
Content-Type: image/png
Content-Transfer-Encoding: base64
Content-ID: <logo>

` + img + `--rel
Content-Type: image/png
Content-Transfer-Encoding: base64
Content-ID: <big>

` + hugeImg + `--rel--
--outer
Content-Type: application/pdf; name="Rechnung.pdf"
Content-Disposition: attachment; filename="Rechnung.pdf"
Content-Transfer-Encoding: base64

` + pdf + `--outer
Content-Type: text/plain; charset=utf-8; name="notiz.txt"
Content-Disposition: attachment; filename="notiz.txt"
Content-Transfer-Encoding: base64

` + txt + `--outer
Content-Type: text/calendar; method=REQUEST; charset=utf-8

` + ics + `--outer
Content-Type: application/octet-stream
Content-Transfer-Encoding: base64

` + b64Lines(fakePDF(3000)) + `--outer
Content-Type: message/rfc822

From: x@example.org
Subject: Innen

Innere Mail
--outer--
`
}

// TestReadPartsMatchesWhole: in Teilen gelesen ergibt dieselbe Anzeige und dieselben Nummern der
// Anhänge wie die ganze Mail; Herunterladen und "In die Ablage" liefern dieselben Inhalte.
func TestReadPartsMatchesWhole(t *testing.T) {
	e := newEnv(t)
	raw := complexMail()
	e.put("INBOX", raw)
	full, err := parseMail([]byte(strings.ReplaceAll(raw, "\n", "\r\n")), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(full.Atts) < 5 {
		t.Fatalf("test mail parsed into %d attachments", len(full.Atts))
	}
	key := poolKey{user: 1, account: 10}
	var view, all *readResult
	err = e.m.withReadConn(t.Context(), key, func(pc *pconn) (err error) {
		if view, err = readMessage(pc, readReq{folder: "INBOX", uid: 1, mode: loadView}); err != nil {
			return err
		}
		all, err = readMessage(pc, readReq{folder: "INBOX", uid: 1, mode: loadAll})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if view.tooLarge || view.p == nil {
		t.Fatalf("view: %+v", view)
	}
	if view.bytes > 300<<10 {
		t.Fatalf("view transferred %d bytes; attachments were fetched", view.bytes)
	}
	v := view.p
	if v.Subject != full.Subject || v.Text != full.Text || v.HTML != full.HTML || v.MessageID != full.MessageID {
		t.Fatalf("view differs: %q %q", v.Subject, v.Text)
	}
	if len(v.cids) != len(full.cids) || v.cids["logo"] != full.cids["logo"] || v.cids["big"] != "" {
		t.Fatalf("inline images: view %d, full %d", len(v.cids), len(full.cids))
	}
	if !bytes.Equal(v.calendar, full.calendar) || v.calendar == nil {
		t.Fatal("calendar part differs")
	}
	if len(v.Atts) != len(full.Atts) {
		t.Fatalf("attachments: view %d, full %d", len(v.Atts), len(full.Atts))
	}
	for i, a := range v.Atts {
		f := full.Atts[i]
		if a.Name != f.Name || a.Type != f.Type || a.Preview != f.Preview || a.Index != f.Index {
			t.Fatalf("attachment %d: view %+v, full %+v", i, a, f)
		}
		if d := a.Size - f.Size; d < -f.Size/50-64 || d > f.Size/50+64 {
			t.Fatalf("attachment %d size: view %d, full %d", i, a.Size, f.Size)
		}
	}
	// Alle Anhänge mit Inhalt (In die Ablage).
	for i := range full.Atts {
		if !bytes.Equal(all.p.attData[i], full.attData[i]) || all.p.Atts[i].Name != full.Atts[i].Name {
			t.Fatalf("loadAll attachment %d differs", i)
		}
	}
	// Herunterladen je Anhang über den Weg der Oberfläche.
	e.do(1, "GET", "/accounts/10/messages", nil)
	for i, a := range full.Atts {
		r := e.do(1, "GET", fmt.Sprintf("/accounts/10/attachment?folder=INBOX&uid=1&index=%d&download=1", i), nil)
		if r.code != 200 || !bytes.Equal(r.body, full.attData[i]) {
			t.Fatalf("download %d (%s): %d, %d bytes, want %d", i, a.Name, r.code, len(r.body), len(full.attData[i]))
		}
	}
	if r := e.do(1, "GET", fmt.Sprintf("/accounts/10/attachment?folder=INBOX&uid=1&index=%d", len(full.Atts)), nil); r.code != 404 {
		t.Fatalf("index out of range: %d", r.code)
	}
	// Über den Weg der Oberfläche: bereinigt, Bild eingebettet, Anhänge mit Nummern.
	var msg messageOut
	r := e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=1&markSeen=1", nil)
	r.decode(t, &msg)
	if r.code != 200 || strings.Contains(msg.HTML, "script") || !strings.Contains(msg.HTML, "data:image/png") || !msg.Seen || msg.Invite == nil && e.m.calendar != nil {
		t.Fatalf("message: %d seen=%v html=%q", r.code, msg.Seen, msg.HTML[:min(200, len(msg.HTML))])
	}
	if len(msg.Attachments) != len(full.Atts) {
		t.Fatalf("message attachments: %d", len(msg.Attachments))
	}
}

// TestReadMessageSmallOneRoundTrip: eine kleine Mail mit bekannter Größe kommt in einem Abruf,
// \Seen geht im selben Rundlauf mit.
func TestReadMessageSmallOneRoundTrip(t *testing.T) {
	e := newEnv(t)
	e.put("INBOX", mailText(1, "Eins"), attachMail(2, 600<<10))
	e.do(1, "GET", "/accounts/10/messages", nil)
	e.acc.mu.Lock()
	e.acc.delay = time.Millisecond
	e.acc.mu.Unlock()
	e.m.pool = newConnPool(e.m.dialAccount)
	e.do(1, "GET", "/accounts/10/folders", nil) // Verbindung aufbauen
	before := e.acc.stats.writes.Load()
	var msg messageOut
	r := e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=1&markSeen=1", nil)
	r.decode(t, &msg)
	if r.code != 200 || msg.Subject != "Eins" || !msg.Seen {
		t.Fatalf("message: %d %+v", r.code, msg)
	}
	// SELECT (die Verbindung hatte noch keinen Ordner), FETCH und STORE.
	if n := e.acc.stats.writes.Load() - before; n > 3 {
		t.Fatalf("%d commands for a small mail", n)
	}
	c := e.client()
	defer c.Close()
	c.Select("INBOX", nil).Wait()
	got, _ := c.Fetch(imap.UIDSetNum(1), &imap.FetchOptions{Flags: true}).Collect()
	if len(got) != 1 || !hasFlag(got[0].Flags, imap.FlagSeen) {
		t.Fatal("not marked seen on the server")
	}
	// Die große Mail: Text da, Anhang nicht übertragen, Größe aus BODYSTRUCTURE.
	r = e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=2", nil)
	r.decode(t, &msg)
	if r.code != 200 || !strings.Contains(msg.Text, "Unterlagen 2") || len(msg.Attachments) != 1 || msg.Attachments[0].Preview != "application/pdf" {
		t.Fatalf("big message: %d %+v", r.code, msg.Attachments)
	}
	if s := msg.Attachments[0].Size; s < 590<<10 || s > 610<<10 {
		t.Fatalf("attachment size %d", s)
	}
}

// TestDeadConnectionRetried stellt den Fehler vom 03.12. nach: die unbenutzte Verbindung ist
// tot (Leitung unterbrochen, "use of closed network connection"), die nächste Anfrage gelingt
// trotzdem mit einer neuen.
func TestDeadConnectionRetried(t *testing.T) {
	e := newEnv(t)
	e.put("INBOX", mailText(1, "Eins"))
	key := poolKey{user: 1, account: 10}
	if r := e.do(1, "GET", "/accounts/10/folders", nil); r.code != 200 {
		t.Fatal(r.code)
	}
	killIdle := func() {
		e.m.pool.mu.Lock()
		for _, pc := range e.m.pool.keys[key].idle {
			pc.client.Close()
		}
		e.m.pool.mu.Unlock()
	}
	killIdle()
	for _, p := range []string{"/accounts/10/folders", "/accounts/10/messages?folder=INBOX", "/accounts/10/message?folder=INBOX&uid=1"} {
		killIdle()
		e.acc.mu.Lock()
		d0 := e.acc.dials
		e.acc.mu.Unlock()
		if r := e.do(1, "GET", p, nil); r.code != 200 {
			t.Fatalf("%s after dead connection: %d %s", p, r.code, r.body)
		}
		e.acc.mu.Lock()
		d1 := e.acc.dials
		e.acc.mu.Unlock()
		if d1 == d0 {
			t.Fatalf("%s: no new connection", p)
		}
	}
	// Länger unbenutzt: NOOP vor dem Ausleihen bemerkt die tote Leitung ohne Fehlversuch.
	probes := 0
	e.m.pool.probe = func(c *imapclient.Client) error { probes++; return probeConn(c) }
	e.m.pool.mu.Lock()
	for _, pc := range e.m.pool.keys[key].idle {
		pc.lastUsed = pc.lastUsed.Add(-2 * poolProbeAfter)
		pc.client.Close()
	}
	e.m.pool.mu.Unlock()
	tr := &reqTrace{}
	var n int
	err := e.m.withConn(withTrace(t.Context(), tr), key, func(pc *pconn) error {
		fs, err := listFolders(pc)
		n = len(fs)
		return err
	})
	if err != nil || n == 0 || probes == 0 || tr.dials.Load() != 1 {
		t.Fatalf("probe: err=%v folders=%d probes=%d dials=%d", err, n, probes, tr.dials.Load())
	}
}

// TestQuickSync: der schnelle Abgleich übernimmt neue Mails und Markierungen, gelöschte führen
// zum vollen Abgleich; nach eigenem Löschen bleibt er schnell.
func TestQuickSync(t *testing.T) {
	e := newEnv(t)
	var mails []string
	for i := 1; i <= 30; i++ {
		mails = append(mails, mailText(i, fmt.Sprint("M", i)))
	}
	e.put("INBOX", mails...)
	e.put("Trash")
	list := func() listResult {
		_, lr := e.timeList()
		return lr
	}
	lr := list()
	if lr.Total != 30 || !e.m.recentFull(10, "INBOX") {
		t.Fatalf("first: %+v", lr.Total)
	}
	// Neue Mail und Markierung von außen: schnell übernommen.
	e.put("INBOX", mailText(31, "Neu"))
	c := e.client()
	c.Select("INBOX", nil).Wait()
	c.Store(imap.UIDSetNum(3), &imap.StoreFlags{Op: imap.StoreFlagsAdd, Silent: true, Flags: []imap.Flag{imap.FlagFlagged}}, nil).Close()
	c.Close()
	full := e.m.syncs.full[fullKey(10, "INBOX")]
	lr = list()
	if lr.Total != 31 || lr.Items[0].Subject != "Neu" || e.m.syncs.full[fullKey(10, "INBOX")] != full {
		t.Fatalf("quick add: total %d first %q", lr.Total, lr.Items[0].Subject)
	}
	var flagged bool
	e.db.QueryRow("SELECT flagged FROM mail_headers WHERE mailbox_id = 10 AND folder = 'INBOX' AND uid = 3").Scan(&flagged)
	if !flagged {
		t.Fatal("flag from outside not taken over")
	}
	// Eigenes Löschen: der Stand zählt mit, der nächste Abgleich bleibt schnell.
	e.do(1, "POST", "/accounts/10/delete", map[string]any{"folder": "INBOX", "uids": []uint32{5}})
	lr = list()
	if lr.Total != 30 || e.m.syncs.full[fullKey(10, "INBOX")] != full {
		t.Fatalf("after own delete: %d", lr.Total)
	}
	// Von außen gelöscht: voller Abgleich, die Mail fällt aus der Liste.
	c = e.client()
	c.Select("INBOX", nil).Wait()
	c.Store(imap.UIDSetNum(7), &imap.StoreFlags{Op: imap.StoreFlagsAdd, Silent: true, Flags: []imap.Flag{imap.FlagDeleted}}, nil).Close()
	c.Expunge().Close()
	c.Close()
	time.Sleep(2 * time.Millisecond)
	lr = list()
	var n int
	e.db.QueryRow("SELECT count(*) FROM mail_headers WHERE mailbox_id = 10 AND folder = 'INBOX' AND uid = 7").Scan(&n)
	if lr.Total != 29 || n != 0 {
		t.Fatalf("after outside delete: total %d, uid 7 cached %d", lr.Total, n)
	}
}

type logBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *logBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

// TestFailLogsNoDetails: Fehler landen ohne ihren Text im Log (der könnte Ordnernamen tragen),
// abgebrochene Anfragen gar nicht.
func TestFailLogsNoDetails(t *testing.T) {
	e := newEnv(t)
	var lb logBuf
	e.m.log = slog.New(slog.NewTextHandler(&lb, &slog.HandlerOptions{Level: slog.LevelDebug}))
	e.put("INBOX", mailText(1, "Eins"))
	r := e.do(1, "GET", "/accounts/10/messages?folder=Geheimprojekt", nil)
	if r.code == 200 {
		t.Fatal("unknown folder listed")
	}
	e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=1", nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	e.m.fail(httptestRecorder(), requestWithCtx(ctx), fmt.Errorf("use of closed network connection"))
	out := lb.b.String()
	if strings.Contains(out, "Geheimprojekt") || strings.Contains(out, "closed network") {
		t.Fatalf("log carries details: %s", out)
	}
	if !strings.Contains(out, "mail request") || !strings.Contains(out, "mailbox=10") {
		t.Fatalf("no trace line: %s", out)
	}
}

func httptestRecorder() *httptest.ResponseRecorder { return httptest.NewRecorder() }

func requestWithCtx(ctx context.Context) *http.Request {
	return httptest.NewRequest("GET", "/accounts/10/folders", nil).WithContext(ctx)
}
