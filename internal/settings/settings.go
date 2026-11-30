// Package settings liest und schreibt Einstellungen der Installation in der Tabelle settings.
// Schlüssel der Einstellungen, die ein Administrator ändern kann, beginnen mit "cfg."; andere
// Schlüssel der Tabelle (etwa Geheimnisse) gehören den Modulen, die sie anlegen.
package settings

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
)

// Prefix kennzeichnet Einstellungen, die über den Einstellungsdialog änderbar sind.
const Prefix = "cfg."

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store { return &Store{db: db} }

// String gibt den Wert zurück oder fallback, wenn er fehlt.
func (s *Store) String(ctx context.Context, key, fallback string) string {
	var v string
	err := s.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", key).Scan(&v)
	if err != nil {
		return fallback
	}
	return v
}

// Int gibt den Wert als Zahl zurück; fehlt er oder ist er keine Zahl, gilt fallback.
func (s *Store) Int(ctx context.Context, key string, fallback int) int {
	v, err := strconv.Atoi(strings.TrimSpace(s.String(ctx, key, "")))
	if err != nil {
		return fallback
	}
	return v
}

// Set schreibt einen Wert.
func (s *Store) Set(ctx context.Context, key, value string) error {
	if key == "" {
		return errors.New("empty settings key")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO settings(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

// Delete entfernt einen Wert; danach gilt wieder die Vorgabe.
func (s *Store) Delete(ctx context.Context, key string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM settings WHERE key = ?", key)
	return err
}
