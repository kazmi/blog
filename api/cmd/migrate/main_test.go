package main

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kazmi/blog/api/internal/testdb"
)

// emptyDB returns a pool on a database with no tables. testdb.New applies the
// migrations, so the schema is dropped again here.
func emptyDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	pool := testdb.New(t)
	for _, stmt := range []string{
		"DROP SCHEMA public CASCADE",
		"CREATE SCHEMA public",
	} {
		if _, err := pool.Exec(t.Context(), stmt); err != nil {
			t.Fatalf("reset schema: %v", err)
		}
	}
	return pool
}

func tableExists(t *testing.T, pool *pgxpool.Pool, name string) bool {
	t.Helper()

	var exists bool
	err := pool.QueryRow(t.Context(),
		`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = $1)`,
		name,
	).Scan(&exists)
	if err != nil {
		t.Fatal(err)
	}
	return exists
}

func TestRunRequiresDatabaseURL(t *testing.T) {
	for _, k := range []string{
		"DATABASE_URL", "DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE",
	} {
		t.Setenv(k, "")
	}

	err := run()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Errorf("err = %q, want it to mention DATABASE_URL", err)
	}
}

func TestRunAppliesMigrations(t *testing.T) {
	pool := emptyDB(t)
	t.Setenv("DATABASE_URL", pool.Config().ConnString())

	if err := run(); err != nil {
		t.Fatalf("run: %v", err)
	}

	for _, table := range []string{"users", "refresh_tokens"} {
		if !tableExists(t, pool, table) {
			t.Errorf("table %q missing after run", table)
		}
	}
}

func TestRunTwiceIsNoOp(t *testing.T) {
	pool := emptyDB(t)
	t.Setenv("DATABASE_URL", pool.Config().ConnString())

	if err := run(); err != nil {
		t.Fatalf("first run: %v", err)
	}
	if err := run(); err != nil {
		t.Errorf("second run: %v, want nil (no change is not an error)", err)
	}
}

func TestRunUnreachableDatabase(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgresql://x:x@127.0.0.1:1/x")

	if err := run(); err == nil {
		t.Fatal("expected a connection error, got nil")
	}
}
