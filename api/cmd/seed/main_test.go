package main

import (
	"strings"
	"testing"

	"github.com/kazmi/blog/api/internal/auth"
	"github.com/kazmi/blog/api/internal/data"
	"github.com/kazmi/blog/api/internal/testdb"
	"golang.org/x/crypto/bcrypt"
)

const (
	testEmail    = "author@example.com"
	testPassword = "a-long-enough-password"
	testName     = "Author"
)

// setSeedEnv sets every variable run() reads, so tests never depend on the
// shell. The default DATABASE_URL points at nothing, so a test that gets past
// validation by mistake fails with a connection error instead of touching a
// real database.
func setSeedEnv(t *testing.T, overrides map[string]string) {
	t.Helper()

	env := map[string]string{
		"DATABASE_URL":      "postgresql://x:x@127.0.0.1:1/x",
		"DB_HOST":           "",
		"DB_PORT":           "",
		"DB_USER":           "",
		"DB_PASSWORD":       "",
		"DB_NAME":           "",
		"DB_SSLMODE":        "",
		"SEED_EMAIL":        testEmail,
		"SEED_PASSWORD":     testPassword,
		"SEED_DISPLAY_NAME": testName,
	}
	for k, v := range overrides {
		env[k] = v
	}
	for k, v := range env {
		t.Setenv(k, v)
	}
}

func newTestHasher(t *testing.T) *auth.Hasher {
	t.Helper()

	h, err := auth.NewHasher(bcrypt.MinCost)
	if err != nil {
		t.Fatalf("NewHasher: %v", err)
	}
	return h
}

func TestRunValidation(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{"database url missing", map[string]string{"DATABASE_URL": ""}, "DATABASE_URL"},
		{"email not an address", map[string]string{"SEED_EMAIL": "not-an-email"}, "SEED_EMAIL"},
		{"email with display name", map[string]string{"SEED_EMAIL": "Author <author@example.com>"}, "SEED_EMAIL"},
		{"email missing", map[string]string{"SEED_EMAIL": ""}, "SEED_EMAIL"},
		{"password over 72 bytes", map[string]string{"SEED_PASSWORD": strings.Repeat("a", 73)}, "SEED_PASSWORD"},
		{"display name missing", map[string]string{"SEED_DISPLAY_NAME": ""}, "SEED_DISPLAY_NAME"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setSeedEnv(t, tt.env)

			err := run(newTestHasher(t))
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %q, want it to mention %q", err, tt.wantErr)
			}
		})
	}
}

func TestRunCreatesUser(t *testing.T) {
	pool := testdb.New(t)
	setSeedEnv(t, map[string]string{"DATABASE_URL": pool.Config().ConnString()})

	hasher := newTestHasher(t)
	if err := run(hasher); err != nil {
		t.Fatalf("run: %v", err)
	}

	user, err := data.NewModels(pool).Users.GetByEmail(t.Context(), testEmail)
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if user.DisplayName != testName {
		t.Errorf("DisplayName = %q, want %q", user.DisplayName, testName)
	}
	if user.PasswordHash == testPassword {
		t.Error("the password was stored in plain text")
	}
	if !hasher.Check(user.PasswordHash, testPassword) {
		t.Error("the stored hash does not match the seeded password")
	}
}

func TestRunDuplicateUser(t *testing.T) {
	pool := testdb.New(t)
	setSeedEnv(t, map[string]string{"DATABASE_URL": pool.Config().ConnString()})

	hasher := newTestHasher(t)
	if err := run(hasher); err != nil {
		t.Fatalf("first run: %v", err)
	}

	err := run(hasher)
	if err == nil {
		t.Fatal("second run: expected an error, got nil")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Errorf("err = %q, want it to say the user already exists", err)
	}
}
