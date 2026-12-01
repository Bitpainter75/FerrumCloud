package music

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"sync"
	"time"
)

// Diagnose der Wiedergabe: der Player im Browser meldet Aussetzer, Fehler, Neuladen und Abbrüche,
// der Server schreibt sie mit slog ins Log (und, wenn eingeschaltet, ins Diagnose-Log). Gemeldet
// werden nur technische Angaben: Art, Quelle, Format, Endung, Zeiten, Zustände des Elements und
// des Browsers. Nie Pfade, Dateinamen, Titel, Künstler oder Adressen; das Konto erscheint nur als
// Nummer.

const (
	playbackLogBody     = 8 << 10 // Körper höchstens 8 KB
	playbackLogBatch    = 20      // Meldungen je Anfrage
	playbackLogPerMin   = 60      // Meldungen je Konto und Minute, der Rest fällt still weg
	playbackLogWarnMs   = 2000    // Aussetzer ab dieser Dauer als Warnung
	playbackLogMaxSecs  = 86400.0 // Stellen und Dauern bis einen Tag
	playbackLogMaxStall = 3600000 // Aussetzer bis eine Stunde
)

var (
	playbackKinds    = map[string]bool{"error": true, "retry": true, "giveup": true, "skip": true, "stall": true, "stalled": true, "switch": true}
	playbackSources  = map[string]bool{"files": true, "lyrion": true}
	playbackModes    = map[string]bool{"direct": true, "opus": true, "mp3": true}
	playbackReasons  = map[string]bool{"": true, "error": true, "ended_early": true, "play_rejected": true, "not_ready": true, "preload_error": true}
	playbackBrowsers = map[string]bool{"chrome": true, "edge": true, "firefox": true, "safari": true, "brave": true, "opera": true, "samsung": true, "other": true}
	playbackExtRe    = regexp.MustCompile(`^[a-z0-9]{0,5}$`)
)

// playbackEvent ist eine Meldung des Players. Unbekannte Felder werden abgewiesen.
type playbackEvent struct {
	Kind    string  `json:"kind"`
	Source  string  `json:"source"`
	Mode    string  `json:"mode"`
	Ext     string  `json:"ext"`
	Pos     float64 `json:"pos"`
	Dur     float64 `json:"dur"`
	Attempt int     `json:"attempt"`
	Code    int     `json:"code"`
	Net     int     `json:"net"`
	Ready   int     `json:"ready"`
	StallMs int     `json:"stallMs"`
	Ahead   float64 `json:"ahead"`
	Reason  string  `json:"reason"`
	Browser string  `json:"browser"`
	Hidden  bool    `json:"hidden"`
	SW      bool    `json:"sw"`
	Online  bool    `json:"online"`
}

func secondsOK(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 && v <= playbackLogMaxSecs
}

// valid prüft jede Angabe gegen feste Werte bzw. Bereiche.
func (e playbackEvent) valid() bool {
	return playbackKinds[e.Kind] && playbackSources[e.Source] && playbackModes[e.Mode] &&
		playbackExtRe.MatchString(e.Ext) && playbackReasons[e.Reason] && playbackBrowsers[e.Browser] &&
		secondsOK(e.Pos) && secondsOK(e.Dur) && secondsOK(e.Ahead) &&
		e.Attempt >= 0 && e.Attempt <= 10 && e.Code >= 0 && e.Code <= 4 &&
		e.Net >= 0 && e.Net <= 3 && e.Ready >= 0 && e.Ready <= 4 &&
		e.StallMs >= 0 && e.StallMs <= playbackLogMaxStall
}

// level: Fehler, Aufgeben, nicht abspielbare Titel und lange Aussetzer als Warnung.
func (e playbackEvent) level() slog.Level {
	switch e.Kind {
	case "error", "giveup", "skip":
		return slog.LevelWarn
	case "stall":
		if e.StallMs >= playbackLogWarnMs {
			return slog.LevelWarn
		}
	}
	return slog.LevelInfo
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// attrs: die Angaben für das Log. Nur Werte aus den festen Listen und Zahlen.
func (e playbackEvent) attrs(user int64) []any {
	a := []any{"user", user, "kind", e.Kind, "source", e.Source, "mode", e.Mode,
		"transcoded", e.Mode != "direct", "ext", e.Ext, "pos", round1(e.Pos), "dur", round1(e.Dur),
		"attempt", e.Attempt}
	if e.Code != 0 {
		a = append(a, "code", e.Code)
	}
	a = append(a, "net", e.Net, "ready", e.Ready)
	if e.StallMs != 0 {
		a = append(a, "stall_ms", e.StallMs)
	}
	a = append(a, "ahead", round1(e.Ahead))
	if e.Reason != "" {
		a = append(a, "reason", e.Reason)
	}
	return append(a, "browser", e.Browser, "hidden", e.Hidden, "sw", e.SW, "online", e.Online)
}

// playbackLimiter: höchstens playbackLogPerMin Meldungen je Konto in einem festen Fenster von
// einer Minute.
type playbackLimiter struct {
	mu   sync.Mutex
	win  map[int64]playbackWindow
	last time.Time
}

type playbackWindow struct {
	start time.Time
	n     int
}

// take gibt zurück, wie viele von n Meldungen noch durchgehen.
func (l *playbackLimiter) take(user int64, n int, now time.Time) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.win == nil {
		l.win = map[int64]playbackWindow{}
	}
	// Alte Fenster gelegentlich wegräumen.
	if now.Sub(l.last) > 5*time.Minute {
		for k, w := range l.win {
			if now.Sub(w.start) > time.Minute {
				delete(l.win, k)
			}
		}
		l.last = now
	}
	w := l.win[user]
	if now.Sub(w.start) > time.Minute {
		w = playbackWindow{start: now}
	}
	free := playbackLogPerMin - w.n
	if free < 0 {
		free = 0
	}
	if n > free {
		n = free
	}
	w.n += n
	l.win[user] = w
	return n
}

// handlePlaybackLog nimmt Meldungen des Players an. Antwort immer 204, wenn die Anfrage gültig ist,
// auch wenn die Grenze je Minute Meldungen verworfen hat.
func (m *Module) handlePlaybackLog(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Events []playbackEvent `json:"events"`
	}
	body, err := readLimited(w, r, playbackLogBody)
	if err != nil {
		m.fail(w, err)
		return
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || dec.More() || len(req.Events) == 0 || len(req.Events) > playbackLogBatch {
		m.fail(w, errBadRequest)
		return
	}
	for _, e := range req.Events {
		if !e.valid() {
			m.fail(w, errBadRequest)
			return
		}
	}
	u := userOf(r)
	n := m.playLog.take(u.ID, len(req.Events), m.now())
	for _, e := range req.Events[:n] {
		m.log.Log(r.Context(), e.level(), "music playback", e.attrs(u.ID)...)
	}
	w.WriteHeader(http.StatusNoContent)
}

func readLimited(w http.ResponseWriter, r *http.Request, limit int64) ([]byte, error) {
	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(http.MaxBytesReader(w, r.Body, limit)); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return nil, apiError{http.StatusRequestEntityTooLarge, "too_large"}
		}
		return nil, errBadRequest
	}
	return buf.Bytes(), nil
}
