package data

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrDuplicateToken = errors.New("duplicate token")
)

type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash []byte
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

type RefreshTokenModel struct {
	db *pgxpool.Pool
}

func (m RefreshTokenModel) Insert(ctx context.Context, rt *RefreshToken) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	query := `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`

	args := []any{rt.UserID, rt.TokenHash, rt.ExpiresAt}

	return m.db.QueryRow(ctx, query, args...).Scan(&rt.ID, &rt.CreatedAt)
}

func (m RefreshTokenModel) Consume(ctx context.Context, hash []byte) (uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	query := `
		UPDATE refresh_tokens
		SET revoked_at = now()
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()
		RETURNING user_id`

	var userID uuid.UUID
	err := m.db.QueryRow(ctx, query, hash).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, ErrRecordNotFound
		}
		return uuid.Nil, err
	}
	return userID, nil
}
