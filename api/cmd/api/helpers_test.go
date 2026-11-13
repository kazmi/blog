package main

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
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

func TestReadJSON(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr string
	}{
		{"valid", `{"title":"hi"}`, ""},
		{"empty body", ``, "body must not be empty"},
		{"truncated", `{"title":`, "body contains badly-formed JSON"},
		{"syntax error", `{"title":hi}`, "body contains badly-formed JSON (at character 10)"},
		{"wrong type", `{"title":123}`, `body contains incorrect JSON type for field "title"`},
		{"unknown field", `{"nope":1}`, `body contains unknown key "nope"`},
		{"two values", `{"title":"a"}{"title":"b"}`, "body must only contain a single JSON value"},
		{"too large", `{"title":"` + strings.Repeat("a", 2<<20) + `"}`, "body must not be larger than 1048576 bytes"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := &application{
				config: config{env: "test"},
				logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
			}

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))

			var input struct {
				Title string `json:"title"`
			}

			err := app.readJSON(rec, req, &input)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if input.Title != "hi" {
					t.Errorf("Title = %q, want %q", input.Title, "hi")
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error %q, got nil", tt.wantErr)
			}
			if _, ok := errors.AsType[*badRequestError](err); !ok {
				t.Fatalf("error %T is not a *badRequestError", err)
			}
			if err.Error() != tt.wantErr {
				t.Errorf("error = %q, want %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestReadJSONOrFail(t *testing.T) {
	type input struct {
		Title string `json:"title"`
	}

	t.Run("valid body", func(t *testing.T) {
		app := newTestApp()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/v1/posts", strings.NewReader(`{"title":"hi"}`))

		var in input
		if ok := app.readJSONOrFail(rec, req, &in); !ok {
			t.Fatal("readJSONOrFail returned false for a valid body")
		}
		if in.Title != "hi" {
			t.Errorf("Title = %q, want %q", in.Title, "hi")
		}
		if rec.Body.Len() != 0 {
			t.Errorf("wrote a response for a valid body: %s", rec.Body.String())
		}
	})

	t.Run("client error becomes a 400", func(t *testing.T) {
		app := newTestApp()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/v1/posts", strings.NewReader(`{"nope":1}`))

		var in input
		if ok := app.readJSONOrFail(rec, req, &in); ok {
			t.Fatal("readJSONOrFail returned true for a bad body")
		}

		assertProblem(t, rec, problemDetails{
			Type: "about:blank", Title: "Bad Request", Status: 400,
			Detail:   `body contains unknown key "nope"`,
			Instance: "/v1/posts",
		})
	})

	t.Run("unexpected error becomes a 500 and is not leaked", func(t *testing.T) {
		var logs bytes.Buffer
		app := &application{logger: slog.New(slog.NewTextHandler(&logs, nil))}

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/v1/posts",
			iotest.ErrReader(errors.New("disk on fire")))

		var in input
		if ok := app.readJSONOrFail(rec, req, &in); ok {
			t.Fatal("readJSONOrFail returned true after a read failure")
		}

		assertProblem(t, rec, problemDetails{
			Type: "about:blank", Title: "Internal Server Error", Status: 500,
			Detail:   "The server encountered a problem and could not process your request",
			Instance: "/v1/posts",
		})
		if strings.Contains(rec.Body.String(), "disk on fire") {
			t.Error("response leaks the underlying error")
		}
		if !strings.Contains(logs.String(), "disk on fire") {
			t.Errorf("log missing the cause: %s", logs.String())
		}
	})
}
