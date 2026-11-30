package auth

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// M3: Attempt prüft und bucht in einem Schritt; auch sehr viele gleichzeitige Versuche kommen
// nicht über die Grenze.
func TestLimiterAttemptIsAtomic(t *testing.T) {
	l := NewLimiter(10, time.Minute)
	var ok atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.Attempt("ip") {
				ok.Add(1)
			}
		}()
	}
	wg.Wait()
	if ok.Load() != 10 {
		t.Fatalf("%d attempts allowed, want 10", ok.Load())
	}
	l.Reset("ip")
	if !l.Attempt("ip") {
		t.Fatal("blocked after reset")
	}
}

// M3: Höchstens maxParallelArgon Argon2-Rechnungen gleichzeitig, egal wie viele Anfragen kommen.
func TestArgonParallelismIsLimited(t *testing.T) {
	hash, err := HashPassword("kennwort-1234")
	if err != nil {
		t.Fatal(err)
	}
	argonPeak.Store(0)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			VerifyPassword("falsch", hash)
		}()
	}
	wg.Wait()
	if p := argonPeak.Load(); p > maxParallelArgon || p == 0 {
		t.Fatalf("peak of %d parallel argon computations, limit %d", p, maxParallelArgon)
	}
}
