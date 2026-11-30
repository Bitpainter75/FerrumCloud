package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"time"
)

// CreateWithTTL legt eine Sitzung mit eigener Lebensdauer an, etwa aus den Einstellungen der
// Installation. Eine Lebensdauer von 0 oder weniger heißt: die Vorgabe der Sitzungen gilt.
func (s *Sessions) CreateWithTTL(ctx context.Context, userID int64, ttl time.Duration) (string, error) {
	if ttl <= 0 {
		ttl = s.ttl
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	now := s.now()
	_, err := s.db.ExecContext(ctx, "INSERT INTO sessions(token_hash, user_id, created_at, expires_at) VALUES(?, ?, ?, ?)",
		hashToken(token), userID, now.Unix(), now.Add(ttl).Unix())
	if err != nil {
		return "", err
	}
	return token, nil
}
