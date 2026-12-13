package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazmi/blog/api/internal/auth"
	"github.com/kazmi/blog/api/internal/data"
)

func TestLoginIssuesToken(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")

	tests := []struct {
		name    string
		payload string
	}{
		{name: "same case", payload: `{"email":"author@example.com","password":"correct horse battery","turnstile_token":"good-token"}`},
		{name: "upper case", payload: `{"email":"AUTHOR@EXAMPLE.COM","password":"correct horse battery","turnstile_token":"good-token"}`},
		{name: "mixed case", payload: `{"email":"Author@Example.com","password":"correct horse battery","turnstile_token":"good-token"}`},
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
			payload, _ := json.Marshal(map[string]string{"email": tt.email, "password": tt.password, "turnstile_token": "good-token"})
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
	tokenRequired := validationError{Pointer: "#/turnstile_token", Detail: "must be provided"}
	tokenRejected := validationError{Pointer: "#/turnstile_token", Detail: "verification failed, try again"}

	tests := []struct {
		name string
		body string
		want []validationError
	}{
		{"empty object", `{}`, []validationError{emailRequired, passwordRequired, tokenRequired}},
		{"both empty", `{"email":"","password":""}`, []validationError{emailRequired, passwordRequired, tokenRequired}},
		{"both null", `{"email":null,"password":null}`, []validationError{emailRequired, passwordRequired, tokenRequired}},
		{"email missing", `{"password":"secret","turnstile_token":"good-token"}`, []validationError{emailRequired}},
		{"password missing", `{"email":"author@example.com","turnstile_token":"good-token"}`, []validationError{passwordRequired}},
		{"token missing", `{"email":"author@example.com","password":"secret"}`, []validationError{tokenRequired}},
		{"token rejected", `{"email":"author@example.com","password":"secret","turnstile_token":"bad-token"}`, []validationError{tokenRejected}},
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

func TestLoginTurnstileFailure(t *testing.T) {
	app := newTestApp()
	app.captcha = &fakeCaptcha{err: errors.New("siteverify unreachable")}

	res := postJSON(app, "/v1/auth/login", `{"email":"author@example.com","password":"secret","turnstile_token":"good-token"}`)

	assertProblem(t, res, problemDetails{
		Type: "about:blank", Title: "Internal Server Error", Status: 500,
		Detail:   "The server encountered a problem and could not process your request",
		Instance: "/v1/auth/login",
	})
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

	res := postJSON(app, "/v1/auth/login", `{"email":"author@example.com","password":"correct horse battery","turnstile_token":"good-token"}`)

	assertProblem(t, res, problemDetails{
		Type: "about:blank", Title: "Internal Server Error", Status: 500,
		Detail:   "The server encountered a problem and could not process your request",
		Instance: "/v1/auth/login",
	})
}

func TestLoginResponseHasNoSecrets(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")

	res := postJSON(app, "/v1/auth/login", `{"email":"author@example.com","password":"correct horse battery","turnstile_token":"good-token"}`)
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
		strings.NewReader(`{"email":"author@example.com","password":"correct horse battery","turnstile_token":"good-token"}`))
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

func seedRefreshToken(t *testing.T, app *application, userID uuid.UUID, expiresIn time.Duration) string {
	t.Helper()

	token, hash, _, err := app.refreshTokens.Create()
	if err != nil {
		t.Fatalf("create refresh token: %v", err)
	}
	rt := &data.RefreshToken{UserID: userID, TokenHash: hash, ExpiresAt: time.Now().Add(expiresIn)}
	if err := app.models.RefreshTokens.Insert(t.Context(), rt); err != nil {
		t.Fatalf("insert refresh token: %v", err)
	}
	return token
}

func postRefresh(app *application, cookieValue string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", nil)
	if cookieValue != "" {
		req.AddCookie(&http.Cookie{Name: refreshCookieName, Value: cookieValue})
	}
	res := httptest.NewRecorder()
	app.routes().ServeHTTP(res, req)
	return res
}

func cookieNamed(res *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range res.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestRefreshRotatesToken(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")
	old := seedRefreshToken(t, app, user.ID, time.Hour)

	res := postRefresh(app, old)
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", res.Code, res.Body.String())
	}

	var body struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if subject, err := app.accessTokens.Verify(body.Token); err != nil || subject != user.ID.String() {
		t.Errorf("access token subject = %q, err = %v, want %s", subject, err, user.ID)
	}
	if got := res.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}

	next := cookieNamed(res, refreshCookieName)
	if next == nil || next.Value == "" || next.Value == old {
		t.Fatalf("expected a new refresh cookie, got %+v", next)
	}

	// The old token is spent; the new one works.
	if res := postRefresh(app, old); res.Code != http.StatusUnauthorized {
		t.Errorf("replayed token: status = %d, want 401", res.Code)
	}
	if res := postRefresh(app, next.Value); res.Code != http.StatusOK {
		t.Errorf("new token: status = %d, want 200", res.Code)
	}
}

func TestRefreshRejects(t *testing.T) {
	tests := []struct {
		name   string
		cookie func(t *testing.T, app *application, userID uuid.UUID) string
	}{
		{"no cookie", func(*testing.T, *application, uuid.UUID) string { return "" }},
		{"unknown token", func(*testing.T, *application, uuid.UUID) string { return "not-a-real-token" }},
		{"expired token", func(t *testing.T, app *application, id uuid.UUID) string {
			return seedRefreshToken(t, app, id, -time.Hour)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestAppWithDB(t)
			user := createTestUser(t, app, "author@example.com", "correct horse battery")

			res := postRefresh(app, tt.cookie(t, app, user.ID))

			// Also fails if the handler kept running after the 401.
			var single problemDetails
			if err := json.Unmarshal(res.Body.Bytes(), &single); err != nil {
				t.Fatalf("body is not a single JSON document: %v\n%s", err, res.Body.String())
			}
			assertProblem(t, res, problemDetails{
				Type: "about:blank", Title: "Unauthorized", Status: 401,
				Detail: invalidTokenDetail, Instance: "/v1/auth/refresh",
			})

			if c := cookieNamed(res, refreshCookieName); c != nil {
				t.Errorf("refresh response set a cookie: %+v", c)
			}
		})
	}
}

func postLogout(app *application, cookieValue string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/logout", nil)
	if cookieValue != "" {
		req.AddCookie(&http.Cookie{Name: refreshCookieName, Value: cookieValue})
	}
	res := httptest.NewRecorder()
	app.routes().ServeHTTP(res, req)
	return res
}

func assertLoggedOut(t *testing.T, res *httptest.ResponseRecorder) {
	t.Helper()

	if res.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204: %s", res.Code, res.Body.String())
	}
	if res.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", res.Body.String())
	}
	if c := cookieNamed(res, refreshCookieName); c == nil || c.MaxAge >= 0 {
		t.Errorf("refresh cookie was not cleared: %+v", c)
	}
}

func TestLogoutRevokesRefreshToken(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")
	token := seedRefreshToken(t, app, user.ID, time.Hour)

	assertLoggedOut(t, postLogout(app, token))

	// The session is over: the token no longer refreshes.
	if res := postRefresh(app, token); res.Code != http.StatusUnauthorized {
		t.Errorf("refresh after logout: status = %d, want 401", res.Code)
	}
}

func TestLogoutAlwaysSucceeds(t *testing.T) {
	tests := []struct {
		name   string
		cookie func(t *testing.T, app *application, userID uuid.UUID) string
	}{
		{"no cookie", func(*testing.T, *application, uuid.UUID) string { return "" }},
		{"unknown token", func(*testing.T, *application, uuid.UUID) string { return "not-a-real-token" }},
		{"expired token", func(t *testing.T, app *application, id uuid.UUID) string {
			return seedRefreshToken(t, app, id, -time.Hour)
		}},
		{"already logged out", func(t *testing.T, app *application, id uuid.UUID) string {
			token := seedRefreshToken(t, app, id, time.Hour)
			postLogout(app, token)
			return token
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestAppWithDB(t)
			user := createTestUser(t, app, "author@example.com", "correct horse battery")

			assertLoggedOut(t, postLogout(app, tt.cookie(t, app, user.ID)))
		})
	}
}
