package data

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/kazmi/blog/api/internal/testdb"
)

func newTestUser(email string) *User {
	return &User{
		DisplayName:  "Author",
		Email:        email,
		PasswordHash: "not-a-real-hash",
	}
}

func TestUserModelInsertAndGetByEmail(t *testing.T) {
	users := NewModels(testdb.New(t)).Users

	u := newTestUser("a@example.com")
	if err := users.Insert(t.Context(), u); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	if u.ID == uuid.Nil {
		t.Error("ID was not filled in")
	}
	if u.CreatedAt.IsZero() {
		t.Error("CreatedAt was not filled in")
	}

	got, err := users.GetByEmail(t.Context(), "a@example.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if got.ID != u.ID {
		t.Errorf("ID = %s, want %s", got.ID, u.ID)
	}
	if got.DisplayName != "Author" {
		t.Errorf("DisplayName = %q, want %q", got.DisplayName, "Author")
	}
	if got.Email != "a@example.com" {
		t.Errorf("Email = %q, want %q", got.Email, "a@example.com")
	}
	if got.PasswordHash != "not-a-real-hash" {
		t.Errorf("PasswordHash = %q", got.PasswordHash)
	}
}

func TestUserModelInsertDuplicateEmail(t *testing.T) {
	tests := []struct {
		name  string
		email string
	}{
		{"same case", "a@example.com"},
		{"different case", "A@example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := NewModels(testdb.New(t)).Users

			if err := users.Insert(t.Context(), newTestUser("a@example.com")); err != nil {
				t.Fatalf("first Insert: %v", err)
			}

			err := users.Insert(t.Context(), newTestUser(tt.email))
			if !errors.Is(err, ErrDuplicateEmail) {
				t.Errorf("err = %v, want ErrDuplicateEmail", err)
			}
		})
	}
}

func TestUserModelGetByEmailIgnoresCase(t *testing.T) {
	users := NewModels(testdb.New(t)).Users

	if err := users.Insert(t.Context(), newTestUser("a@example.com")); err != nil {
		t.Fatalf("Insert: %v", err)
	}

	got, err := users.GetByEmail(t.Context(), "A@example.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if got.Email != "a@example.com" {
		t.Errorf("Email = %q, want the stored value", got.Email)
	}
}

func TestUserModelGetByEmailNotFound(t *testing.T) {
	users := NewModels(testdb.New(t)).Users

	_, err := users.GetByEmail(t.Context(), "nobody@example.com")
	if !errors.Is(err, ErrRecordNotFound) {
		t.Errorf("err = %v, want ErrRecordNotFound", err)
	}
}

func TestUserModelGetByID(t *testing.T) {
	users := NewModels(testdb.New(t)).Users

	u := newTestUser("a@example.com")
	if err := users.Insert(t.Context(), u); err != nil {
		t.Fatalf("Insert: %v", err)
	}

	got, err := users.GetByID(t.Context(), u.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ID != u.ID {
		t.Errorf("ID = %s, want %s", got.ID, u.ID)
	}
	if got.DisplayName != "Author" {
		t.Errorf("DisplayName = %q, want %q", got.DisplayName, "Author")
	}
	if got.Email != "a@example.com" {
		t.Errorf("Email = %q, want %q", got.Email, "a@example.com")
	}
	if got.PasswordHash != "not-a-real-hash" {
		t.Errorf("PasswordHash = %q", got.PasswordHash)
	}
	if got.CreatedAt.IsZero() {
		t.Error("CreatedAt was not scanned")
	}
}

func TestUserModelGetByIDNotFound(t *testing.T) {
	users := NewModels(testdb.New(t)).Users

	_, err := users.GetByID(t.Context(), uuid.New())
	if !errors.Is(err, ErrRecordNotFound) {
		t.Errorf("err = %v, want ErrRecordNotFound", err)
	}
}
