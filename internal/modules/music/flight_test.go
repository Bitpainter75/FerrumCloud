package music

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestFlightGroupRunsOnce(t *testing.T) {
	var g flightGroup
	var runs atomic.Int32
	release := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			data, err := g.do(context.Background(), "k", func(ctx context.Context) ([]byte, error) {
				runs.Add(1)
				<-release
				return []byte("ok"), nil
			})
			if err != nil || string(data) != "ok" {
				t.Errorf("do: %q %v", data, err)
			}
		}()
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if n := runs.Load(); n != 1 {
		t.Fatalf("ran %d times", n)
	}
}

// Bricht die ausführende Anfrage ab, übernimmt eine wartende.
func TestFlightGroupLeaderCancelled(t *testing.T) {
	var g flightGroup
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	go g.do(ctx, "k", func(ctx context.Context) ([]byte, error) {
		close(started)
		<-ctx.Done()
		return nil, ctx.Err()
	})
	<-started
	done := make(chan []byte)
	go func() {
		data, _ := g.do(context.Background(), "k", func(ctx context.Context) ([]byte, error) {
			return []byte("zweiter"), nil
		})
		done <- data
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case data := <-done:
		if string(data) != "zweiter" {
			t.Fatalf("got %q", data)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("waiter hangs")
	}
}
