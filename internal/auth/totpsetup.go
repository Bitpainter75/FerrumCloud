package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

// Einrichtung des zweiten Faktors. Ein neues Geheimnis wird erst vorgemerkt (totp_pending) und
// gilt erst, wenn ein Code daraus bestätigt ist. Die Bestätigung ist an genau den vorgemerkten
// Wert und an die Sitzung gebunden, die ihn angefordert hat: ersetzt eine andere Sitzung (oder
// ein anderer Tab) das vorgemerkte Geheimnis, wird nie ein Geheimnis gültig, für das kein Code
// geprüft wurde, und niemand sperrt sich mit einem fremden Geheimnis aus.

var (
	// ErrTOTPNotStarted: es ist kein Geheimnis vorgemerkt.
	ErrTOTPNotStarted = errors.New("totp setup not started")
	// ErrTOTPAlreadyEnabled: das Konto hat schon einen zweiten Faktor.
	ErrTOTPAlreadyEnabled = errors.New("totp already enabled")
	// ErrTOTPSetupSuperseded: die Einrichtung gehört nicht zu dieser Sitzung oder wurde
	// inzwischen durch eine neue ersetzt.
	ErrTOTPSetupSuperseded = errors.New("totp setup superseded")
	// ErrTOTPInvalidCode: der Code passt nicht zum vorgemerkten Geheimnis.
	ErrTOTPInvalidCode = errors.New("invalid totp code")
)

// totpSetupID ist die Kennung einer Einrichtung: abgeleitet aus dem gespeicherten Wert des
// vorgemerkten Geheimnisses (verschlüsselt mit zufälliger Nonce, also je Einrichtung eindeutig)
// und dem Hash der Sitzung. Eine neue Einrichtung ergibt eine andere Kennung, und eine andere
// Sitzung kann sie nicht nachrechnen. So braucht es keine eigene Spalte.
func totpSetupID(sealedPending, sessionToken string) string {
	sum := sha256.Sum256([]byte("fnx-totp-setup|" + hashToken(sessionToken) + "|" + sealedPending))
	return hex.EncodeToString(sum[:16])
}

// BeginTOTPSetup merkt ein neues Geheimnis vor und gibt die Kennung der Einrichtung für die
// Sitzung sessionToken zurück. Nur mit ihr lässt sich genau dieses Geheimnis in genau dieser
// Sitzung bestätigen (ConfirmTOTP). Ein schon eingerichteter zweiter Faktor bleibt unverändert.
func (s *Users) BeginTOTPSetup(ctx context.Context, id int64, secret, sessionToken string) (string, error) {
	sealed, err := s.sealTOTP(secret)
	if err != nil {
		return "", err
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE users SET totp_pending = ? WHERE id = ?", sealed, id); err != nil {
		return "", err
	}
	return totpSetupID(sealed, sessionToken), nil
}

// SetPendingTOTP merkt ein Geheimnis ohne Sitzung vor (für Tests und Werkzeuge, zusammen mit
// EnableTOTP); die Oberfläche geht über BeginTOTPSetup.
func (s *Users) SetPendingTOTP(ctx context.Context, id int64, secret string) error {
	_, err := s.BeginTOTPSetup(ctx, id, secret, "")
	return err
}

// ConfirmTOTP bestätigt die Einrichtung setupID mit einem Code. Lesen des vorgemerkten Werts,
// Prüfen von Kennung und Code und das Gültigmachen laufen in einer Transaktion, und das
// Gültigmachen verlangt genau den geprüften Wert. Der Zähler des Codes gilt als verbraucht;
// derselbe Code gilt danach nicht noch einmal zur Anmeldung. Die Sitzung sessionToken gilt
// danach als mit dem zweiten Faktor bestätigt, alle anderen Sitzungen des Kontos enden, denn
// sie entstanden ohne ihn.
func (s *Users) ConfirmTOTP(ctx context.Context, id int64, setupID, sessionToken, code string, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var sealed string
	var enabled bool
	if err := tx.QueryRowContext(ctx, "SELECT totp_pending, totp_enabled FROM users WHERE id = ?", id).
		Scan(&sealed, &enabled); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	switch {
	case enabled:
		return ErrTOTPAlreadyEnabled
	case sealed == "":
		return ErrTOTPNotStarted
	case sessionToken == "" ||
		subtle.ConstantTimeCompare([]byte(totpSetupID(sealed, sessionToken)), []byte(setupID)) != 1:
		return ErrTOTPSetupSuperseded
	}
	secret, err := s.OpenTOTP(sealed)
	if err != nil {
		return err
	}
	counter, ok := VerifyTOTP(secret, code, now)
	if !ok {
		return ErrTOTPInvalidCode
	}
	if err := enablePendingTx(ctx, tx, id, sealed, counter, sessionToken); err != nil {
		return err
	}
	return tx.Commit()
}

// EnableTOTP macht das gerade vorgemerkte Geheimnis ohne Prüfung eines Codes gültig (für Tests
// und Werkzeuge). counter ist der zuletzt verbrauchte Zähler, keepToken die Sitzung, die
// bestätigt bleibt; alle anderen enden.
func (s *Users) EnableTOTP(ctx context.Context, id int64, counter int64, keepToken string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var sealed string
	if err := tx.QueryRowContext(ctx, "SELECT totp_pending FROM users WHERE id = ?", id).Scan(&sealed); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if sealed == "" {
		return ErrNotFound
	}
	if err := enablePendingTx(ctx, tx, id, sealed, counter, keepToken); err != nil {
		if errors.Is(err, ErrTOTPSetupSuperseded) {
			return ErrNotFound
		}
		return err
	}
	return tx.Commit()
}

// enablePendingTx macht genau den vorgemerkten Wert sealed gültig (Bedingung in der Anweisung),
// bestätigt die Sitzung keepToken und beendet alle anderen Sitzungen des Kontos.
func enablePendingTx(ctx context.Context, tx *sql.Tx, id int64, sealed string, counter int64, keepToken string) error {
	res, err := tx.ExecContext(ctx, `UPDATE users SET totp_secret = totp_pending, totp_pending = '',
		totp_enabled = 1, totp_last_counter = ? WHERE id = ? AND totp_enabled = 0 AND totp_pending <> ''
		AND totp_pending = ?`, counter, id, sealed)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrTOTPSetupSuperseded
	}
	keep := ""
	if keepToken != "" {
		keep = hashToken(keepToken)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE sessions SET second_factor = 1 WHERE user_id = ? AND token_hash = ?", id, keep); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ? AND token_hash <> ?", id, keep)
	return err
}
