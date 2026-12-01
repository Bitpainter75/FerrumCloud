package deploy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// rclone wird als Programm aufgerufen, nie über eine Shell, mit knapper Umgebung ohne
// Konfigurationsdatei. Der Server wird nicht als Verbindungszeichenkette angegeben, sondern als
// Remote ":sftp:" mit den Angaben als eigene Argumente (--sftp-host=...): so muss kein Wert
// maskiert werden, und kein Wert kann als weitere Option gelesen werden. Der private Schlüssel
// liegt nur für die Dauer des Aufrufs als Datei (0600) unter <data>/deploy/tmp.

// conn ist alles, was ein Aufruf über den Server wissen muss.
type conn struct {
	host       string
	port       int
	user       string
	remotePath string
	keyFile    string
	knownHosts string
}

// alwaysExcluded fehlt nie: der interne Ordner von FerrumCloud (Papierkorb, Zwischendateien).
var alwaysExcluded = []string{".ferrumnix/**"}

// sftpArgs sind die Argumente für das Remote ":sftp:". shell-type none: rclone führt auf dem
// Server keine Befehle aus (md5sum, df), es genügt reines SFTP; damit gibt es dort auch keine
// Prüfsummen, verglichen wird nach Größe und Änderungszeit.
func sftpArgs(c conn) []string {
	return []string{
		"--sftp-host=" + c.host,
		"--sftp-port=" + strconv.Itoa(c.port),
		"--sftp-user=" + c.user,
		"--sftp-key-file=" + c.keyFile,
		"--sftp-known-hosts-file=" + c.knownHosts,
		"--sftp-shell-type=none",
		"--sftp-disable-hashcheck",
		"--sftp-set-modtime=true",
	}
}

// commonArgs gelten für jeden Aufruf: Protokoll als JSON auf stderr, Statistik alle zwei
// Sekunden, Fristen für Verbindung und Stillstand, nie nach einem Kennwort fragen.
var commonArgs = []string{
	"--use-json-log",
	"--log-level=INFO",
	"--stats=2s",
	"--stats-log-level=NOTICE",
	"--contimeout=30s",
	"--timeout=5m",
	"--ask-password=false",
}

// remoteOf ist das Ziel für rclone: ":sftp:" mit absolutem Pfad. Der Pfad ist geprüft
// (normalizeRemotePath); was nach dem zweiten Doppelpunkt steht, liest rclone nur als Pfad.
func remoteOf(c conn) string { return ":sftp:" + c.remotePath }

// syncArgs baut den Aufruf einer Übertragung bzw. Vorschau. Ohne Löschen ist es copy (Dateien,
// die es nur auf dem Server gibt, bleiben), sonst sync. Symlinks werden nie gefolgt.
// Die Vorschau ist immer sync mit --dry-run: --combined kennt nur sync, nicht copy (mit echtem
// rclone 1.69 geprüft, copy bricht mit "unknown flag" ab). Kopieren und Ersetzen entscheiden
// beide gleich; was sync löschen würde, steht als "-" in der Liste und zählt ohne Löschen nur als
// "nur auf dem Server" (parseCombined).
// --no-update-dir-modtime: die Zeit eines Ordners darf nur sein Besitzer setzen. Liegen auf dem
// Server Ordner eines anderen Mitglieds der Gruppe, gäbe sonst jeder Lauf Fehler (und sync
// löschte danach nichts mehr). Für Dateien gilt das nicht: rclone lädt sie unter einem
// Zwischennamen hoch und benennt um, die neue Datei gehört also dem Benutzer des Ziels.
func syncArgs(t Target, local string, c conn, preview bool) []string {
	cmd := "copy"
	if t.DeleteExtra || preview {
		cmd = "sync"
	}
	args := []string{cmd, local, remoteOf(c)}
	args = append(args, sftpArgs(c)...)
	args = append(args, commonArgs...)
	args = append(args, "--skip-links", "--no-update-dir-modtime")
	for _, e := range alwaysExcluded {
		args = append(args, "--exclude="+e)
	}
	for _, e := range t.Excludes {
		args = append(args, "--exclude="+e)
	}
	if preview {
		// --retries=1: bei einem Fehler wiederholt rclone sonst den ganzen Abgleich (Vorgabe drei
		// Versuche) und schreibt die Liste von --combined jedes Mal neu.
		args = append(args, "--dry-run", "--combined=-", "--retries=1")
	}
	return args
}

// lsfArgs: Inhalt des Zielordners eine Ebene tief (Verbindung testen).
func lsfArgs(c conn) []string {
	args := []string{"lsf", remoteOf(c), "--max-depth=1"}
	args = append(args, sftpArgs(c)...)
	return append(args, commonArgs...)
}

// rcloneOpts steuert einen Aufruf.
type rcloneOpts struct {
	onLog    func(level, text string)
	onStats  func(Stats)
	onStdout func(line []byte)
	onSkip   func(action, object string) // Meldungen "Skipped ... as --dry-run is set"
	timeout  time.Duration
}

// rcloneResult: rc wie bei rclone (0 gut), firstError die erste Fehlermeldung, die nicht nur
// eine Folge ist, lastError die letzte, errors die Zahl der Fehlerzeilen im Protokoll.
type rcloneResult struct {
	rc         int
	firstError string
	lastError  string
	errors     int
	stdout     []byte
}

// message nennt die Ursache: rclone schließt mit Folgemeldungen ("not deleting files as there
// were IO errors", "Attempt 1/3 failed with 2 errors and: ..."), die erste echte Meldung sagt mehr.
func (r rcloneResult) message() string {
	if r.firstError != "" {
		return r.firstError
	}
	if r.lastError != "" {
		return r.lastError
	}
	return fmt.Sprintf("rclone exited with code %d", r.rc)
}

// rcloneEnv ist die Umgebung eines Aufrufs: kein SSH-Agent, keine Konfigurationsdatei (der Pfad
// zeigt auf eine Datei, die es nicht gibt), eigener Ordner für Zwischenspeicher.
func (m *Module) rcloneEnv() ([]string, error) {
	home := filepath.Join(m.dir, "home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		return nil, err
	}
	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + home,
		"LANG=C.UTF-8",
		"LC_ALL=C.UTF-8",
		"RCLONE_CONFIG=" + filepath.Join(home, "no-config.conf"),
		"RCLONE_CACHE_DIR=" + filepath.Join(home, "cache"),
	}
	if tz := os.Getenv("TZ"); tz != "" {
		env = append(env, "TZ="+tz)
	}
	return env, nil
}

// writeKeyFile legt den privaten Schlüssel für einen Aufruf ab; cleanup löscht ihn.
func (m *Module) writeKeyFile(key string) (string, func(), error) {
	tmp := filepath.Join(m.dir, "tmp")
	if err := os.MkdirAll(tmp, 0o700); err != nil {
		return "", func() {}, err
	}
	f, err := os.CreateTemp(tmp, "key-*")
	if err != nil {
		return "", func() {}, err
	}
	name := f.Name()
	cleanup := func() { os.Remove(name) }
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		cleanup()
		return "", func() {}, err
	}
	if !strings.HasSuffix(key, "\n") {
		key += "\n"
	}
	if _, err := f.WriteString(key); err != nil {
		f.Close()
		cleanup()
		return "", func() {}, err
	}
	if err := f.Close(); err != nil {
		cleanup()
		return "", func() {}, err
	}
	return name, cleanup, nil
}

// rclone ruft rclone auf. Ein Fehler kommt nur, wenn rclone gar nicht lief oder ctx endete; den
// Rückgabewert trägt das Ergebnis.
func (m *Module) rclone(ctx context.Context, opt rcloneOpts, args ...string) (rcloneResult, error) {
	var res rcloneResult
	if opt.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opt.timeout)
		defer cancel()
	}
	env, err := m.rcloneEnv()
	if err != nil {
		return res, err
	}
	cmd := exec.CommandContext(ctx, m.rclonePath, args...)
	cmd.Env = env
	cmd.Dir = m.dir
	// Abbrechen: erst SIGINT, damit rclone laufende Übertragungen sauber beendet; nach
	// killDelay hart.
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = m.killDelay
	var out limitedWriter
	var outBuf bytes.Buffer
	if opt.onStdout != nil {
		cmd.Stdout = &lineWriter{fn: opt.onStdout}
	} else {
		out = limitedWriter{buf: &outBuf, max: 16 << 20}
		cmd.Stdout = &out
	}
	errw := &lineWriter{fn: func(line []byte) { handleStderr(line, &res, opt) }}
	cmd.Stderr = errw
	runErr := cmd.Run()
	errw.flush()
	if lw, ok := cmd.Stdout.(*lineWriter); ok {
		lw.flush()
	}
	res.stdout = outBuf.Bytes()
	if ctx.Err() != nil {
		res.rc = 2
		return res, ctx.Err()
	}
	if runErr != nil {
		var ee *exec.ExitError
		if errors.As(runErr, &ee) {
			res.rc = ee.ExitCode()
			if res.rc < 0 {
				res.rc = 2
			}
			return res, nil
		}
		return res, runErr
	}
	return res, nil
}

// logEntry ist eine Zeile aus --use-json-log. Ältere Fassungen schreiben "msg" schon mit dem
// Objekt davor ("a.html: Copied (new)"), neuere nur die Meldung und das Objekt eigens.
type logEntry struct {
	Level   string          `json:"level"`
	Msg     string          `json:"msg"`
	Object  string          `json:"object"`
	Skipped string          `json:"skipped"`
	Stats   *rcloneStatsRaw `json:"stats"`
}

type rcloneStatsRaw struct {
	Bytes          int64 `json:"bytes"`
	TotalBytes     int64 `json:"totalBytes"`
	Transfers      int64 `json:"transfers"`
	TotalTransfers int64 `json:"totalTransfers"`
	Deletes        int64 `json:"deletes"`
	Checks         int64 `json:"checks"`
	Errors         int64 `json:"errors"`
	Transferring   []struct {
		Name string `json:"name"`
	} `json:"transferring"`
}

// handleStderr wertet eine Zeile von stderr aus. Statistik geht an onStats, Meldungen ins
// Protokoll; Zeilen ohne JSON (etwa vor dem Start des Protokolls) erscheinen unverändert.
func handleStderr(line []byte, res *rcloneResult, opt rcloneOpts) {
	line = bytes.TrimSpace(line)
	if len(line) == 0 {
		return
	}
	var e logEntry
	if line[0] != '{' || json.Unmarshal(line, &e) != nil {
		text := firstLine(string(line))
		// Ohne JSON schreibt rclone nur, bevor das Protokoll steht, etwa bei falschen Argumenten
		// ("Error: unknown flag: ...", danach die Hilfe und "... NOTICE: Fatal error: ...").
		if strings.HasPrefix(text, "ERROR") || strings.HasPrefix(text, "Failed") || strings.HasPrefix(text, "Error:") {
			res.noteError(text)
		}
		if opt.onLog != nil {
			opt.onLog("info", text)
		}
		return
	}
	if e.Stats != nil {
		if opt.onStats != nil {
			s := Stats{Bytes: e.Stats.Bytes, TotalBytes: e.Stats.TotalBytes, Transfers: e.Stats.Transfers,
				TotalTransfers: e.Stats.TotalTransfers, Deletes: e.Stats.Deletes, Checks: e.Stats.Checks, Errors: e.Stats.Errors}
			for i, t := range e.Stats.Transferring {
				if i >= 10 {
					break
				}
				s.Current = append(s.Current, t.Name)
			}
			opt.onStats(s)
		}
		return
	}
	if e.Skipped != "" && e.Object != "" && opt.onSkip != nil {
		opt.onSkip(e.Skipped, e.Object)
		return
	}
	level := strings.ToLower(e.Level)
	switch level {
	case "debug":
		return
	case "critical", "alert", "emergency", "fatal":
		level = "error"
	case "notice":
		level = "info"
	case "info", "warning", "error":
	default:
		level = "info"
	}
	text := strings.TrimSpace(e.Msg)
	// Die fehlende Konfigurationsdatei ist Absicht (RCLONE_CONFIG zeigt ins Leere).
	if strings.HasPrefix(text, "Config file ") && strings.Contains(text, "not found") {
		return
	}
	if e.Object != "" && !strings.HasPrefix(text, e.Object) {
		text = e.Object + ": " + text
	}
	if text == "" {
		return
	}
	if level == "error" {
		res.noteError(firstLine(text))
	}
	if opt.onLog != nil {
		opt.onLog(level, text)
	}
}

// noteError zählt eine Fehlerzeile und merkt sich die erste echte und die letzte.
func (r *rcloneResult) noteError(text string) {
	r.errors++
	r.lastError = text
	if r.firstError == "" && !isFollowUpError(text) {
		r.firstError = text
	}
}

// isFollowUpError erkennt Meldungen, die nur Folge eines früheren Fehlers sind.
func isFollowUpError(text string) bool {
	return strings.HasPrefix(text, "Attempt ") || strings.Contains(text, "as there were IO errors")
}

// parseCombined liest die Ausgabe von --combined: "+ pfad" fehlt auf dem Server (neu),
// "* pfad" unterscheidet sich (geändert), "- pfad" gibt es nur auf dem Server, "! pfad" ein
// Fehler, "= pfad" gleich. deleteExtra: Dateien nur auf dem Server werden gelöscht.
// Gleiche Zeilen zählen einmal (falls rclone den Abgleich doch wiederholt). Eine Datei nur auf
// dem Server, die sync wegen eines Fehlers nicht löschen würde, steht zusätzlich als "!" da.
func parseCombined(data []byte, deleteExtra bool) *Changes {
	c := &Changes{New: []string{}, Changed: []string{}, Deleted: []string{}, Errors: []string{}}
	seen := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if len(line) < 3 || line[1] != ' ' || seen[line] {
			continue
		}
		seen[line] = true
		p := line[2:]
		switch line[0] {
		case '+':
			c.add(&c.New, p)
		case '*':
			c.add(&c.Changed, p)
		case '-':
			if deleteExtra {
				c.add(&c.Deleted, p)
			} else {
				c.OnlyOnServer++
			}
		case '!':
			c.add(&c.Errors, p)
		}
	}
	return c
}

// add nimmt einen Eintrag auf; über maxChanges hinaus wird nur noch gezählt.
func (c *Changes) add(list *[]string, p string) {
	c.Total++
	if len(c.New)+len(c.Changed)+len(c.Deleted)+len(c.Errors) >= maxChanges {
		c.Truncated = true
		return
	}
	*list = append(*list, p)
}

func (c *Changes) empty() bool {
	return c.Total == 0 && c.OnlyOnServer == 0
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 500 {
		s = s[:500]
	}
	return s
}

// lineWriter zerlegt einen Strom in Zeilen. Überlange Zeilen werden abgeschnitten.
type lineWriter struct {
	fn  func([]byte)
	buf []byte
}

const maxLine = 1 << 20

func (w *lineWriter) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		i := bytes.IndexByte(p, '\n')
		if i < 0 {
			if room := maxLine - len(w.buf); room > 0 {
				w.buf = append(w.buf, p[:min(room, len(p))]...)
			}
			break
		}
		if room := maxLine - len(w.buf); room > 0 {
			w.buf = append(w.buf, p[:min(room, i)]...)
		}
		w.fn(w.buf)
		w.buf = w.buf[:0]
		p = p[i+1:]
	}
	return n, nil
}

func (w *lineWriter) flush() {
	if len(w.buf) > 0 {
		w.fn(w.buf)
		w.buf = w.buf[:0]
	}
}

// rcloneVersion fragt die Version ab (zehn Minuten zwischengespeichert). "" heißt: rclone fehlt.
func (m *Module) rcloneVersion(ctx context.Context) string {
	m.mu.Lock()
	if !m.versionAt.IsZero() && time.Since(m.versionAt) < 10*time.Minute {
		v := m.version
		m.mu.Unlock()
		return v
	}
	m.mu.Unlock()
	v := ""
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, m.rclonePath, "version")
	if env, err := m.rcloneEnv(); err == nil {
		cmd.Env = env
	}
	if out, err := cmd.Output(); err == nil {
		f := strings.Fields(firstLine(string(out)))
		if len(f) > 1 {
			v = strings.TrimPrefix(f[1], "v")
		}
	}
	m.mu.Lock()
	m.version, m.versionAt = v, time.Now()
	m.mu.Unlock()
	return v
}
