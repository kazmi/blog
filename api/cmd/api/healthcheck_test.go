package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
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
