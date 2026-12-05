package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
)

// Zahl am Symbol der installierten App (ungelesene Mails): je Konto abschaltbar, Vorgabe an.
// Gespeichert ohne Migration als JSON in settings unter app.badge.<Konto>, mit dem
// Anlagezeitpunkt des Kontos (wie nav.seen): eine wiederverwendete Kontonummer erbt nichts. Nur
// der abgeschaltete Zustand steht in der Tabelle, eingeschaltet entfernt den Eintrag.

type appBadgeStored struct {
	Owner int64 `json:"owner"`
	On    bool  `json:"on"`
}

func appBadgeKey(id int64) string { return "app.badge." + strconv.FormatInt(id, 10) }

// AppBadge sagt, ob das Konto die Zahl am App-Symbol sehen will. Fehler gelten als Vorgabe.
func (s *Users) AppBadge(ctx context.Context, u User) (bool, error) {
	var raw string
	err := s.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", appBadgeKey(u.ID)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return true, err
	}
	var st appBadgeStored
	if json.Unmarshal([]byte(raw), &st) != nil || st.Owner != u.CreatedAt.Unix() {
		return true, nil
	}
	return st.On, nil
}

// SetAppBadge schaltet die Zahl am App-Symbol für das Konto ein oder aus.
func (s *Users) SetAppBadge(ctx context.Context, u User, on bool) error {
	if on {
		_, err := s.db.ExecContext(ctx, "DELETE FROM settings WHERE key = ?", appBadgeKey(u.ID))
		return err
	}
	b, err := json.Marshal(appBadgeStored{Owner: u.CreatedAt.Unix(), On: false})
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO settings(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, appBadgeKey(u.ID), string(b))
	return err
}

// AppBadgeCount bestimmt die Zahl am App-Symbol für eine Push-Nachricht. unread liefert die
// zwischengespeicherte Zahl der ungelesenen Mails (ok false: unbekannt). Rückgabe ok false heißt:
// keine Angabe in der Nachricht (abgeschaltet oder unbekannt), das Gerät ändert dann nichts.
// Ist der Bereich mail für das Konto aus, ist die Zahl 0 (das Gerät entfernt sie).
func (s *Users) AppBadgeCount(ctx context.Context, userID int64, unread func(context.Context, int64) (int, bool)) (int, bool) {
	u, err := s.ByID(ctx, userID)
	if err != nil {
		return 0, false
	}
	if on, err := s.AppBadge(ctx, u); err != nil || !on {
		return 0, false
	}
	if !u.SectionOn(SectionMail) {
		return 0, true
	}
	if unread == nil {
		return 0, false
	}
	return unread(ctx, userID)
}
