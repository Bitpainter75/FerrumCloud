//go:build unix

package diag

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// WatchSignal schreibt bei SIGUSR1 einen Stapelabzug, ohne FerrumCloud zu beenden und ohne die
// Datenbank oder eine Anmeldung zu brauchen. Für den Fall, dass die Oberfläche selbst nicht mehr
// antwortet: "kill -USR1 <pid>" bzw. "docker kill -s USR1 ferrumcloud".
func (d *Diag) WatchSignal(ctx context.Context) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGUSR1)
	go func() {
		defer signal.Stop(ch)
		for {
			select {
			case <-ctx.Done():
				return
			case <-ch:
				name, err := d.DumpStacks("signal SIGUSR1")
				if err != nil {
					d.log.Error("diag: stack dump on signal", "error", err)
					continue
				}
				d.log.Warn("stack dump written", "file", name)
			}
		}
	}()
}
