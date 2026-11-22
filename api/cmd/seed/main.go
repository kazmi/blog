package main

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/kazmi/blog/api/internal/auth"
	"github.com/kazmi/blog/api/internal/data"
	"github.com/kazmi/blog/api/internal/dbconfig"
)

const (
	maxPasswordBytes = 72 // bcrypt ignores everything after 72 bytes
)

func main() {
	hasher, err := auth.NewHasher(auth.DefaultCost)
	if err != nil {
		fmt.Fprintln(os.Stderr, "seed: ", err)
		os.Exit(1)
	}
	if err := run(hasher); err != nil {
		fmt.Fprintln(os.Stderr, "seed: ", err)
		os.Exit(1)
	}
}

func run(hasher *auth.Hasher) error {
	_ = godotenv.Load()

	email := os.Getenv("SEED_EMAIL")
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return fmt.Errorf("SEED_EMAIL must be a plain email address: %w", err)
	}

	password := os.Getenv("SEED_PASSWORD")
	if len(password) > maxPasswordBytes {
		return fmt.Errorf("SEED_PASSWORD must be at most %d bytes", maxPasswordBytes)
	}

	name := os.Getenv("SEED_DISPLAY_NAME")
	if name == "" {
		return fmt.Errorf("SEED_DISPLAY_NAME is required")
	}

	dsn, err := dbconfig.DSN()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("connect to the database: %w", err)
	}

	hash, err := hasher.Hash(password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	user := &data.User{
		DisplayName:  name,
		Email:        email,
		PasswordHash: hash,
	}

	err = data.NewModels(pool).Users.Insert(ctx, user)
	switch {
	case errors.Is(err, data.ErrDuplicateEmail):
		return fmt.Errorf("a user with email %s already exists", email)
	case err != nil:
		return fmt.Errorf("insert user: %w", err)
	}

	fmt.Printf("created user %s (%s)\n", user.Email, user.ID)
	return nil
}
