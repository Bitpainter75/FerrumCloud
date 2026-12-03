package diag

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"syscall"
)

// ErrClass beschreibt einen Fehler für das Log ohne Pfade und Namen: bei Fehlern des
// Dateisystems nur Vorgang und Fehlerart (etwa "mkdirat: permission denied"), bei Programmen nur
// deren Name und Rückgabewert, bei abgebrochenen Anfragen "canceled". Sonst der Text, aus dem
// alles in Anführungszeichen und alles mit einem Schrägstrich (Pfade, Adressen) entfernt ist.
func ErrClass(err error) string {
	if err == nil {
		return ""
	}
	switch {
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline exceeded"
	}
	var ee *exec.Error
	if errors.As(err, &ee) {
		return "exec " + filepath.Base(ee.Name) + ": " + scrubText(ee.Err.Error())
	}
	var xe *exec.ExitError
	if errors.As(err, &xe) {
		return xe.Error()
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Op + ": " + errnoText(pe.Err)
	}
	var le *os.LinkError
	if errors.As(err, &le) {
		return le.Op + ": " + errnoText(le.Err)
	}
	var se *os.SyscallError
	if errors.As(err, &se) {
		return se.Syscall + ": " + errnoText(se.Err)
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno.Error()
	}
	return scrubText(err.Error())
}

// errnoText ist der Text einer Fehlerart des Systems; andere Fehler werden wie üblich bereinigt.
func errnoText(err error) string {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno.Error()
	}
	return scrubText(err.Error())
}

var (
	quotedRe = regexp.MustCompile(`"(?:[^"\\]|\\.)*"|'[^']*'|` + "`[^`]*`")
	slashRe  = regexp.MustCompile(`\S*/\S*`)
)

// scrubText entfernt aus einem Fehlertext, was Pfade oder Namen tragen kann.
func scrubText(s string) string {
	s = quotedRe.ReplaceAllString(s, `"-"`)
	s = slashRe.ReplaceAllString(s, "-")
	if len(s) > 300 {
		s = s[:300]
	}
	return s
}

// sanitizeAttr ersetzt Fehler in einer Angabe durch ErrClass; canceled meldet, ob einer davon ein
// abgebrochener Kontext war.
func sanitizeAttr(a slog.Attr, canceled *bool) slog.Attr {
	switch a.Value.Kind() {
	case slog.KindAny:
		if err, ok := a.Value.Any().(error); ok && err != nil {
			if canceled != nil && errors.Is(err, context.Canceled) {
				*canceled = true
			}
			return slog.String(a.Key, ErrClass(err))
		}
	case slog.KindGroup:
		as := a.Value.Group()
		out := make([]slog.Attr, len(as))
		for i, g := range as {
			out[i] = sanitizeAttr(g, canceled)
		}
		return slog.Attr{Key: a.Key, Value: slog.GroupValue(out...)}
	}
	return a
}

// sanitizeRecord bereinigt alle Angaben eines Eintrags. Ein abgebrochener Kontext (der Browser
// hat die Anfrage beendet, der Server fährt herunter) ist kein Fehler des Servers: solche
// Einträge gehen höchstens als Info ins Log.
func sanitizeRecord(r slog.Record) slog.Record {
	canceled := false
	out := slog.NewRecord(r.Time, r.Level, r.Message, r.PC)
	r.Attrs(func(a slog.Attr) bool {
		out.AddAttrs(sanitizeAttr(a, &canceled))
		return true
	})
	if canceled && out.Level > slog.LevelInfo {
		out.Level = slog.LevelInfo
	}
	return out
}
