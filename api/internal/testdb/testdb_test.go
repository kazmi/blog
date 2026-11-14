package testdb_test

import (
	"testing"

	"github.com/kazmi/blog/api/internal/testdb"
)

func TestNew(t *testing.T) {
	pool := testdb.New(t)

	var exists bool
	err := pool.QueryRow(t.Context(),
		`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'users')`,
	).Scan(&exists)
	if err != nil {
		t.Fatal(err)
	}
	if !exists {
		t.Error("users table missing: migrations were not applied")
	}
}
