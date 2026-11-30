package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"math/big"
	"strconv"
	"strings"
	"time"
)

// App-Kennwörter melden Programme wie DAVx5, iOS oder Thunderbird am DAV an (CardDAV, CalDAV),
// dazu Floccus am Lesezeichen-Abgleich (Bearer-Token, siehe Identify).
// Diese Programme können keinen zweiten Faktor; das normale Kennwort gilt am DAV deshalb nie.
// Ein App-Kennwort hat 24 zufällige Zeichen aus 32 (120 Bit): ein einfacher Hash genügt, Argon2
// wäre hier nur teuer, weil jede DAV-Anfrage sich neu anmeldet.

const (
	appPasswordLength   = 24
	appPasswordAlphabet = "abcdefghjkmnpqrstuvwxyz23456789" // ohne 0, 1, i, l, o
	// MaxAppPasswords je Konto.
	MaxAppPasswords = 20
)

var (
	ErrTooManyAppPasswords = errors.New("too many app passwords")
	ErrInvalidAppPassword  = errors.New("invalid app password")
	// ErrInvalidAppPasswordName: Name leer oder länger als 80 Zeichen.
	ErrInvalidAppPasswordName = errors.New("invalid app password name")
)

// AppPassword ist ein App-Kennwort ohne das Kennwort selbst.
type AppPassword struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Hint       string    `json:"hint"`
	CreatedAt  time.Time `json:"-"`
	LastUsedAt time.Time `json:"-"`
}

// AppPasswords ist der Zugriff auf die Tabelle app_passwords.
type AppPasswords struct {
	db  *sql.DB
	now func() time.Time
}

func NewAppPasswords(db *sql.DB) *AppPasswords { return &AppPasswords{db: db, now: time.Now} }

// normalizeAppPassword entfernt Bindestriche und Leerraum und macht alles klein. Liefert false,
// wenn das Ergebnis nicht die Form eines App-Kennworts hat (dann gar nicht erst prüfen).
func normalizeAppPassword(in string) (string, bool) {
	var b strings.Builder
	for _, r := range strings.ToLower(in) {
		switch {
		case r == '-' || r == ' ' || r == '\t':
			continue
		case strings.ContainsRune(appPasswordAlphabet, r):
			b.WriteRune(r)
		default:
			return "", false
		}
	}
	if b.Len() != appPasswordLength {
		return "", false
	}
	return b.String(), true
}

func hashAppPassword(userID int64, norm string) string {
	sum := sha256.Sum256([]byte("fnx-app:" + strconv.FormatInt(userID, 10) + ":" + norm))
	return hex.EncodeToString(sum[:])
}

func newAppPassword() (string, error) {
	max := big.NewInt(int64(len(appPasswordAlphabet)))
	var b strings.Builder
	for i := 0; i < appPasswordLength; i++ {
		if i > 0 && i%4 == 0 {
			b.WriteByte('-')
		}
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b.WriteByte(appPasswordAlphabet[n.Int64()])
	}
	return b.String(), nil
}

// Create legt ein App-Kennwort an und liefert es im Klartext; danach ist es nicht mehr lesbar.
func (s *AppPasswords) Create(ctx context.Context, userID int64, name string) (AppPassword, string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 80 {
		return AppPassword{}, "", ErrInvalidAppPasswordName
	}
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM app_passwords WHERE user_id = ? AND revoked_at = 0", userID).Scan(&n); err != nil {
		return AppPassword{}, "", err
	}
	if n >= MaxAppPasswords {
		return AppPassword{}, "", ErrTooManyAppPasswords
	}
	plain, err := newAppPassword()
	if err != nil {
		return AppPassword{}, "", err
	}
	norm, _ := normalizeAppPassword(plain)
	now := s.now()
	hint := norm[len(norm)-4:]
	res, err := s.db.ExecContext(ctx, "INSERT INTO app_passwords(user_id, name, hash, hint, created_at) VALUES(?, ?, ?, ?, ?)",
		userID, name, hashAppPassword(userID, norm), hint, now.Unix())
	if err != nil {
		return AppPassword{}, "", err
	}
	id, _ := res.LastInsertId()
	return AppPassword{ID: id, Name: name, Hint: hint, CreatedAt: now}, plain, nil
}

// List liefert die gültigen App-Kennwörter eines Kontos, neueste zuerst.
func (s *AppPasswords) List(ctx context.Context, userID int64) ([]AppPassword, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name, hint, created_at, last_used_at FROM app_passwords WHERE user_id = ? AND revoked_at = 0 ORDER BY created_at DESC, id DESC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AppPassword{}
	for rows.Next() {
		var a AppPassword
		var created, used int64
		if err := rows.Scan(&a.ID, &a.Name, &a.Hint, &created, &used); err != nil {
			return nil, err
		}
		a.CreatedAt = time.Unix(created, 0)
		if used > 0 {
			a.LastUsedAt = time.Unix(used, 0)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Revoke widerruft ein App-Kennwort des Kontos; ErrNotFound, wenn es keins (mehr) ist.
func (s *AppPasswords) Revoke(ctx context.Context, userID, id int64) error {
	res, err := s.db.ExecContext(ctx, "UPDATE app_passwords SET revoked_at = ? WHERE id = ? AND user_id = ? AND revoked_at = 0", s.now().Unix(), id, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// RevokeAll widerruft alle App-Kennwörter eines Kontos (etwa beim Notfallzugang).
func (s *AppPasswords) RevokeAll(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, "UPDATE app_passwords SET revoked_at = ? WHERE user_id = ? AND revoked_at = 0", s.now().Unix(), userID)
	return err
}

// Verify prüft ein App-Kennwort des Kontos und merkt sich die Benutzung (höchstens einmal je
// Minute geschrieben, weil Programme sich bei jeder Anfrage neu anmelden).
func (s *AppPasswords) Verify(ctx context.Context, userID int64, password string) error {
	norm, ok := normalizeAppPassword(password)
	if !ok {
		return ErrInvalidAppPassword
	}
	want := hashAppPassword(userID, norm)
	var id, used int64
	var hash string
	err := s.db.QueryRowContext(ctx, "SELECT id, hash, last_used_at FROM app_passwords WHERE hash = ? AND user_id = ? AND revoked_at = 0", want, userID).Scan(&id, &hash, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalidAppPassword
	}
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare([]byte(hash), []byte(want)) != 1 {
		return ErrInvalidAppPassword
	}
	now := s.now().Unix()
	if now-used >= 60 {
		if _, err := s.db.ExecContext(ctx, "UPDATE app_passwords SET last_used_at = ? WHERE id = ?", now, id); err != nil {
			return err
		}
	}
	return nil
}

// Identify findet das Konto zu einem App-Kennwort ohne Benutzernamen. Floccus schickt am
// Lesezeichen-Abgleich (Linkwarden-Schnittstelle) nur das Kennwort als Bearer-Token. Weil der
// Hash die Kontonummer enthält, wird jedes gültige App-Kennwort geprüft; das sind höchstens 20
// je Konto, also wenige. Die Benutzung wird wie bei Verify gemerkt.
func (s *AppPasswords) Identify(ctx context.Context, password string) (int64, error) {
	norm, ok := normalizeAppPassword(password)
	if !ok {
		return 0, ErrInvalidAppPassword
	}
	type candidate struct {
		id, userID, used int64
		hash             string
	}
	rows, err := s.db.QueryContext(ctx, "SELECT id, user_id, hash, last_used_at FROM app_passwords WHERE revoked_at = 0")
	if err != nil {
		return 0, err
	}
	var list []candidate
	for rows.Next() {
		var c candidate
		if err := rows.Scan(&c.id, &c.userID, &c.hash, &c.used); err != nil {
			rows.Close()
			return 0, err
		}
		list = append(list, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	// Erst alle Zeilen lesen, dann schreiben: die Datenbank hat nur eine Verbindung.
	var found *candidate
	for i := range list {
		want := hashAppPassword(list[i].userID, norm)
		if subtle.ConstantTimeCompare([]byte(list[i].hash), []byte(want)) == 1 && found == nil {
			found = &list[i]
		}
	}
	if found == nil {
		return 0, ErrInvalidAppPassword
	}
	now := s.now().Unix()
	if now-found.used >= 60 {
		if _, err := s.db.ExecContext(ctx, "UPDATE app_passwords SET last_used_at = ? WHERE id = ?", now, found.id); err != nil {
			return 0, err
		}
	}
	return found.userID, nil
}
