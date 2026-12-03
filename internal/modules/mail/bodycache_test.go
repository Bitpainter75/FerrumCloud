package mail

import (
	"fmt"
	"net"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

func TestBodyCacheLRUAndTTL(t *testing.T) {
	now := time.Unix(1000, 0)
	c := newBodyCache(30000, time.Minute, func() time.Time { return now })
	mk := func(n int) *parsedMail { return &parsedMail{Text: strings.Repeat("x", n)} }
	k := func(uid uint32) bodyKey { return bodyKey{user: 1, account: 10, folder: "INBOX", validity: 7, uid: uid} }
	c.put(k(1), mk(5000))
	c.put(k(2), mk(5000))
	c.put(k(3), mk(5000))
	if _, ok := c.get(k(1)); !ok {
		t.Fatal("1 missing")
	}
	// Grenze überschritten: die am längsten nicht gelesene (2) fällt weg, 1 wurde gerade gelesen.
	c.put(k(4), mk(5000))
	c.put(k(5), mk(5000))
	c.put(k(6), mk(5000))
	if _, ok := c.get(k(2)); ok {
		t.Fatal("2 should be evicted")
	}
	if _, ok := c.get(k(1)); !ok {
		t.Fatal("1 should stay (recently used)")
	}
	if c.size > c.max {
		t.Fatalf("size %d over max %d", c.size, c.max)
	}
	// Zu groß für den Speicher: gar nicht abgelegt.
	c.put(k(9), mk(20000))
	if _, ok := c.get(k(9)); ok {
		t.Fatal("oversized entry cached")
	}
	// Mit Inhalten der Anhänge nie.
	c.put(k(8), &parsedMail{attData: [][]byte{[]byte("geheim")}})
	if _, ok := c.get(k(8)); ok {
		t.Fatal("entry with attachment data cached")
	}
	// Andere UIDVALIDITY ist ein anderer Schlüssel.
	other := k(1)
	other.validity = 8
	if _, ok := c.get(other); ok {
		t.Fatal("other uidvalidity hit")
	}
	// Anderes Konto ebenso.
	other = k(1)
	other.user = 2
	if _, ok := c.get(other); ok {
		t.Fatal("other user hit")
	}
	now = now.Add(2 * time.Minute)
	if _, ok := c.get(k(1)); ok {
		t.Fatal("expired entry returned")
	}
}

func TestBodyCacheDrop(t *testing.T) {
	c := newBodyCache(1<<20, time.Hour, time.Now)
	p := &parsedMail{Text: "x"}
	c.put(bodyKey{1, 10, "INBOX", 1, 1}, p)
	c.put(bodyKey{1, 10, "INBOX", 1, 2}, p)
	c.put(bodyKey{1, 10, "Archiv", 1, 1}, p)
	c.put(bodyKey{1, 10, "Archiv/2026", 1, 1}, p)
	c.put(bodyKey{1, 11, "INBOX", 1, 1}, p)
	c.dropUIDs(10, "INBOX", []imap.UID{1})
	if _, ok := c.get(bodyKey{1, 10, "INBOX", 1, 1}); ok {
		t.Fatal("dropped uid still there")
	}
	if _, ok := c.get(bodyKey{1, 10, "INBOX", 1, 2}); !ok {
		t.Fatal("other uid dropped")
	}
	if _, ok := c.get(bodyKey{1, 11, "INBOX", 1, 1}); !ok {
		t.Fatal("other mailbox dropped")
	}
	c.dropFolder(10, "Archiv", true)
	if len(c.items) != 2 {
		t.Fatalf("after dropFolder: %d entries", len(c.items))
	}
}

// TestMessageServedFromCache: eine schon gelesene Mail kommt ohne neuen Abruf vom IMAP-Server;
// Löschen, Verschieben und eine andere UIDVALIDITY verwerfen sie.
func TestMessageServedFromCache(t *testing.T) {
	e := newEnv(t)
	e.put("INBOX", mailText(1, "Eins"), mailText(2, "Zwei"), mailText(3, "Drei"))
	e.put("Archiv")
	e.put("Trash")
	e.do(1, "GET", "/accounts/10/messages", nil)
	var msg messageOut
	if r := e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=1", nil); r.code != 200 {
		t.Fatalf("message: %d %s", r.code, r.body)
	}
	if len(e.m.bodies.items) != 1 {
		t.Fatalf("not cached: %d", len(e.m.bodies.items))
	}
	// Auf dem Server als gelöscht markiert, ohne dass das Modul es weiß: der Inhalt kommt trotzdem
	// aus dem Speicher (kein FETCH), und markSeen ist nur ein STORE.
	c := e.client()
	c.Select("INBOX", nil).Wait()
	c.Store(imap.UIDSetNum(1), &imap.StoreFlags{Op: imap.StoreFlagsAdd, Silent: true, Flags: []imap.Flag{imap.FlagFlagged}}, nil).Close()
	r := e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=1&markSeen=1", nil)
	r.decode(t, &msg)
	if r.code != 200 || msg.Subject != "Eins" || !msg.Seen || msg.Flagged {
		t.Fatalf("cached read: %d %+v", r.code, msg)
	}
	fetched, _ := c.Fetch(imap.UIDSetNum(1), &imap.FetchOptions{Flags: true}).Collect()
	if len(fetched) != 1 || !hasFlag(fetched[0].Flags, imap.FlagSeen) {
		t.Fatalf("markSeen on cache hit did not reach the server: %+v", fetched)
	}
	c.Close()

	// Löschen verwirft den Eintrag; danach 404 statt des alten Inhalts.
	if r := e.do(1, "POST", "/accounts/10/delete", map[string]any{"folder": "INBOX", "uids": []uint32{1}}); r.code != 200 {
		t.Fatalf("delete: %d %s", r.code, r.body)
	}
	if len(e.m.bodies.items) != 0 {
		t.Fatal("deleted mail still cached")
	}
	if r := e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=1", nil); r.code != 404 {
		t.Fatalf("deleted mail: %d", r.code)
	}
	// Verschieben ebenso.
	e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=2", nil)
	e.do(1, "POST", "/accounts/10/move", map[string]any{"folder": "INBOX", "uids": []uint32{2}, "to": "Archiv"})
	if len(e.m.bodies.items) != 0 {
		t.Fatal("moved mail still cached")
	}
	// Andere UIDVALIDITY im Stand des Ordners: kein Treffer mehr.
	e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=3", nil)
	if _, _, _, ok := e.m.cachedBody(t.Context(), poolKey{user: 1, account: 10}, "INBOX", 3); !ok {
		t.Fatal("uid 3 not cached")
	}
	e.db.Exec("UPDATE mail_folder_state SET uidvalidity = uidvalidity + 1 WHERE mailbox_id = 10 AND folder = 'INBOX'")
	if _, _, _, ok := e.m.cachedBody(t.Context(), poolKey{user: 1, account: 10}, "INBOX", 3); ok {
		t.Fatal("hit despite other uidvalidity")
	}
	// Fremdes Konto: nie aus dem Speicher eines anderen.
	if _, _, _, ok := e.m.cachedBody(t.Context(), poolKey{user: 2, account: 10}, "INBOX", 3); ok {
		t.Fatal("hit for other user")
	}
}

// TestMeasureCachedMessage misst die Zeit bis zur Antwort für eine schon gesehene Mail mit und
// ohne Zwischenspeicher gegen einen IMAP-Server mit künstlicher Laufzeit (nur mit
// FNX_MAIL_MEASURE=1).
func TestMeasureCachedMessage(t *testing.T) {
	if testingEnv("FNX_MAIL_MEASURE") == "" {
		t.Skip("FNX_MAIL_MEASURE not set")
	}
	e := newEnv(t)
	e.acc.delay = 20 * time.Millisecond
	big := mailText(1, "Groß") + strings.Repeat("Zeile mit etwas Text für eine längere Mail.\n", 4000)
	e.put("INBOX", big)
	e.do(1, "GET", "/accounts/10/messages", nil)
	measure := func() time.Duration {
		start := time.Now()
		if r := e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=1", nil); r.code != 200 {
			t.Fatalf("message: %d", r.code)
		}
		return time.Since(start)
	}
	measure() // Verbindung aufbauen
	var cold, warm time.Duration
	for i := 0; i < 5; i++ {
		e.m.bodies.drop(func(bodyKey) bool { return true })
		cold += measure()
		warm += measure()
	}
	fmt.Printf("ohne Zwischenspeicher: %v, mit: %v (je Mittel aus 5, Laufzeit je Antwort des IMAP-Servers 20 ms)\n", cold/5, warm/5)
}

func testingEnv(k string) string { return os.Getenv(k) }

// slowConn verzögert jeden geschriebenen Befehl wie ein entfernter Server (Laufzeit der
// Leitung: der Befehl kommt erst nach delay an, ohne den Schreibenden aufzuhalten; mehrere
// hintereinander abgeschickte Befehle kosten so zusammen nur einmal die Laufzeit, wie bei einer
// echten Leitung); rate begrenzt zusätzlich das Lesen auf so viele Bytes je Sekunde (langsame
// Leitung).
type slowConn struct {
	net.Conn
	delay time.Duration
	rate  int
	st    *ioStats
	out   chan delayed
}

type delayed struct {
	data []byte
	due  time.Time
}

// ioStats zählt für Messungen die geschriebenen Befehle (Schreibvorgänge des Clients, etwa ein
// Rundlauf je Befehl) und die gelesenen Bytes.
type ioStats struct {
	writes, read atomic.Int64
}

func newSlowConn(conn net.Conn, delay time.Duration, rate int, st *ioStats) slowConn {
	c := slowConn{Conn: conn, delay: delay, rate: rate, st: st, out: make(chan delayed, 1024)}
	go func() {
		for d := range c.out {
			time.Sleep(time.Until(d.due))
			if _, err := conn.Write(d.data); err != nil {
				conn.Close()
			}
		}
	}()
	return c
}

func (c slowConn) Write(b []byte) (int, error) {
	if c.st != nil {
		c.st.writes.Add(1)
	}
	c.out <- delayed{append([]byte(nil), b...), time.Now().Add(c.delay)}
	return len(b), nil
}

func (c slowConn) Read(b []byte) (int, error) {
	if c.rate > 0 && len(b) > 16<<10 {
		b = b[:16<<10]
	}
	n, err := c.Conn.Read(b)
	if c.st != nil {
		c.st.read.Add(int64(n))
	}
	if c.rate > 0 && n > 0 {
		time.Sleep(time.Duration(n) * time.Second / time.Duration(c.rate))
	}
	return n, err
}

func (f *fakeAccounts) dial() (*imapclient.Client, error) {
	f.mu.Lock()
	delay, rate := f.delay, f.rate
	f.mu.Unlock()
	if delay == 0 && rate == 0 {
		return imapclient.DialInsecure(f.addr, nil)
	}
	conn, err := net.Dial("tcp", f.addr)
	if err != nil {
		return nil, err
	}
	return imapclient.New(newSlowConn(conn, delay, rate, &f.stats), nil), nil
}
