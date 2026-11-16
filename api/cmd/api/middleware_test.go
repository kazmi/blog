package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func writeStatus(status int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
	}
}

func writeBody(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("ok"))
}

func TestLogResults(t *testing.T) {

	tests := []struct {
		name       string
		target     string
		handler    http.HandlerFunc
		wantLogged bool
		wantStatus int
		wantLevel  string
		wantPath   string
	}{
		{"implicit 200", "/x", writeBody, true, 200, "INFO", "/x"},
		{"explicit 404", "/x", writeStatus(404), true, 404, "INFO", "/x"},
		{"server error", "/x", writeStatus(500), true, 500, "ERROR", "/x"},
		{"healthz ok", "/healthz", writeBody, false, 0, "", ""},
		{"readyz 503", "/readyz", writeStatus(503), true, 503, "ERROR", "/readyz"},
		{"query string", "/x?token=abc", writeBody, true, 200, "INFO", "/x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			app := &application{logger: slog.New(slog.NewJSONHandler(&buf, nil))}

			h := app.logRequests(tt.handler)
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", tt.target, nil))

			if !tt.wantLogged {
				if buf.Len() != 0 {
					t.Fatalf("expected no log output, got %s", buf.String())
				}
				return
			}
			var got map[string]any
			if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
				t.Fatalf("log line is not JSON: %v\n%s", err, buf.String())
			}
			t.Logf("log line: %s", buf.String())
			if got["status"] != float64(tt.wantStatus) {
				t.Errorf("status = %v, want %v", got["status"], tt.wantStatus)
			}
			if got["level"] != tt.wantLevel {
				t.Errorf("level = %v, want %v", got["level"], tt.wantLevel)
			}
			if got["path"] != tt.wantPath {
				t.Errorf("path = %v, want %v", got["path"], tt.wantPath)
			}
		})
	}
}

func TestLogRequestsDebugLevel(t *testing.T) {
	var buf bytes.Buffer
	app := &application{logger: slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))}

	h := app.logRequests(http.HandlerFunc(writeBody))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/healthz", nil))

	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("log line is not JSON: %v\n%s", err, buf.String())
	}
	if got["level"] != "DEBUG" {
		t.Errorf("level = %v, want DEBUG", got["level"])
	}
}
