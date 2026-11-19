package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	testSecret = "0123456789abcdef0123456789abcdef"
	testTTL    = 15 * time.Minute
)

// t0 is the fixed "current time" for tests, so nothing depends on the real
// clock and nothing needs to sleep.
var t0 = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func newTestMaker(t testing.TB) *AccessTokenMaker {
	t.Helper()

	m, err := NewAccessTokenMaker(testSecret, testTTL)
	if err != nil {
		t.Fatalf("NewAccessTokenMaker: %v", err)
	}
	m.now = func() time.Time { return t0 }
	return m
}

func TestAccessTokenRoundTrip(t *testing.T) {
	m := newTestMaker(t)
	const userID = "0198f2a4-7b1c-7d3e-9a52-3c4d5e6f7081"

	token, err := m.Create(userID)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if token == "" {
		t.Fatal("Create returned an empty token")
	}

	got, err := m.Verify(token)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if got != userID {
		t.Errorf("Verify = %q, want %q", got, userID)
	}
}

func TestAccessTokenExpiry(t *testing.T) {
	tests := []struct {
		name    string
		elapsed time.Duration
		wantErr error
	}{
		{"just before expiry", testTTL - time.Second, nil},
		{"at expiry", testTTL, ErrExpiredToken},
		{"after expiry", testTTL + time.Second, ErrExpiredToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestMaker(t)
			token, err := m.Create("user-1")
			if err != nil {
				t.Fatal(err)
			}

			m.now = func() time.Time { return t0.Add(tt.elapsed) }

			_, err = m.Verify(token)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestAccessTokenRejectsForgery(t *testing.T) {
	m := newTestMaker(t)

	claims := jwt.RegisteredClaims{
		Subject:   "user-1",
		Issuer:    issuer,
		IssuedAt:  jwt.NewNumericDate(t0),
		ExpiresAt: jwt.NewNumericDate(t0.Add(testTTL)),
	}

	tests := []struct {
		name   string
		method jwt.SigningMethod
		key    any
		valid  bool
	}{
		{"correct secret", jwt.SigningMethodHS256, []byte(testSecret), true},
		{"alg none", jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, false},
		{"wrong secret", jwt.SigningMethodHS256, []byte("a-different-secret-that-is-long-enough"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := jwt.NewWithClaims(tt.method, claims).SignedString(tt.key)
			if err != nil {
				t.Fatalf("sign: %v", err)
			}

			_, err = m.Verify(token)
			if tt.valid {
				if err != nil {
					t.Fatalf("Verify rejected a valid token: %v", err)
				}
				return
			}
			if !errors.Is(err, ErrInvalidToken) {
				t.Errorf("err = %v, want ErrInvalidToken", err)
			}
		})
	}
}
