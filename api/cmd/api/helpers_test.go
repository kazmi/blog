package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteJSON(t *testing.T) {
	tests := []struct {
		name   string
		status int
		data   any
		want   string
	}{
		{"map", http.StatusCreated, map[string]string{"k": "v"}, `{"k":"v"}` + "\n"},
		{"nil", http.StatusOK, nil, "null\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp()
			rec := httptest.NewRecorder()

			if err := app.writeJSON(rec, tt.status, tt.data, nil); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q", ct)
			}
			if got := rec.Body.String(); got != tt.want {
				t.Errorf("body = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWriteJSONHeaders(t *testing.T) {
	app := newTestApp()
	rec := httptest.NewRecorder()

	headers := http.Header{}
	headers.Add("Location", "/v1/posts/1")
	headers.Add("Set-Cookie", "a=1")
	headers.Add("Set-Cookie", "b=2")

	if err := app.writeJSON(rec, http.StatusCreated, nil, headers); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := rec.Header().Get("Location"); got != "/v1/posts/1" {
		t.Errorf("Location = %q", got)
	}
	if got := rec.Header().Values("Set-Cookie"); len(got) != 2 {
		t.Errorf("Set-Cookie = %v, want 2 values", got)
	}
}

func TestWriteJSONContentTypeNotOverridable(t *testing.T) {
	app := newTestApp()
	rec := httptest.NewRecorder()

	headers := http.Header{}
	headers.Add("Content-Type", "text/plain")

	if err := app.writeJSON(rec, http.StatusCreated, nil, headers); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type overrided")
	}
}
