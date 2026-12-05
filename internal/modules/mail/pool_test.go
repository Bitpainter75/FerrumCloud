package mail

import (
	"context"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"
)

// testPool baut einen Vorrat, dessen Verbindungen nur eine Leitung im Speicher haben (es wird kein
// Befehl geschickt); wait ist die Frist für das Warten auf einen Platz.
func testPool(t *testing.T, wait time.Duration) *connPool {
	t.Helper()
	p := newConnPool(func(ctx context.Context, key poolKey) (*imapclient.Client, error) {
		a, b := net.Pipe()
		t.Cleanup(func() { a.Close(); b.Close() })
		return imapclient.New(a, nil), nil
	})
	p.probe = func(*imapclient.Client) error { return nil }
	p.wait = wait
	return p
}

type acquired struct {
	pc  *pconn
	err error
}

func acquireAsync(p *connPool, ctx context.Context, key poolKey, background bool) chan acquired {
	ch := make(chan acquired, 1)
	go func() {
		pc, err := p.acquireSlot(ctx, key, background)
		ch <- acquired{pc, err}
	}()
	return ch
}

func mustAcquire(t *testing.T, p *connPool, key poolKey) *pconn {
	t.Helper()
	pc, err := p.acquire(t.Context(), key)
	if err != nil {
		t.Fatal(err)
	}
	return pc
}

func expectPending(t *testing.T, ch chan acquired) {
	t.Helper()
	select {
	case r := <-ch:
		t.Fatalf("acquire returned early: %v", r.err)
	case <-time.After(50 * time.Millisecond):
	}
}

func expectGranted(t *testing.T, ch chan acquired) *pconn {
	t.Helper()
	select {
	case r := <-ch:
		if r.err != nil {
			t.Fatalf("acquire failed: %v", r.err)
		}
		return r.pc
	case <-time.After(2 * time.Second):
		t.Fatal("acquire not woken")
	}
	return nil
}

func (p *connPool) state(key poolKey) (inUse, waiting int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if kp := p.keys[key]; kp != nil {
		return kp.inUse, len(kp.waiters)
	}
	return 0, 0
}

// TestPoolWaitsForFreeConnection: eine dritte Anfrage wartet, bis eine Verbindung zurückkommt,
// statt sofort abgelehnt zu werden.
func TestPoolWaitsForFreeConnection(t *testing.T) {
	p := testPool(t, 5*time.Second)
	key := poolKey{user: 1, account: 10}
	a, b := mustAcquire(t, p, key), mustAcquire(t, p, key)
	ch := acquireAsync(p, t.Context(), key, false)
	expectPending(t, ch)
	p.release(key, a, false)
	c := expectGranted(t, ch)
	if c != a {
		t.Fatal("released connection was not reused")
	}
	if n, w := p.state(key); n != 2 || w != 0 {
		t.Fatalf("inUse=%d waiting=%d", n, w)
	}
	p.release(key, b, false)
	p.release(key, c, false)
	if n, _ := p.state(key); n != 0 {
		t.Fatalf("inUse=%d after release", n)
	}
}

// TestPoolWaitDeadline: nach der Frist kommt errPoolBusy, und der Wartende verschwindet aus der
// Schlange.
func TestPoolWaitDeadline(t *testing.T) {
	p := testPool(t, 80*time.Millisecond)
	key := poolKey{user: 1, account: 10}
	a, b := mustAcquire(t, p, key), mustAcquire(t, p, key)
	start := time.Now()
	_, err := p.acquire(t.Context(), key)
	if !errors.Is(err, errPoolBusy) {
		t.Fatalf("err = %v, want errPoolBusy", err)
	}
	if d := time.Since(start); d < 70*time.Millisecond {
		t.Fatalf("gave up after %v", d)
	}
	if n, w := p.state(key); n != 2 || w != 0 {
		t.Fatalf("inUse=%d waiting=%d", n, w)
	}
	p.release(key, a, false)
	p.release(key, b, false)
}

// TestPoolWaitCancelled: bricht die Anfrage ab, endet das Warten sofort mit dem Fehler des
// Kontexts; ein später frei werdender Platz geht nicht verloren.
func TestPoolWaitCancelled(t *testing.T) {
	p := testPool(t, 5*time.Second)
	key := poolKey{user: 1, account: 10}
	a, b := mustAcquire(t, p, key), mustAcquire(t, p, key)
	ctx, cancel := context.WithCancel(t.Context())
	ch := acquireAsync(p, ctx, key, false)
	expectPending(t, ch)
	cancel()
	select {
	case r := <-ch:
		if !errors.Is(r.err, context.Canceled) {
			t.Fatalf("err = %v", r.err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancel did not end the wait")
	}
	if n, w := p.state(key); n != 2 || w != 0 {
		t.Fatalf("inUse=%d waiting=%d", n, w)
	}
	p.release(key, a, false)
	c := mustAcquire(t, p, key)
	p.release(key, b, false)
	p.release(key, c, false)
	if n, _ := p.state(key); n != 0 {
		t.Fatalf("inUse=%d", n)
	}
}

// TestPoolFairOrder: Anfragen der Oberfläche kommen in ihrer Reihenfolge dran und vor wartender
// Hintergrundarbeit; Hintergrundarbeit nur, wenn keine Verbindung in Gebrauch ist.
func TestPoolFairOrder(t *testing.T) {
	p := testPool(t, 5*time.Second)
	key := poolKey{user: 1, account: 10}
	a, b := mustAcquire(t, p, key), mustAcquire(t, p, key)
	bg := acquireAsync(p, t.Context(), key, true)
	expectPending(t, bg)
	first := acquireAsync(p, t.Context(), key, false)
	expectPending(t, first)
	second := acquireAsync(p, t.Context(), key, false)
	expectPending(t, second)

	p.release(key, a, false)
	c := expectGranted(t, first)
	expectPending(t, second)
	p.release(key, b, false)
	d := expectGranted(t, second)
	expectPending(t, bg)

	// Eine Verbindung frei, eine in Gebrauch: Hintergrundarbeit wartet weiter.
	p.release(key, c, false)
	expectPending(t, bg)
	p.release(key, d, false)
	e := expectGranted(t, bg)

	// Mit Hintergrundarbeit in Gebrauch bekommt die Oberfläche sofort die zweite.
	f := mustAcquire(t, p, key)
	p.release(key, e, false)
	p.release(key, f, false)
	if n, w := p.state(key); n != 0 || w != 0 {
		t.Fatalf("inUse=%d waiting=%d", n, w)
	}
}

// TestPoolBackgroundDeadline: Hintergrundarbeit gibt nach der Frist mit errPoolBusy auf, solange
// eine Verbindung in Gebrauch ist.
func TestPoolBackgroundDeadline(t *testing.T) {
	p := testPool(t, 60*time.Millisecond)
	key := poolKey{user: 1, account: 10}
	a := mustAcquire(t, p, key)
	if _, err := p.acquireBackground(t.Context(), key); !errors.Is(err, errPoolBusy) {
		t.Fatalf("err = %v", err)
	}
	p.release(key, a, false)
	pc, err := p.acquireBackground(t.Context(), key)
	if err != nil {
		t.Fatal(err)
	}
	p.release(key, pc, false)
}

// TestPoolDialFailureWakesWaiter: scheitert der Aufbau, wird der Platz frei und ein Wartender
// kommt dran.
func TestPoolDialFailureWakesWaiter(t *testing.T) {
	p := testPool(t, 5*time.Second)
	key := poolKey{user: 1, account: 10}
	okDial := p.dial
	release := make(chan struct{})
	var failing atomic.Bool
	failing.Store(true)
	p.dial = func(ctx context.Context, k poolKey) (*imapclient.Client, error) {
		if failing.Load() {
			<-release
			return nil, errors.New("dial failed")
		}
		return okDial(ctx, k)
	}
	a := acquireAsync(p, context.Background(), key, false)
	b := acquireAsync(p, context.Background(), key, false)
	time.Sleep(30 * time.Millisecond)
	w := acquireAsync(p, t.Context(), key, false)
	expectPending(t, w)
	failing.Store(false)
	close(release)
	for _, ch := range []chan acquired{a, b} {
		if r := <-ch; r.err == nil {
			t.Fatal("expected dial error")
		}
	}
	pc := expectGranted(t, w)
	p.release(key, pc, false)
}

