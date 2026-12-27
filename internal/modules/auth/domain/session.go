package domain

import (
	"crypto/rand"
	"encoding/base64"
	"time"

	"github.com/google/uuid"
)

const refreshTokenBytes = 32

type Session struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	RefreshToken string
	ExpiresAt    time.Time
}

func NewSession(userID uuid.UUID, now time.Time, ttl time.Duration) (Session, error) {
	secret := make([]byte, refreshTokenBytes)
	if _, err := rand.Read(secret); err != nil {
		return Session{}, err
	}
	return Session{
		ID:           uuid.New(),
		UserID:       userID,
		RefreshToken: base64.StdEncoding.EncodeToString(secret),
		ExpiresAt:    now.Add(ttl),
	}, nil
}

func (s Session) IsExpired(now time.Time) bool {
	return !s.ExpiresAt.After(now)
}
