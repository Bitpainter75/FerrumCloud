package mail

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/emersion/go-imap/v2"
)

// Zeiten je Anfrage für die Diagnose auf dem echten Server: wie lange eine Anfrage auf eine freie
// Verbindung wartete, ob eine neue aufgebaut wurde (TLS und Anmeldung), wie lange SELECT und FETCH
// dauerten und wie viele Bytes kamen. Eine Zeile je Anfrage ("mail request") mit der Nummer des
// Postfachs und dem Weg (Muster wie "GET /accounts/{id}/message"), nie mit Adressen, Ordnernamen,
// Betreffen oder Inhalten. Auf Stufe debug immer, sonst nur über traceSlow.
const traceSlow = time.Second

type reqTrace struct {
	account  atomic.Int64
	conns    atomic.Int64 // ausgeliehene Verbindungen
	waitNS   atomic.Int64 // Warten auf eine freie Verbindung
	dialNS   atomic.Int64 // Aufbau neuer Verbindungen
	dials    atomic.Int64
	probeNS  atomic.Int64 // NOOP auf länger unbenutzten Verbindungen
	selectNS atomic.Int64
	selects  atomic.Int64
	fetchNS  atomic.Int64
	fetches  atomic.Int64
	bytes    atomic.Int64
	retries  atomic.Int64
	cacheHit atomic.Bool
	mode     atomic.Value // string: Art des Abrufs einer Mail (whole, parts, cache)
}

type traceKey struct{}

func withTrace(ctx context.Context, t *reqTrace) context.Context {
	return context.WithValue(ctx, traceKey{}, t)
}

func traceFrom(ctx context.Context) *reqTrace {
	t, _ := ctx.Value(traceKey{}).(*reqTrace)
	return t
}

// Die Methoden vertragen einen fehlenden Trace (nil), etwa im Hintergrund.
func (t *reqTrace) add(f *atomic.Int64, d time.Duration) {
	if t != nil {
		f.Add(int64(d))
	}
}

func (t *reqTrace) addSelect(d time.Duration) {
	if t != nil {
		t.selects.Add(1)
		t.selectNS.Add(int64(d))
	}
}

func (t *reqTrace) addFetch(d time.Duration, n int) {
	if t != nil {
		t.fetches.Add(1)
		t.fetchNS.Add(int64(d))
		t.bytes.Add(int64(n))
	}
}

func (t *reqTrace) setMode(s string) {
	if t != nil {
		t.mode.Store(s)
	}
}

func ms(ns int64) int64 { return ns / int64(time.Millisecond) }

// logRequest schreibt die Zeile einer Anfrage, wenn sie eine Verbindung brauchte.
func (m *Module) logRequest(r *http.Request, t *reqTrace, start time.Time) {
	if t.conns.Load() == 0 && !t.cacheHit.Load() {
		return
	}
	total := time.Since(start)
	level := slog.LevelDebug
	if total >= traceSlow {
		level = slog.LevelInfo
	}
	ctx := context.Background()
	if !m.log.Enabled(ctx, level) {
		return
	}
	mode, _ := t.mode.Load().(string)
	m.log.Log(ctx, level, "mail request", "route", r.Pattern, "mailbox", t.account.Load(), "ms", total.Milliseconds(),
		"conns", t.conns.Load(), "wait_ms", ms(t.waitNS.Load()), "dials", t.dials.Load(), "dial_ms", ms(t.dialNS.Load()),
		"probe_ms", ms(t.probeNS.Load()), "selects", t.selects.Load(), "select_ms", ms(t.selectNS.Load()),
		"fetches", t.fetches.Load(), "fetch_ms", ms(t.fetchNS.Load()), "bytes", t.bytes.Load(),
		"retries", t.retries.Load(), "cache", t.cacheHit.Load(), "mode", mode)
}

// errorKind beschreibt einen Fehler ohne seinen Text (der könnte Adressen, Ordnernamen oder
// Pfade tragen): timeout, connection, server (mit dem Antwortcode des Servers, falls einer da
// ist) oder other.
func errorKind(err error) string {
	var ie *imap.Error
	switch {
	case err == nil:
		return ""
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.As(err, &ie):
		if ie.Code != "" {
			return "server:" + string(ie.Code)
		}
		return "server:" + string(ie.Type)
	case isConnError(err):
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			return "timeout"
		}
		return "connection"
	}
	return "other"
}

// isConnError: die Leitung ist weg (Server hat geschlossen, Verbindung zurückgesetzt, eigene Seite
// geschlossen), im Unterschied zu einer Antwort des Servers.
func isConnError(err error) bool {
	if err == nil {
		return false
	}
	var ne net.Error
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, net.ErrClosed) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE) || errors.As(err, &ne)
}

// logSync schreibt die Zeile eines Abgleichs (sync.go): Art (quick, full), Zeiten, Bytes.
func (m *Module) logSync(account int64, t *reqTrace, d time.Duration, err error) {
	level := slog.LevelDebug
	if d >= traceSlow || err != nil {
		level = slog.LevelInfo
	}
	ctx := context.Background()
	if !m.log.Enabled(ctx, level) {
		return
	}
	mode, _ := t.mode.Load().(string)
	m.log.Log(ctx, level, "mail sync", "mailbox", account, "ms", d.Milliseconds(), "mode", mode,
		"wait_ms", ms(t.waitNS.Load()), "dials", t.dials.Load(), "dial_ms", ms(t.dialNS.Load()), "probe_ms", ms(t.probeNS.Load()),
		"select_ms", ms(t.selectNS.Load()), "fetches", t.fetches.Load(), "fetch_ms", ms(t.fetchNS.Load()),
		"retries", t.retries.Load(), "error", errorKind(err))
}
