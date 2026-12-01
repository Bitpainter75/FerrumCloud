package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"sync"
)

// Letzter Besuch je Abschnitt der Navigation: die Zahlen an den Symbolen (Leiste am Rechner,
// untere Leiste und Schublade auf dem Handy) nennen nur, was seit dem letzten Öffnen des
// Abschnitts neu ist. Gespeichert je Konto ohne Migration als JSON in settings unter
// nav.seen.<Konto>, mit dem Anlagezeitpunkt des Kontos: eine wiederverwendete Kontonummer erbt
// nichts. Werte sind Unix-Sekunden der Serverzeit, damit es auf jedem Gerät gleich gilt.

// NavSections sind die Abschnitte mit einer Zahl an ihrem Symbol.
var NavSections = []string{"docs", "mail", "watch"}

// ErrInvalidSection: unbekannter Abschnitt.
var ErrInvalidSection = errors.New("invalid section")

type navSeenStored struct {
	Owner int64            `json:"owner"`
	Seen  map[string]int64 `json:"seen"`
}

// navMu ordnet Lesen und Schreiben des Merkers, damit gleichzeitige Besuche einander nicht
// überschreiben (lesen, ändern, schreiben).
var navMu sync.Mutex

func navSeenKey(id int64) string { return "nav.seen." + strconv.FormatInt(id, 10) }

// NavSeen liefert den letzten Besuch je Abschnitt. Fehlt ein Abschnitt (erster Aufruf, neues
// Konto, neuer Abschnitt), gilt er ab jetzt als besucht und wird so gespeichert: sonst stünde
// beim ersten Mal alles Offene als neu da.
func (s *Users) NavSeen(ctx context.Context, u User) (map[string]int64, error) {
	navMu.Lock()
	defer navMu.Unlock()
	seen, err := s.loadNavSeen(ctx, u)
	if err != nil {
		return nil, err
	}
	changed := false
	now := s.now().Unix()
	for _, sec := range NavSections {
		if _, ok := seen[sec]; !ok {
			seen[sec] = now
			changed = true
		}
	}
	if changed {
		if err := s.saveNavSeen(ctx, u, seen); err != nil {
			return nil, err
		}
	}
	return seen, nil
}

// MarkNavSeen setzt den letzten Besuch eines Abschnitts auf jetzt und liefert alle Werte.
func (s *Users) MarkNavSeen(ctx context.Context, u User, section string) (map[string]int64, error) {
	if !slices.Contains(NavSections, section) {
		return nil, ErrInvalidSection
	}
	navMu.Lock()
	defer navMu.Unlock()
	seen, err := s.loadNavSeen(ctx, u)
	if err != nil {
		return nil, err
	}
	now := s.now().Unix()
	for _, sec := range NavSections {
		if _, ok := seen[sec]; !ok {
			seen[sec] = now
		}
	}
	seen[section] = now
	if err := s.saveNavSeen(ctx, u, seen); err != nil {
		return nil, err
	}
	return seen, nil
}

// loadNavSeen liest den gespeicherten Stand; nur bekannte Abschnitte zählen, ein Eintrag eines
// früheren Kontos mit derselben Nummer gilt als leer.
func (s *Users) loadNavSeen(ctx context.Context, u User) (map[string]int64, error) {
	out := map[string]int64{}
	var raw string
	err := s.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", navSeenKey(u.ID)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	var st navSeenStored
	if json.Unmarshal([]byte(raw), &st) != nil || st.Owner != u.CreatedAt.Unix() {
		return out, nil
	}
	for k, v := range st.Seen {
		if slices.Contains(NavSections, k) && v > 0 {
			out[k] = v
		}
	}
	return out, nil
}

func (s *Users) saveNavSeen(ctx context.Context, u User, seen map[string]int64) error {
	b, err := json.Marshal(navSeenStored{Owner: u.CreatedAt.Unix(), Seen: seen})
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO settings(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, navSeenKey(u.ID), string(b))
	return err
}
