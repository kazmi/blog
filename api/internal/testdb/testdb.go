package testdb

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// New creates a throwaway database on the server named by TEST_DATABASE_URL,
// applies all migrations to it, and returns a pool connected to it. The
// database is dropped when the test finishes. The test is skipped if
// TEST_DATABASE_URL is not set.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()

	adminDSN := os.Getenv("TEST_DATABASE_URL")
	if adminDSN == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("TEST_DATABASE_URL must be set in CI")
		}
		t.Skip("TEST_DATABASE_URL not set")
	}

	ctx := t.Context()
	name := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{name}.Sanitize()

	admin, err := pgx.Connect(ctx, adminDSN)
	if err != nil {
		t.Fatalf("testdb: connect to admin database: %v", err)
	}

	if _, err := admin.Exec(ctx, "CREATE DATABASE "+quoted); err != nil {
		_ = admin.Close(ctx)
		t.Fatalf("testdb: create database: %v", err)
	}

	// Registered before anything else can fail, so the database is always
	// dropped. t.Context() is already cancelled when cleanups run, so use a
	// fresh context here.
	var pool *pgxpool.Pool
	t.Cleanup(func() {
		if pool != nil {
			pool.Close()
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if _, err := admin.Exec(ctx, "DROP DATABASE "+quoted+" WITH (FORCE)"); err != nil {
			t.Errorf("testdb: drop database %s: %v", name, err)
		}
		_ = admin.Close(ctx)
	})

	dsn := withDatabase(t, adminDSN, name)

	applyMigrations(t, dsn)

	pool, err = pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("testdb: open pool: %v", err)
	}

	return pool
}

// withDatabase returns dsn with its database name replaced.
func withDatabase(t *testing.T, dsn, name string) string {
	t.Helper()

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("testdb: parse TEST_DATABASE_URL: %v", err)
	}
	u.Path = "/" + name
	return u.String()
}

// applyMigrations runs every up migration against the database at dsn.
func applyMigrations(t *testing.T, dsn string) {
	t.Helper()

	// The pgx5 driver registers the "pgx5" scheme.
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("testdb: parse dsn: %v", err)
	}
	u.Scheme = "pgx5"

	m, err := migrate.New("file://"+migrationsDir(), u.String())
	if err != nil {
		t.Fatalf("testdb: create migrator: %v", err)
	}
	defer func() { _, _ = m.Close() }()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("testdb: apply migrations: %v", err)
	}
}

// migrationsDir finds api/migrations relative to this source file, so it
// works from any package's tests.
func migrationsDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "migrations")
}
