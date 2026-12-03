package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"time"
)

// CreateWithTTL legt eine Sitzung mit eigener Lebensdauer an, etwa aus den Einstellungen der
// Installation. Eine Lebensdauer von 0 oder weniger heißt: die Vorgabe der Sitzungen gilt.
// secondFactor sagt, ob die Anmeldung mit dem zweiten Faktor bestätigt wurde; für ein Konto mit
// zweitem Faktor gilt nur eine bestätigte Sitzung.
func (s *Sessions) CreateWithTTL(ctx context.Context, userID int64, ttl time.Duration, secondFactor bool) (string, error) {
	if ttl <= 0 {
		ttl = s.ttl
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	now := s.now()
	_, err := s.db.ExecContext(ctx, "INSERT INTO sessions(token_hash, user_id, created_at, expires_at, second_factor) VALUES(?, ?, ?, ?, ?)",
		hashToken(token), userID, now.Unix(), now.Add(ttl).Unix(), boolInt(secondFactor))
	if err != nil {
		return "", err
	}
	return token, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
