package music

import (
	"context"
	"errors"
	"sync"
)

// flightGroup lässt gleichzeitige Anfragen mit demselben Schlüssel auf eine Ausführung warten
// (eingebettete Cover: dieselbe Kachel in mehreren Ansichten, Player-Leiste). Bricht die
// ausführende Anfrage ab, versucht es eine wartende selbst.
type flightGroup struct {
	mu      sync.Mutex
	running map[string]*flight
}

type flight struct {
	done chan struct{}
	data []byte
	err  error
}

func (g *flightGroup) do(ctx context.Context, key string, fn func(context.Context) ([]byte, error)) ([]byte, error) {
	for {
		g.mu.Lock()
		if g.running == nil {
			g.running = map[string]*flight{}
		}
		if f := g.running[key]; f != nil {
			g.mu.Unlock()
			select {
			case <-f.done:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			if f.err != nil && (errors.Is(f.err, context.Canceled) || errors.Is(f.err, context.DeadlineExceeded)) && ctx.Err() == nil {
				continue
			}
			return f.data, f.err
		}
		f := &flight{done: make(chan struct{})}
		g.running[key] = f
		g.mu.Unlock()
		f.data, f.err = fn(ctx)
		g.mu.Lock()
		delete(g.running, key)
		g.mu.Unlock()
		close(f.done)
		return f.data, f.err
	}
}
