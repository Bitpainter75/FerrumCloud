package auth

import (
	"context"
	"errors"
)

// ErrLastAdmin: die Änderung ließe FerrumCloud ohne Administratorkonto zurück.
var ErrLastAdmin = errors.New("last administrator")

// List gibt alle Konten nach Benutzernamen sortiert zurück.
func (s *Users) List(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+userColumns+" FROM users ORDER BY username COLLATE NOCASE")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// Bedingung, die in UPDATE und DELETE verhindert, dass das letzte Administratorkonto
// verschwindet. Sie steht in derselben Anweisung wie die Änderung, damit zwei gleichzeitige
// Anfragen nicht beide die Prüfung bestehen.
const notLastAdmin = `NOT (is_admin = 1 AND (SELECT COUNT(*) FROM users WHERE is_admin = 1) <= 1)`

// Delete löscht ein Konto samt Sitzungen, Gruppenzugehörigkeiten und Rechten (über die
// Fremdschlüssel und Trigger der Datenbank).
func (s *Users) Delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM users WHERE id = ? AND "+notLastAdmin, id)
	if err != nil {
		return err
	}
	return s.explainNoChange(ctx, res, id)
}

// SetPassword setzt ein neues Kennwort und beendet alle Sitzungen des Kontos. Wer das
// Kennwort eines anderen ändert, will meist genau das: ein mitgelesenes Kennwort entwerten.
func (s *Users) SetPassword(ctx context.Context, id int64, password string) error {
	if err := ValidatePassword(password); err != nil {
		return err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "UPDATE users SET password_hash = ? WHERE id = ?", hash, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

// SetAdmin gibt oder entzieht Administratorrechte. Das letzte Administratorkonto behält sie.
func (s *Users) SetAdmin(ctx context.Context, id int64, admin bool) error {
	if admin {
		res, err := s.db.ExecContext(ctx, "UPDATE users SET is_admin = 1 WHERE id = ?", id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	}
	res, err := s.db.ExecContext(ctx, "UPDATE users SET is_admin = 0 WHERE id = ? AND "+notLastAdmin, id)
	if err != nil {
		return err
	}
	return s.explainNoChange(ctx, res, id)
}

// ResetTOTP entfernt den zweiten Faktor eines Kontos samt Wiederherstellungscodes, etwa nach
// Verlust des Telefons. Ein Administrator muss ihn bei der nächsten Anmeldung neu einrichten.
func (s *Users) ResetTOTP(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE users SET totp_secret = '', totp_pending = '',
		totp_enabled = 0, totp_last_counter = 0 WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM recovery_codes WHERE user_id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

// explainNoChange unterscheidet bei einer Anweisung ohne Wirkung, ob es das Konto nicht gibt
// oder ob die Bedingung zum letzten Administratorkonto gegriffen hat.
func (s *Users) explainNoChange(ctx context.Context, res interface{ RowsAffected() (int64, error) }, id int64) error {
	if n, _ := res.RowsAffected(); n > 0 {
		return nil
	}
	if _, err := s.ByID(ctx, id); err != nil {
		return err
	}
	return ErrLastAdmin
}
