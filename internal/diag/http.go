package diag

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/jobs"
)

type ctxKey struct{}

// reqMeta trägt das Konto einer Anfrage zur Middleware zurück: die Sitzung prüft der Server erst
// weiter innen.
type reqMeta struct {
	mu     sync.Mutex
	userID int64
}

// SetUser merkt sich das Konto der laufenden Anfrage für das Log (nur die Nummer).
func SetUser(ctx context.Context, id int64) {
	if m, ok := ctx.Value(ctxKey{}).(*reqMeta); ok {
		m.mu.Lock()
		m.userID = id
		m.mu.Unlock()
	}
}

// LogPath kürzt einen Pfad für das Log: nie die Abfrage; Schlüssel von Freigabelinks und Namen
// veröffentlichter Seiten werden ersetzt; Adressen der Oberfläche (sie tragen Ordner- und
// Dateinamen) nur mit dem ersten Teil.
func LogPath(p string) string {
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	parts := strings.Split(p, "/")
	switch {
	case strings.HasPrefix(p, "/api/p/files/s/") && len(parts) > 5:
		parts[5] = "-"
		return strings.Join(parts, "/")
	case strings.HasPrefix(p, "/api/p/files/site/") && len(parts) > 5:
		parts[5] = "-"
		return strings.Join(parts, "/")
	case strings.HasPrefix(p, "/api/"), strings.HasPrefix(p, "/assets/"):
		return p
	case len(parts) > 2 && parts[2] != "":
		return "/" + parts[1] + "/-"
	}
	return p
}

// limitFor ist die Grenze des Wächters für einen Weg; 0 heißt die gewöhnliche. Öffentliche Wege
// (Freigabelinks) liefern oft große Dateien und gelten immer als lang.
func limitFor(p string) time.Duration {
	if strings.HasPrefix(p, "/api/p/") {
		return longReqLimit
	}
	for _, seg := range strings.Split(p, "/") {
		if longSegments[seg] {
			return longReqLimit
		}
	}
	return 0
}

// Middleware meldet jede Anfrage beim Wächter an und schreibt sie, wenn eingeschaltet, ins Log:
// Methode, gekürzter Pfad, Status, Dauer, Größe, Kontonummer.
func (d *Diag) Middleware(next http.Handler) http.Handler {
	log := slog.New(d.Handler())
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := LogPath(r.URL.Path)
		limit := limitFor(r.URL.Path)
		d.mu.Lock()
		if limit == 0 {
			limit = d.reqLimit
		}
		d.seq++
		id := d.seq
		start := d.now()
		d.reqs[id] = &inflight{method: r.Method, path: path, start: start, limit: limit}
		d.mu.Unlock()

		meta := &reqMeta{}
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			d.mu.Lock()
			delete(d.reqs, id)
			d.mu.Unlock()
			if !d.Config().Enabled {
				return
			}
			dur := d.now().Sub(start)
			meta.mu.Lock()
			uid := meta.userID
			meta.mu.Unlock()
			attrs := []any{"method", r.Method, "path", path, "status", sw.status, "ms", dur.Milliseconds(), "bytes", sw.bytes}
			if uid > 0 {
				attrs = append(attrs, "user", uid)
			}
			switch {
			case sw.status >= 500:
				log.Error("request", attrs...)
			case dur > slowRequest && limit < longReqLimit:
				log.Warn("slow request", attrs...)
			default:
				log.Info("request", attrs...)
			}
		}()
		next.ServeHTTP(sw, r.WithContext(context.WithValue(r.Context(), ctxKey{}, meta)))
	})
}

// statusWriter merkt sich Status und Größe der Antwort. Unwrap lässt http.ResponseController
// und http.ServeContent an die darunterliegenden Fähigkeiten (Flush, Zeitlimits).
type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int64
	wrote  bool
}

func (w *statusWriter) WriteHeader(code int) {
	if !w.wrote {
		w.status, w.wrote = code, true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(p []byte) (int, error) {
	w.wrote = true
	n, err := w.ResponseWriter.Write(p)
	w.bytes += int64(n)
	return n, err
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Recorder schreibt jeden Joblauf zusätzlich ins Log und gibt ihn an den eigentlichen Recorder
// weiter.
func (d *Diag) Recorder(inner jobs.Recorder) jobs.Recorder {
	return &jobRecorder{d: d, inner: inner, log: slog.New(d.Handler())}
}

type jobRecorder struct {
	d     *Diag
	inner jobs.Recorder
	log   *slog.Logger
}

func (r *jobRecorder) Record(ctx context.Context, job string, started, finished time.Time, ok bool, message string) error {
	if len(message) > 300 {
		message = message[:300]
	}
	attrs := []any{"job", job, "ms", finished.Sub(started).Milliseconds(), "ok", ok, "message", message}
	if ok {
		r.log.Info("job", attrs...)
	} else {
		r.log.Warn("job failed", attrs...)
	}
	return r.inner.Record(ctx, job, started, finished, ok, message)
}
