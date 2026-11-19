package auth

import (
	"bytes"
	"testing"
	"time"
)

const testRefreshTTL = 7 * 24 * time.Hour

func newTestRefreshMaker(t testing.TB) *RefreshTokenMaker {
	t.Helper()

	m, err := NewRefreshTokenMaker(testRefreshTTL)
	if err != nil {
		t.Fatalf("NewRefreshTokenMaker: %v", err)
	}
	m.now = func() time.Time { return t0 } // t0 is defined in access_token_test.go
	return m
}

func TestNewRefreshTokenCreate(t *testing.T) {
	m := newTestRefreshMaker(t)

	token, hash, expiresAt, err := m.Create()
	if err != nil {
		t.Fatalf("NewRefreshToken: %v", err)
	}
	if len(token) != 43 {
		t.Errorf("token length = %d, want 43", len(token))
	}
	if !bytes.Equal(hash, HashRefreshToken(token)) {
		t.Error("returned hash does not match HashRefreshToken(token)")
	}
	if len(hash) != 32 {
		t.Errorf("hash length = %d, want 32", len(hash))
	}
	if want := t0.Add(testRefreshTTL); !expiresAt.Equal(want) {
		t.Errorf("expiresAt = %v, want %v", expiresAt, want)
	}

	other, _, _, err := m.Create()
	if err != nil {
		t.Fatalf("NewRefreshToken: %v", err)
	}
	if token == other {
		t.Error("two tokens were identical")
	}
}
