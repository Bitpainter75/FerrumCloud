package mail

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// bigMail ist eine Mail von etwa size Bytes.
func bigMail(n, size int) string {
	line := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcde\n"
	return mailText(n, fmt.Sprint("Groß ", n)) + strings.Repeat(line, size/len(line))
}

// timeList misst GET /messages (erste Seite, also mit Abgleich).
func (e *env) timeList() (time.Duration, listResult) {
	e.t.Helper()
	start := time.Now()
	r := e.do(1, "GET", "/accounts/10/messages?folder=INBOX", nil)
	d := time.Since(start)
	if r.code != 200 {
		e.t.Fatalf("messages: %d %s", r.code, r.body)
	}
	var lr listResult
	r.decode(e.t, &lr)
	return d, lr
}

// waitSyncs wartet, bis kein Abgleich mehr läuft.
func (e *env) waitSyncs() {
	e.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		e.m.syncs.mu.Lock()
		n := len(e.m.syncs.flights)
		e.m.syncs.mu.Unlock()
		if n == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	e.t.Fatal("sync did not finish")
}

// TestPrefetchDoesNotBlockList stellt den Hänger vom 2026-12-03 nach (GET /messages lief über
// 30 s): über eine langsame Leitung belegen zwei Abrufe großer Mails beide Verbindungen, und die
// Liste wartet, bis einer fertig ist. Vorausladen (prefetch=1) nimmt dagegen nur eine freie
// Verbindung und lässt die zweite immer für die Liste frei; ein zweites Vorausladen wartet, bis
// die erste wieder frei ist.
func TestPrefetchDoesNotBlockList(t *testing.T) {
	e := newEnv(t)
	const size = 2 << 20 // je Mail etwa 2 MB, bei 1 MB/s also etwa 2 s
	e.put("INBOX", bigMail(1, size), bigMail(2, size), bigMail(3, size))
	e.acc.mu.Lock()
	e.acc.rate = 1 << 20
	e.acc.mu.Unlock()
	e.timeList()

	// Vorher (wie zwei gewöhnliche Abrufe): die Liste wartet auf eine freie Verbindung.
	var wg sync.WaitGroup
	for _, uid := range []int{1, 2} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e.do(1, "GET", fmt.Sprintf("/accounts/10/message?folder=INBOX&uid=%d", uid), nil)
		}()
	}
	time.Sleep(300 * time.Millisecond)
	blocked, _ := e.timeList()
	wg.Wait()
	if blocked < time.Second {
		t.Fatalf("list with both connections busy took only %v; the test does not reproduce the wait", blocked)
	}

	// Nachher: Vorausladen staut die Liste nicht.
	e.m.bodies.drop(func(bodyKey) bool { return true })
	codes := make([]int, 2)
	for i, uid := range []int{1, 2} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = e.do(1, "GET", fmt.Sprintf("/accounts/10/message?folder=INBOX&uid=%d&prefetch=1", uid), nil).code
		}()
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond)
	free, lr := e.timeList()
	wg.Wait()
	t.Logf("list: %v with two foreground fetches, %v with prefetch", blocked, free)
	if free > 700*time.Millisecond || lr.Total != 3 {
		t.Fatalf("list during prefetch took %v (total %d)", free, lr.Total)
	}
	if codes[0] != 200 || codes[1] != 200 {
		t.Fatalf("prefetch codes = %v, want [200 200]", codes)
	}
	// Vorausladen markiert nichts und lehnt markSeen ab.
	if r := e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=3&prefetch=1&markSeen=1", nil); r.code != 400 {
		t.Fatalf("prefetch with markSeen: %d", r.code)
	}
}

// TestPrefetchSizeLimit: Vorausladen holt keine Mail über prefetchMaxSize.
func TestPrefetchSizeLimit(t *testing.T) {
	e := newEnv(t)
	e.put("INBOX", bigMail(1, prefetchMaxSize+1024))
	e.timeList()
	if r := e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=1&prefetch=1", nil); r.code != 413 {
		t.Fatalf("large prefetch: %d %s", r.code, r.body)
	}
	if len(e.m.bodies.items) != 0 {
		t.Fatal("large mail cached")
	}
	// Gewöhnliches Öffnen geht weiter.
	if r := e.do(1, "GET", "/accounts/10/message?folder=INBOX&uid=1", nil); r.code != 200 {
		t.Fatalf("open: %d", r.code)
	}
}

// TestSyncShared: gleichzeitige Listen teilen sich einen Abgleich; ein eben fertiger gilt noch,
// eine Meldung über IDLE verlangt einen neuen.
func TestSyncShared(t *testing.T) {
	e := newEnv(t)
	e.m.listFresh = time.Minute
	e.put("INBOX", mailText(1, "Eins"), mailText(2, "Zwei"))
	e.acc.mu.Lock()
	e.acc.delay = 50 * time.Millisecond
	e.acc.mu.Unlock()
	runs := func() int {
		e.m.syncs.mu.Lock()
		defer e.m.syncs.mu.Unlock()
		return e.m.syncs.runs
	}
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if r := e.do(1, "GET", "/accounts/10/messages?folder=INBOX", nil); r.code != 200 {
				t.Errorf("messages: %d", r.code)
			}
		}()
	}
	wg.Wait()
	if n := runs(); n != 1 {
		t.Fatalf("runs = %d, want 1", n)
	}
	// Eben fertig: kein neuer Lauf, auch nicht für die Kachel.
	e.timeList()
	e.do(1, "GET", "/latest", nil)
	if n := runs(); n != 1 {
		t.Fatalf("runs after fresh sync = %d", n)
	}
	// Neue Mail mit Meldung: neuer Lauf, die Liste kennt sie.
	e.put("INBOX", mailText(3, "Drei"))
	e.m.MailChanged(1, 10)
	if _, lr := e.timeList(); lr.Total != 3 || lr.Items[0].Subject != "Drei" {
		t.Fatalf("after change = %+v", lr)
	}
	// Eigenes Verschieben macht den Stand ebenfalls ungültig.
	e.put("Archiv")
	before := runs()
	e.do(1, "POST", "/accounts/10/move", map[string]any{"folder": "INBOX", "uids": []uint32{1}, "to": "Archiv"})
	e.do(1, "GET", "/accounts/10/messages?folder=Archiv", nil)
	e.timeList()
	if n := runs(); n < before+2 {
		t.Fatalf("runs after move = %d, before %d", n, before)
	}
	e.waitPrefetch()
}

// TestSlowSyncServesCache: dauert der Abgleich länger als syncWait, kommt die Liste aus dem
// Zwischenspeicher (syncing); ist er fertig, steigt der Stand von /changes, und die nächste
// Liste ist vollständig.
func TestSlowSyncServesCache(t *testing.T) {
	e := newEnv(t)
	e.m.syncWait = 200 * time.Millisecond
	e.put("INBOX", mailText(1, "Eins"))
	e.timeList()
	e.put("INBOX", mailText(2, "Zwei"))
	// Neue Verbindungen sind langsam; die vorhandene schließt der Hausmeister.
	e.acc.mu.Lock()
	e.acc.delay = 300 * time.Millisecond
	e.acc.mu.Unlock()
	now := e.m.pool.now
	e.m.pool.now = func() time.Time { return time.Now().Add(poolMaxAge) }
	e.m.pool.sweep()
	e.m.pool.now = now
	version, _ := e.m.changes.since(1, 0)
	d, lr := e.timeList()
	if d > time.Second || !lr.Syncing || lr.Total != 1 || len(lr.Items) != 1 {
		t.Fatalf("slow sync: %v %+v", d, lr)
	}
	e.waitSyncs()
	if v, changed := e.m.changes.since(1, version); v <= version || len(changed) != 1 || changed[0] != 10 {
		t.Fatalf("no change after background sync: %d %v", v, changed)
	}
	e.acc.mu.Lock()
	e.acc.delay = 0
	e.acc.mu.Unlock()
	e.m.listFresh = time.Minute
	if _, lr := e.timeList(); lr.Syncing || lr.Total != 2 {
		t.Fatalf("after sync: %+v", lr)
	}
}
