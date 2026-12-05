package data

import (
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRecordNotFound = errors.New("record not found")
)

type Models struct {
	Users         UserModel
	RefreshTokens RefreshTokenModel
	Posts         PostModel
}

func NewModels(db *pgxpool.Pool) Models {
	return Models{
		Users:         UserModel{db: db},
		RefreshTokens: RefreshTokenModel{db: db},
		Posts:         PostModel{db: db},
	}
}
