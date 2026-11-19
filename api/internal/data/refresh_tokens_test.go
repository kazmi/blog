package data

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazmi/blog/api/internal/testdb"
)

func setupRefreshTokens(t *testing.T) (RefreshTokenModel, *User) {
	t.Helper()

	models := NewModels(testdb.New(t))
	user := newTestUser("author@example.com")
	if err := models.Users.Insert(t.Context(), user); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	return models.RefreshTokens, user
}

func newTestRefreshToken(userID uuid.UUID, hash string, expiresIn time.Duration) *RefreshToken {
	return &RefreshToken{
		UserID:    userID,
		TokenHash: []byte(hash),
		ExpiresAt: time.Now().Add(expiresIn),
	}
}

func TestRefreshTokenInsert(t *testing.T) {
	tokens, user := setupRefreshTokens(t)

	rt := newTestRefreshToken(user.ID, "hash-1", time.Hour)
	if err := tokens.Insert(t.Context(), rt); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	if rt.ID == uuid.Nil {
		t.Error("ID was not filled in")
	}
	if rt.CreatedAt.IsZero() {
		t.Error("CreatedAt was not filled in")
	}
}

func TestRefreshTokenConsume(t *testing.T) {
	tokens, user := setupRefreshTokens(t)

	rt := newTestRefreshToken(user.ID, "hash-1", time.Hour)
	if err := tokens.Insert(t.Context(), rt); err != nil {
		t.Fatalf("Insert: %v", err)
	}

	got, err := tokens.Consume(t.Context(), rt.TokenHash)
	if err != nil {
		t.Fatalf("Consume: %v", err)
	}
	if got != user.ID {
		t.Errorf("user ID = %s, want %s", got, user.ID)
	}

	// A token works only once.
	if _, err := tokens.Consume(t.Context(), rt.TokenHash); !errors.Is(err, ErrRecordNotFound) {
		t.Errorf("second Consume error = %v, want ErrRecordNotFound", err)
	}
}

func TestRefreshTokenConsumeRejects(t *testing.T) {
	tests := []struct {
		name      string
		expiresIn time.Duration // for the stored token
		lookup    string        // hash passed to Consume
	}{
		{"unknown hash", time.Hour, "some-other-hash"},
		{"expired token", -time.Hour, "hash-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, user := setupRefreshTokens(t)

			rt := newTestRefreshToken(user.ID, "hash-1", tt.expiresIn)
			if err := tokens.Insert(t.Context(), rt); err != nil {
				t.Fatalf("Insert: %v", err)
			}

			_, err := tokens.Consume(t.Context(), []byte(tt.lookup))
			if !errors.Is(err, ErrRecordNotFound) {
				t.Errorf("error = %v, want ErrRecordNotFound", err)
			}
		})
	}
}
