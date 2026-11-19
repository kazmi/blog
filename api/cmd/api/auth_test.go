package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kazmi/blog/api/internal/auth"
)

func TestLoginIssuesToken(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")

	tests := []struct {
		name    string
		payload string
	}{
		{name: "same case", payload: `{"email":"author@example.com","password":"correct horse battery"}`},
		{name: "upper case", payload: `{"email":"AUTHOR@EXAMPLE.COM","password":"correct horse battery"}`},
		{name: "mixed case", payload: `{"email":"Author@Example.com","password":"correct horse battery"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(tt.payload))
			res := httptest.NewRecorder()
			app.routes().ServeHTTP(res, req)

			if res.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", res.Code, res.Body.String())
			}
			if ct := res.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}

			var body struct {
				Token     string `json:"token"`
				ExpiresIn int    `json:"expires_in"`
			}
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			got, err := app.accessTokens.Verify(body.Token)
			if err != nil {
				t.Fatalf("token does not verify: %v", err)
			}
			if got != user.ID.String() {
				t.Errorf("token subject = %q, want %q", got, user.ID)
			}
			if want := int(accessTokenTTL.Seconds()); body.ExpiresIn != want {
				t.Errorf("expires_in = %d, want %d", body.ExpiresIn, want)
			}
		})
	}
}

func TestLoginRejectsBadCredentials(t *testing.T) {
	app := newTestAppWithDB(t)

	want := problemDetails{
		Type: "about:blank", Title: "Unauthorized", Status: 401,
		Detail: "Invalid email or password", Instance: "/v1/auth/login",
	}

	tests := []struct {
		name     string
		email    string
		password string
	}{
		{name: "wrong password", email: "author@example.com", password: "not the password"},
		{name: "password is the wrong case", email: "author@example.com", password: "CORRECT HORSE BATTERY"},
		{name: "unknown email", email: "nobody@example.com", password: "correct horse battery"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload, _ := json.Marshal(map[string]string{"email": tt.email, "password": tt.password})
			req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", bytes.NewReader(payload))
			res := httptest.NewRecorder()
			app.routes().ServeHTTP(res, req)

			var body struct {
				Title  string
				Status int
			}
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}

			if body.Title != want.Title {
				t.Errorf("got %q, want %q", body.Title, want.Title)
			}

			if body.Status != http.StatusUnauthorized {
				t.Errorf("got %d, want 401", body.Status)
			}
		})
	}
}

func TestLoginValidatesInput(t *testing.T) {
	app := newTestApp()

	emailRequired := validationError{Pointer: "#/email", Detail: "must be provided"}
	passwordRequired := validationError{Pointer: "#/password", Detail: "must be provided"}

	tests := []struct {
		name string
		body string
		want []validationError
	}{
		{"empty object", `{}`, []validationError{emailRequired, passwordRequired}},
		{"both empty", `{"email":"","password":""}`, []validationError{emailRequired, passwordRequired}},
		{"both null", `{"email":null,"password":null}`, []validationError{emailRequired, passwordRequired}},
		{"email missing", `{"password":"secret"}`, []validationError{emailRequired}},
		{"password missing", `{"email":"author@example.com"}`, []validationError{passwordRequired}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(tt.body))
			res := httptest.NewRecorder()
			app.routes().ServeHTTP(res, req)

			assertProblem(t, res, problemDetails{
				Type: validationErrorType, Title: "Unprocessable Entity", Status: 422,
				Detail: "Validation errors", Instance: "/v1/auth/login",
				Errors: tt.want,
			})
		})
	}
}

func TestLoginRejectsMalformedBody(t *testing.T) {
	app := newTestApp() // the body is rejected before any database access

	tests := []struct {
		name   string
		body   string
		detail string
	}{
		{"empty body", ``, "body must not be empty"},
		{"malformed JSON", `{"email":`, "body contains badly-formed JSON"},
		{"unknown field", `{"email":"a@b.c","password":"x","admin":true}`, `body contains unknown key "admin"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertProblem(t, postJSON(app, "/v1/auth/login", tt.body), problemDetails{
				Type: "about:blank", Title: "Bad Request", Status: 400,
				Detail: tt.detail, Instance: "/v1/auth/login",
			})
		})
	}
}

func TestLoginDatabaseFailure(t *testing.T) {
	app := newTestAppWithDB(t)
	app.db.Close()

	res := postJSON(app, "/v1/auth/login", `{"email":"author@example.com","password":"correct horse battery"}`)

	assertProblem(t, res, problemDetails{
		Type: "about:blank", Title: "Internal Server Error", Status: 500,
		Detail:   "The server encountered a problem and could not process your request",
		Instance: "/v1/auth/login",
	})
}

func TestLoginResponseHasNoSecrets(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")

	res := postJSON(app, "/v1/auth/login", `{"email":"author@example.com","password":"correct horse battery"}`)
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", res.Code, res.Body.String())
	}

	for _, secret := range []string{"correct horse battery", user.PasswordHash} {
		if strings.Contains(res.Body.String(), secret) {
			t.Errorf("response contains %q", secret)
		}
	}
}

func TestLoginIssuesRefreshToken(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")

	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login",
		strings.NewReader(`{"email":"author@example.com","password":"correct horse battery"}`))
	res := httptest.NewRecorder()
	app.routes().ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", res.Code, res.Body.String())
	}
	if got := res.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}

	var cookie *http.Cookie
	for _, c := range res.Result().Cookies() {
		if c.Name == refreshCookieName {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatalf("no %s cookie was set", refreshCookieName)
	}
	if !cookie.HttpOnly {
		t.Error("cookie is not HttpOnly")
	}
	if cookie.SameSite != http.SameSiteStrictMode {
		t.Errorf("SameSite = %v, want Strict", cookie.SameSite)
	}
	if cookie.Path != "/v1/auth" {
		t.Errorf("Path = %q, want /v1/auth", cookie.Path)
	}

	// The stored hash must match the cookie's token and belong to this user.
	got, err := app.models.RefreshTokens.Consume(t.Context(), auth.HashRefreshToken(cookie.Value))
	if err != nil {
		t.Fatalf("Consume: %v", err)
	}
	if got != user.ID {
		t.Errorf("stored token belongs to %s, want %s", got, user.ID)
	}
}
