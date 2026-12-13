package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kazmi/blog/api/internal/auth"
	"github.com/kazmi/blog/api/internal/data"
	"github.com/kazmi/blog/api/internal/testdb"
	"go.opentelemetry.io/otel/metric/noop"
	"golang.org/x/crypto/bcrypt"

	tracenoop "go.opentelemetry.io/otel/trace/noop"
)

type fakeCaptcha struct {
	err error
}

func (f *fakeCaptcha) Verify(_ context.Context, token, _ string) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	return token == "good-token", nil
}

func newTestHasher(t testing.TB) *auth.Hasher {
	t.Helper()

	h, err := auth.NewHasher(bcrypt.MinCost)
	if err != nil {
		t.Fatalf("NewHasher: %v", err)
	}
	return h
}

func createTestUser(t *testing.T, app *application, email, password string) *data.User {
	t.Helper()

	hash, err := app.hasher.Hash(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	user := &data.User{DisplayName: "Test Author", Email: email, PasswordHash: hash}
	if err := app.models.Users.Insert(t.Context(), user); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	return user
}

func newTestApp() *application {
	m, err := newMetrics(noop.NewMeterProvider().Meter("test"))
	if err != nil {
		panic(err)
	}

	return &application{
		config:  config{env: "test"},
		logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		metrics: m,
		tracer:  tracenoop.NewTracerProvider().Tracer("test"),
		captcha: &fakeCaptcha{},
	}
}

func newTestAppWithDB(t *testing.T) *application {
	t.Helper()

	pool := testdb.New(t)
	accessTokens, err := auth.NewAccessTokenMaker(testSecret, accessTokenTTL) // testSecret is in config_test.go
	if err != nil {
		t.Fatalf("NewAccessTokenMaker: %v", err)
	}
	refreshTokens, err := auth.NewRefreshTokenMaker(refreshTokenTTL)
	if err != nil {
		t.Fatalf("NewRefreshTokenMaker: %v", err)
	}

	app := newTestApp()
	app.db = pool
	app.models = data.NewModels(pool)
	app.hasher = newTestHasher(t)
	app.accessTokens = accessTokens
	app.refreshTokens = refreshTokens
	return app
}

func postJSON(app *application, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	res := httptest.NewRecorder()
	app.routes().ServeHTTP(res, req)
	return res
}
