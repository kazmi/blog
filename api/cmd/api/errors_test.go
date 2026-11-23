package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/kazmi/blog/api/internal/validator"
)

func TestBadRequestErrorResponse(t *testing.T) {
	app := newTestApp()

	req := httptest.NewRequest(http.MethodPost, "/v1/posts", nil)
	rec := httptest.NewRecorder()

	app.badRequestResponse(rec, req, newBadRequestError("body must not be empty"))

	assertProblem(t, rec, problemDetails{
		Type: "about:blank", Title: "Bad Request", Status: 400,
		Detail: "body must not be empty", Instance: "/v1/posts",
	})
}

func TestInvalidCredentialsResponse(t *testing.T) {
	app := newTestApp()

	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", nil)
	rec := httptest.NewRecorder()

	app.invalidCredentialsResponse(rec, req)

	assertProblem(t, rec, problemDetails{
		Type: "about:blank", Title: "Unauthorized", Status: 401,
		Detail: "Invalid email or password", Instance: "/v1/auth/login",
	})
}

func TestFailedValidationResponse(t *testing.T) {
	app := newTestApp()

	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", nil)
	rec := httptest.NewRecorder()

	errs := []validator.Error{
		{Field: "email", Detail: "must be provided"},
		{Field: "password", Detail: "must be provided"},
	}
	want := []validationError{
		{Pointer: "#/email", Detail: "must be provided"},
		{Pointer: "#/password", Detail: "must be provided"},
	}

	app.failedValidationResponse(rec, req, errs)

	var raw struct {
		Errors []struct {
			Pointer string `json:"pointer"`
			Detail  string `json:"detail"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(raw.Errors) != len(want) {
		t.Fatalf("got %d errors, want %d", len(raw.Errors), len(want))
	}
	for i, w := range want {
		if raw.Errors[i].Pointer != w.Pointer || raw.Errors[i].Detail != w.Detail {
			t.Errorf("errors[%d] = %+v, want %+v", i, raw.Errors[i], w)
		}
	}

	assertProblem(t, rec, problemDetails{
		Type:     validationErrorType,
		Title:    "Unprocessable Entity",
		Status:   422,
		Detail:   "Validation errors",
		Instance: "/v1/auth/login",
		Errors:   want,
	})
}

func TestServerErrorResponse(t *testing.T) {
	var logs bytes.Buffer
	app := &application{logger: slog.New(slog.NewTextHandler(&logs, nil))}

	req := httptest.NewRequest(http.MethodGet, "/v1/posts", nil)
	rec := httptest.NewRecorder()
	cause := errors.New("pq: password authentication failed")

	app.serverErrorResponse(rec, req, cause)

	assertProblem(t, rec, problemDetails{
		Type: "about:blank", Title: "Internal Server Error", Status: 500,
		Detail:   "The server encountered a problem and could not process your request",
		Instance: "/v1/posts",
	})

	body := rec.Body.String()
	if strings.Contains(body, "password") || strings.Contains(body, cause.Error()) {
		t.Error("response leaks the underlying error")
	}
	if !strings.Contains(logs.String(), "password authentication failed") {
		t.Errorf("log missing the cause: %s", logs.String())
	}
	if !strings.Contains(logs.String(), "method=GET") {
		t.Errorf("log missing the method: %s", logs.String())
	}
}

func TestRouterErrors(t *testing.T) {
	tests := []struct {
		name      string
		method    string
		path      string
		want      problemDetails
		wantAllow string
	}{
		{
			name:   "unknown path",
			method: http.MethodGet,
			path:   "/unknown-path",
			want: problemDetails{
				Type: "about:blank", Title: "Not Found", Status: 404,
				Detail: "The requested resource could not be found.", Instance: "/unknown-path",
			},
		},
		{
			name:   "wrong method",
			method: http.MethodDelete,
			path:   "/healthz",
			want: problemDetails{
				Type: "about:blank", Title: "Method Not Allowed", Status: 405,
				Detail: "DELETE is not supported on /healthz", Instance: "/healthz",
			},
			wantAllow: "GET, OPTIONS",
		},
		{
			name:   "wrong method on login",
			method: http.MethodGet,
			path:   "/v1/auth/login",
			want: problemDetails{
				Type: "about:blank", Title: "Method Not Allowed", Status: 405,
				Detail: "GET is not supported on /v1/auth/login", Instance: "/v1/auth/login",
			},
			wantAllow: "OPTIONS, POST",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := &application{logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			app.routes().ServeHTTP(rec, req)

			assertProblem(t, rec, tt.want)
			if got := rec.Header().Get("Allow"); got != tt.wantAllow {
				t.Errorf("Allow = %q, want %q", got, tt.wantAllow)
			}
		})
	}
}

func assertProblem(t testing.TB, rec *httptest.ResponseRecorder, want problemDetails) {
	t.Helper()

	if rec.Code != want.Status {
		t.Errorf("status = %d, want %d", rec.Code, want.Status)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("Content-Type = %q, want application/problem+json", ct)
	}

	var got problemDetails
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %+v, want %+v", got, want)
	}
}
