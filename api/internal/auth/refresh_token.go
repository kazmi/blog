package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"
)

type RefreshTokenMaker struct {
	ttl time.Duration
	now func() time.Time // injectable for tests
}

func NewRefreshTokenMaker(ttl time.Duration) (*RefreshTokenMaker, error) {
	if ttl <= 0 {
		return nil, errors.New("refresh token ttl must be positive")
	}
	return &RefreshTokenMaker{ttl: ttl, now: time.Now}, nil
}

func (m *RefreshTokenMaker) Create() (token string, hash []byte, expiresAt time.Time, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, time.Time{}, err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, HashRefreshToken(token), m.now().Add(m.ttl), nil
}

func HashRefreshToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
