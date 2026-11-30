//go:build !unix

package diag

import "context"

// WatchSignal gibt es nur auf Unix-Systemen (SIGUSR1).
func (d *Diag) WatchSignal(ctx context.Context) {}
