package diag

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
)

// Handler gibt einen slog-Handler zurück, der alles wie bisher an den gewöhnlichen Handler gibt
// und, solange die Diagnose eingeschaltet ist, zusätzlich als JSON-Zeile in die Log-Datei des
// Tages schreibt.
func (d *Diag) Handler() slog.Handler {
	return &teeHandler{d: d, base: d.base, file: slog.NewJSONHandler(fileWriter{d}, &slog.HandlerOptions{Level: slog.LevelDebug})}
}

type teeHandler struct {
	d    *Diag
	base slog.Handler
	file slog.Handler
}

func (h *teeHandler) Enabled(ctx context.Context, l slog.Level) bool {
	return h.base.Enabled(ctx, l) || h.d.fileEnabled(l)
}

// Handle bereinigt jeden Eintrag vor dem Schreiben: Fehler nur als ErrClass (ohne Pfade und
// Namen), abgebrochene Kontexte nie als Fehler.
func (h *teeHandler) Handle(ctx context.Context, r slog.Record) error {
	r = sanitizeRecord(r)
	var err error
	if h.base.Enabled(ctx, r.Level) {
		err = h.base.Handle(ctx, r)
	}
	if h.d.fileEnabled(r.Level) {
		h.file.Handle(ctx, r)
	}
	return err
}

func (h *teeHandler) WithAttrs(as []slog.Attr) slog.Handler {
	clean := make([]slog.Attr, len(as))
	for i, a := range as {
		clean[i] = sanitizeAttr(a, nil)
	}
	as = clean
	return &teeHandler{d: h.d, base: h.base.WithAttrs(as), file: h.file.WithAttrs(as)}
}

func (h *teeHandler) WithGroup(name string) slog.Handler {
	return &teeHandler{d: h.d, base: h.base.WithGroup(name), file: h.file.WithGroup(name)}
}

// fileEnabled: eingeschaltet, passende Stufe, und nach 50 MB am Tag nur noch Warnungen und
// Fehler.
func (d *Diag) fileEnabled(l slog.Level) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.cfg.Enabled {
		return false
	}
	if l < slog.LevelInfo && !d.cfg.Debug {
		return false
	}
	// Die Grenze gilt je Tag: nach Mitternacht beginnt eine neue Datei.
	if d.written >= maxFileBytes && d.fileDay == d.now().Format("20060102") && l < slog.LevelWarn {
		return false
	}
	return true
}

type fileWriter struct{ d *Diag }

// Write hängt an die Datei des Tages an; ein neuer Tag beginnt eine neue Datei.
func (w fileWriter) Write(p []byte) (int, error) {
	d := w.d
	d.mu.Lock()
	defer d.mu.Unlock()
	day := d.now().Format("20060102")
	if d.file == nil || d.fileDay != day {
		if d.file != nil {
			d.file.Close()
			d.file = nil
		}
		if err := os.MkdirAll(d.dir, 0o750); err != nil {
			return 0, err
		}
		f, err := os.OpenFile(filepath.Join(d.dir, "ferrumnix-"+day+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
		if err != nil {
			return 0, err
		}
		d.file, d.fileDay, d.written = f, day, 0
		if st, err := f.Stat(); err == nil {
			d.written = st.Size()
		}
	}
	n, err := d.file.Write(p)
	d.written += int64(n)
	return n, err
}

func (d *Diag) closeFile() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.file != nil {
		d.file.Close()
		d.file, d.fileDay = nil, ""
	}
}

// CaptureCrashes leitet die Ausgabe eines tödlichen Absturzes (unbehandelte Panik in einer
// Goroutine, fatal error) zusätzlich nach logs/crash.txt. Sonst stünde sie nur im Terminal oder im
// Container-Log und wäre nach einem Neustart weg.
func (d *Diag) CaptureCrashes() {
	if err := os.MkdirAll(d.dir, 0o750); err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(d.dir, "crash.txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return
	}
	if err := debug.SetCrashOutput(f, debug.CrashOptions{}); err != nil {
		d.log.Warn("diag: crash output", "error", err)
	}
	f.Close()
}
