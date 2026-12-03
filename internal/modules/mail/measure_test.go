package mail

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
)

// Messungen für den Bericht "Wird geladen..." (nur mit FNX_MAIL_MEASURE=1): IMAP-Server mit
// künstlicher Laufzeit je Befehl und gedrosselter Leitung, Postfach mit einigen tausend Mails,
// HTML-Mails mit eingebetteten Bildern und großen Anhängen. Gemessen wird je Ablauf die Zeit bis
// zur Antwort, die Zahl der Befehle an den Server (Rundläufe) und die gelesenen Bytes.

// b64Lines kodiert wie ein Mailprogramm: Base64 in Zeilen zu 76 Zeichen.
func b64Lines(data []byte) string {
	enc := base64.StdEncoding.EncodeToString(data)
	var b strings.Builder
	for len(enc) > 76 {
		b.WriteString(enc[:76])
		b.WriteString("\n")
		enc = enc[76:]
	}
	b.WriteString(enc)
	b.WriteString("\n")
	return b.String()
}

// fakePNG liefert Bytes mit PNG-Kennung (für die Anzeige als eingebettetes Bild genügt das).
func fakePNG(size int) []byte {
	b := bytes.Repeat([]byte{0x42}, size)
	copy(b, "\x89PNG\r\n\x1a\n")
	return b
}

func fakePDF(size int) []byte {
	b := bytes.Repeat([]byte("0123456789 PDF Inhalt\n"), size/22+1)[:size]
	copy(b, "%PDF-1.4\n")
	return b
}

// richMail: multipart/related mit Text, HTML und zwei eingebetteten Bildern (cid).
func richMail(n int, img int) string {
	return fmt.Sprintf(`From: Newsletter <news@shop.example>
To: Anna <anna@example.org>
Subject: Angebot %d
Message-ID: <h%d@example>
Date: Mon, 30 Nov 2026 10:00:00 +0100
MIME-Version: 1.0
Content-Type: multipart/related; boundary="rel%d"

--rel%d
Content-Type: multipart/alternative; boundary="alt%d"

--alt%d
Content-Type: text/plain; charset=utf-8

Angebot %d als Text.
--alt%d
Content-Type: text/html; charset=utf-8

<html><body><h1>Angebot %d</h1><p>Text</p><img src="cid:a%d"><img src="cid:b%d"><img src="https://tracker.example/p.gif"></body></html>
--alt%d--
--rel%d
Content-Type: image/png
Content-Transfer-Encoding: base64
Content-ID: <a%d>

%s--rel%d
Content-Type: image/png
Content-Transfer-Encoding: base64
Content-ID: <b%d>

%s--rel%d--
`, n, n, n, n, n, n, n, n, n, n, n, n, n, n, b64Lines(fakePNG(img)), n, n, b64Lines(fakePNG(img)), n)
}

// attachMail: Text und ein PDF-Anhang der Größe size.
func attachMail(n int, size int) string {
	return fmt.Sprintf(`From: Steuerberater <kanzlei@example.com>
To: Anna <anna@example.org>
Subject: Unterlagen %d
Message-ID: <a%d@example>
Date: Tue, 1 Dec 2026 10:00:00 +0100
MIME-Version: 1.0
Content-Type: multipart/mixed; boundary="mix%d"

--mix%d
Content-Type: text/plain; charset=utf-8

Anbei die Unterlagen %d.
--mix%d
Content-Type: application/pdf; name="Unterlagen %d.pdf"
Content-Disposition: attachment; filename="Unterlagen %d.pdf"
Content-Transfer-Encoding: base64

%s--mix%d--
`, n, n, n, n, n, n, n, n, b64Lines(fakePDF(size)), n)
}

type measureRow struct {
	name        string
	d           time.Duration
	cmds, bytes int64
	dials       int
}

func TestMeasureMailFlows(t *testing.T) {
	if testingEnv("FNX_MAIL_MEASURE") == "" {
		t.Skip("FNX_MAIL_MEASURE not set")
	}
	t.Run("IMAP4rev2", func(t *testing.T) { measureFlows(t, newEnv(t)) })
	t.Run("IMAP4rev1", func(t *testing.T) {
		measureFlows(t, newEnvCaps(t, imap.CapSet{imap.CapIMAP4rev1: {}, imap.CapUIDPlus: {}, imap.CapMove: {}}))
	})
}

func measureFlows(t *testing.T, e *env) {
	var small []string
	for i := 1; i <= 3000; i++ {
		small = append(small, mailText(i, fmt.Sprint("Rechnung ", i)))
	}
	e.put("INBOX", small...)
	e.put("INBOX", richMail(3001, 150<<10), attachMail(3002, 10<<20), attachMail(3003, 20<<20), attachMail(3004, 5<<20))
	var arch []string
	for i := 1; i <= 800; i++ {
		arch = append(arch, mailText(i, fmt.Sprint("Archiv ", i)))
	}
	e.put("Archiv", arch...)
	e.put("Papierkorb")
	for i := 0; i < 20; i++ {
		e.put(fmt.Sprint("Projekte/P", i), mailText(i, "Projekt"))
	}
	e.acc.mu.Lock()
	e.acc.delay = 100 * time.Millisecond
	e.acc.rate = 2 << 20
	e.acc.mu.Unlock()
	// Wie im Betrieb: ein eben fertiger Abgleich gilt kurz (sync.go).
	e.m.listFresh = listFreshFor

	var rows []measureRow
	step := func(name string, fn func()) {
		c0, b0 := e.acc.stats.writes.Load(), e.acc.stats.read.Load()
		e.acc.mu.Lock()
		d0 := e.acc.dials
		e.acc.mu.Unlock()
		start := time.Now()
		fn()
		d := time.Since(start)
		e.acc.mu.Lock()
		d1 := e.acc.dials
		e.acc.mu.Unlock()
		rows = append(rows, measureRow{name, d, e.acc.stats.writes.Load() - c0, e.acc.stats.read.Load() - b0, d1 - d0})
	}
	get := func(path string) resp {
		r := e.do(1, "GET", path, nil)
		if r.code != 200 {
			t.Fatalf("%s: %d %s", path, r.code, r.body)
		}
		return r
	}
	uidOf := func(subject string) uint32 {
		var uid uint32
		e.db.QueryRow("SELECT uid FROM mail_headers WHERE mailbox_id = 10 AND folder = 'INBOX' AND subject = ?", subject).Scan(&uid)
		if uid == 0 {
			t.Fatalf("no uid for %q", subject)
		}
		return uid
	}
	freshPool := func() { e.m.pool = newConnPool(e.m.dialAccount) }

	step("Erster Abgleich (leere Datenbank)", func() { get("/accounts/10/messages?folder=INBOX") })
	time.Sleep(listFreshFor)
	freshPool()
	step("Seite öffnen: Ordner (neue Verbindung)", func() { get("/accounts/10/folders") })
	step("Seite öffnen: Liste", func() { get("/accounts/10/messages?folder=INBOX") })
	time.Sleep(listFreshFor)
	freshPool()
	step("Seite öffnen: Ordner und Liste zugleich (neue Verbindungen)", func() {
		done := make(chan struct{})
		go func() { get("/accounts/10/folders"); close(done) }()
		get("/accounts/10/messages?folder=INBOX")
		<-done
	})
	open := func(name, subject string) uint32 {
		uid := uidOf(subject)
		step(name, func() { get(fmt.Sprintf("/accounts/10/message?folder=INBOX&uid=%d&markSeen=1", uid)) })
		return uid
	}
	open("Mail öffnen: Text (erstmals)", "Rechnung 2999")
	open("Mail öffnen: HTML mit 2 Bildern zu 150 KB", "Angebot 3001")
	open("Mail öffnen: 5 MB Anhang", "Unterlagen 3004")
	big := open("Mail öffnen: 10 MB Anhang", "Unterlagen 3002")
	open("Mail öffnen: 20 MB Anhang", "Unterlagen 3003")
	step("Mail erneut öffnen (10 MB, Zwischenspeicher)", func() { get(fmt.Sprintf("/accounts/10/message?folder=INBOX&uid=%d", big)) })
	open("Nächste Mail per Taste (nicht vorab geladen)", "Rechnung 2998")
	step("Anhang herunterladen (10 MB)", func() { get(fmt.Sprintf("/accounts/10/attachment?folder=INBOX&uid=%d&index=0&download=1", big)) })
	step("Ordner wechseln: Archiv (erstmals)", func() { get("/accounts/10/messages?folder=Archiv") })
	time.Sleep(listFreshFor)
	step("Ordner wechseln: zurück zu INBOX", func() { get("/accounts/10/messages?folder=INBOX") })
	time.Sleep(listFreshFor)
	step("Ordner wechseln: Archiv (erneut)", func() { get("/accounts/10/messages?folder=Archiv") })
	e.acc.mu.Lock()
	e.acc.delay, e.acc.rate = 0, 0
	e.acc.mu.Unlock()
	e.put("INBOX", mailText(5000, "Neu per IDLE"))
	e.acc.mu.Lock()
	e.acc.delay, e.acc.rate = 100*time.Millisecond, 2<<20
	e.acc.mu.Unlock()
	e.m.MailChanged(1, 10)
	e.waitSyncs()
	step("Nach IDLE-Meldung: Liste", func() { get("/accounts/10/messages?folder=INBOX") })
	step("Nach IDLE-Meldung: Ordner", func() { get("/accounts/10/folders") })
	del := uidOf("Rechnung 2997")
	step("Löschen", func() {
		if r := e.do(1, "POST", "/accounts/10/delete", map[string]any{"folder": "INBOX", "uids": []uint32{del}}); r.code != 200 {
			t.Fatalf("delete: %d %s", r.code, r.body)
		}
	})
	step("Nach Löschen: Liste", func() { get("/accounts/10/messages?folder=INBOX") })
	step("Nach Löschen: Ordner", func() { get("/accounts/10/folders") })
	step("Suche im Ordner", func() { get("/accounts/10/search?folder=INBOX&q=Rechnung%2012") })
	step("Ungelesene (Leiste)", func() { get("/unread") })

	fmt.Println("\nAblauf | Zeit | Befehle | gelesen | neue Verbindungen")
	for _, r := range rows {
		fmt.Printf("%s | %d ms | %d | %.1f KB | %d\n", r.name, r.d.Milliseconds(), r.cmds, float64(r.bytes)/1024, r.dials)
	}
}
