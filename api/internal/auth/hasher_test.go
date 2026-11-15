package auth

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// newTestHasher returns a Hasher at the cheapest cost, so tests stay fast.
func newTestHasher(t testing.TB) *Hasher {
	t.Helper()

	h, err := NewHasher(bcrypt.MinCost)
	if err != nil {
		t.Fatalf("NewHasher: %v", err)
	}
	return h
}

func TestNewHasher(t *testing.T) {
	tests := []struct {
		name    string
		cost    int
		wantErr bool
	}{
		{"min cost", bcrypt.MinCost, false},
		{"default cost", DefaultCost, false},
		{"max cost", bcrypt.MaxCost, false},
		{"below min", bcrypt.MinCost - 1, true},
		{"zero", 0, true},
		{"negative", -1, true},
		{"above max", bcrypt.MaxCost + 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, err := NewHasher(tt.cost)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("NewHasher(%d) = nil error, want error", tt.cost)
				}
				if h != nil {
					t.Errorf("NewHasher(%d) returned a Hasher with an error", tt.cost)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewHasher(%d): %v", tt.cost, err)
			}
			if h == nil {
				t.Fatalf("NewHasher(%d) returned nil without an error", tt.cost)
			}
		})
	}
}

func TestHashAndCheck(t *testing.T) {
	h := newTestHasher(t)
	hash, err := h.Hash("correct horse battery")
	if err != nil {
		t.Fatalf("HasPassword: %v", err)
	}
	if hash == "correct horse battery" {
		t.Fatal("hash equals the plain password")
	}

	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{"correct password", "correct horse battery", true},
		{"wrong password", "correct horse batterz", false},
		{"different case", "Correct Horse Battery", false},
		{"empty password", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := h.Check(hash, tt.password); got != tt.want {
				t.Errorf("CheckPassword = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHashIsSalted(t *testing.T) {
	h := newTestHasher(t)
	a, err := h.Hash("same password")
	if err != nil {
		t.Fatal(err)
	}
	b, err := h.Hash("same password")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Error("two hashes of the same password are identical")
	}
}

func TestHashUsesConfiguredCost(t *testing.T) {
	h := newTestHasher(t)

	hash, err := h.Hash("any password")
	if err != nil {
		t.Fatal(err)
	}

	cost, err := bcrypt.Cost([]byte(hash))
	if err != nil {
		t.Fatalf("Cost: %v", err)
	}
	if cost != bcrypt.MinCost {
		t.Errorf("hash cost = %d, want %d", cost, bcrypt.MinCost)
	}
}

func TestCheckRejectsMalformedHash(t *testing.T) {
	h := newTestHasher(t)

	for _, hash := range []string{"", "not a bcrypt hash"} {
		if h.Check(hash, "password") {
			t.Errorf("Check(%q, ...) = true, want false", hash)
		}
	}
}
