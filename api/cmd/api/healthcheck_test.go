package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestHealthCheck(t *testing.T) {
	app := &application{logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()

	app.routes().ServeHTTP(response, request)

	var body map[string]string
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("status = %q, want %q", body["status"], "ok")
	}

	got := response.Header().Get("Content-Type")
	want := "application/json"
	if got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}

	if response.Code != http.StatusOK {
		t.Errorf("Code = %d, want 200", response.Code)
	}
}

func TestReadyzUnavailable(t *testing.T) {
	var logs bytes.Buffer
	app := &application{logger: slog.New(slog.NewTextHandler(&logs, nil))}

	pool, err := pgxpool.New(context.Background(), "postgresql://x:x@127.0.0.1:1/x")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	app.db = pool

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()

	app.routes().ServeHTTP(rec, req)

	assertProblem(t, rec, problemDetails{
		Type: "about:blank", Title: "Service Unavailable", Status: 503,
		Detail:   "The service is not ready to handle requests.",
		Instance: "/readyz",
	})
	if strings.Contains(rec.Body.String(), "127.0.0.1") {
		t.Error("response leaks connection details")
	}
	if !strings.Contains(logs.String(), "127.0.0.1") {
		t.Errorf("log missing the cause: %s", logs.String())
	}
}
