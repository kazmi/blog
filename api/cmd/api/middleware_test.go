package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kazmi/blog/api/internal/data"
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

const (
	invalidTokenDetail = "Invalid or expired authentication token"
	requiredDetail     = "You must be authenticated to access this resource"
)

func signToken(t *testing.T, secret string, claims jwt.RegisteredClaims) string {
	t.Helper()

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func TestAuthenticate(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")

	valid, err := app.accessTokens.Create(user.ID.String())
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	claims := func(subject string, expiresIn time.Duration) jwt.RegisteredClaims {
		now := time.Now()
		return jwt.RegisteredClaims{
			Subject:   subject,
			Issuer:    "blog-api",
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(now.Add(expiresIn)),
		}
	}
	expired := signToken(t, testSecret, claims(user.ID.String(), -time.Hour))
	notUUID := signToken(t, testSecret, claims("user-1", time.Hour))

	tests := []struct {
		name          string
		path          string
		authorization string
		wantStatus    int
		wantDetail    string // checked only for 401s
	}{
		{"public route without token", "/healthz", "", 200, ""},
		{"protected route without token", "/v1/me", "", 401, requiredDetail},
		{"valid token", "/v1/me", "Bearer " + valid, 200, ""},
		{"wrong scheme", "/v1/me", "Basic abc", 401, invalidTokenDetail},
		{"garbage token", "/v1/me", "Bearer not-a-jwt", 401, invalidTokenDetail},
		{"expired token", "/v1/me", "Bearer " + expired, 401, invalidTokenDetail},
		{"subject is not a uuid", "/v1/me", "Bearer " + notUUID, 401, invalidTokenDetail},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.authorization != "" {
				req.Header.Set("Authorization", tt.authorization)
			}
			res := httptest.NewRecorder()

			app.routes().ServeHTTP(res, req)

			if tt.wantStatus != http.StatusUnauthorized {
				if res.Code != tt.wantStatus {
					t.Errorf("status = %d, want %d: %s", res.Code, tt.wantStatus, res.Body.String())
				}
				return
			}

			// Fails if the handler kept running after the 401 and wrote more output.
			raw := res.Body.String()
			var single problemDetails
			if err := json.Unmarshal([]byte(raw), &single); err != nil {
				t.Fatalf("body is not a single JSON document: %v\n%s", err, raw)
			}
			assertProblem(t, res, problemDetails{
				Type: "about:blank", Title: "Unauthorized", Status: 401,
				Detail: tt.wantDetail, Instance: tt.path,
			})
			if got := res.Header().Get("WWW-Authenticate"); got != "Bearer" {
				t.Errorf("WWW-Authenticate = %q, want Bearer", got)
			}
		})
	}
}

func TestAuthenticateRejectsDeletedUser(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")

	token, err := app.accessTokens.Create(user.ID.String())
	if err != nil {
		t.Fatalf("create token: %v", err)
	}
	if _, err := app.db.Exec(t.Context(), "DELETE FROM users WHERE id = $1", user.ID); err != nil {
		t.Fatalf("delete user: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res := httptest.NewRecorder()

	app.routes().ServeHTTP(res, req)

	assertProblem(t, res, problemDetails{
		Type: "about:blank", Title: "Unauthorized", Status: 401,
		Detail: invalidTokenDetail, Instance: "/v1/me",
	})
}

func TestRequireAuthentication(t *testing.T) {
	app := newTestApp()

	called := false
	h := app.requireAuthentication(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))

	// anonymous: blocked, and next is never called
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest("GET", "/v1/me", nil))
	if res.Code != http.StatusUnauthorized || called {
		t.Errorf("anonymous: status = %d, called = %v, want 401 and false", res.Code, called)
	}

	// with a user: allowed through
	req := app.contextSetUser(httptest.NewRequest("GET", "/v1/me", nil), &data.User{})
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if !called {
		t.Error("handler was not called for an authenticated request")
	}
}

func TestRateLimit(t *testing.T) {
	app := newTestApp()
	app.config.limiter = limiterConfig{rps: 1, burst: 2, enabled: true}
	h := app.rateLimit(http.HandlerFunc(writeBody))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.RemoteAddr = "203.0.113.5:1234"

	want := []int{http.StatusOK, http.StatusOK, http.StatusTooManyRequests}
	for i, wantStatus := range want {
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != wantStatus {
			t.Errorf("request %d: status = %d, want %d", i+1, res.Code, wantStatus)
		}
	}

	req.RemoteAddr = "193.51.100.7:1234"
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Errorf("other client: status = %d, want 200", res.Code)
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name       string
		trustProxy bool
		xff        string
		want       string
	}{
		{"without a proxy it uses the remote address", false, "", "10.0.0.1"},
		{"without a proxy it ignores the header", false, "203.0.113.9", "10.0.0.1"},
		{"behind a proxy it uses the forwarded address", true, "203.0.113.9", "203.0.113.9"},
		{"behind a proxy it uses the last entry", true, "6.6.6.6, 203.0.113.9", "203.0.113.9"},
		{"behind a proxy without the header it falls back", true, "", "10.0.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp()
			app.config.trustProxy = tt.trustProxy

			req := httptest.NewRequest(http.MethodGet, "/x", nil)
			req.RemoteAddr = "10.0.0.1:5555"
			if tt.xff != "" {
				req.Header.Set("X-Forwarded-For", tt.xff)
			}

			got, err := app.clientIP(req)
			if err != nil {
				t.Fatalf("clientIP: %v", err)
			}
			if got != tt.want {
				t.Errorf("clientIP = %q, want %q", got, tt.want)
			}
		})
	}

}

func TestRateLimitBehindProxy(t *testing.T) {
	app := newTestApp()
	app.config.limiter = limiterConfig{rps: 1, burst: 1, enabled: true}
	app.config.trustProxy = true
	h := app.rateLimit(http.HandlerFunc(writeBody))

	send := func(forwardedFor string) int {
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.RemoteAddr = "10.0.0.1:1234" // the load balancer
		req.Header.Set("X-Forwarded-For", forwardedFor)
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		return res.Code
	}

	if got := send("203.0.113.5"); got != http.StatusOK {
		t.Errorf("first request: status = %d, want 200", got)
	}
	if got := send("203.0.113.5"); got != http.StatusTooManyRequests {
		t.Errorf("same caller again: status = %d, want 429", got)
	}
	if got := send("198.51.100.7"); got != http.StatusOK {
		t.Errorf("different caller, same load balancer: status = %d, want 200", got)
	}
	// A client-supplied first entry must not buy a fresh bucket.
	if got := send("1.2.3.4, 203.0.113.5"); got != http.StatusTooManyRequests {
		t.Errorf("spoofed first entry: status = %d, want 429", got)
	}
}

func TestRecoverPanic(t *testing.T) {
	app := newTestApp()

	h := app.recoverPanic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))

	req := httptest.NewRequest(http.MethodGet, "/v1/posts", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	assertProblem(t, rec, problemDetails{
		Type: "about:blank", Title: "Internal Server Error", Status: 500,
		Detail:   "The server encountered a problem and could not process your request",
		Instance: "/v1/posts",
	})
	if got := rec.Header().Get("Connection"); got != "close" {
		t.Errorf("Connection = %q, want close", got)
	}
	if strings.Contains(rec.Body.String(), "boom") {
		t.Error("response leaks the panic value")
	}
}

func TestEnableCORS(t *testing.T) {
	const trusted = "https://panel.example.com"

	newApp := func() *application {
		app := newTestApp()
		app.config.cors = corsConfig{trustedOrigins: []string{trusted}}
		return app
	}

	preflight := func(path string) *http.Request {
		req := httptest.NewRequest(http.MethodOptions, path, nil)
		req.Header.Set("Origin", trusted)
		req.Header.Set("Access-Control-Request-Method", "POST")
		return req
	}

	t.Run("other origin gets no CORS headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
		req.Header.Set("Origin", "https://evil.example")
		res := httptest.NewRecorder()
		newApp().routes().ServeHTTP(res, req)

		if got := res.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("Allow-Origin = %q, want none", got)
		}
	})

	t.Run("no origin gets no CORS headers", func(t *testing.T) {
		res := httptest.NewRecorder()
		newApp().routes().ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/v1/me", nil))

		if got := res.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("Allow-Origin = %q, want none", got)
		}
	})

	t.Run("preflight answers with the allowed methods and headers", func(t *testing.T) {
		res := httptest.NewRecorder()
		newApp().routes().ServeHTTP(res, preflight("/v1/auth/login"))

		if got := res.Header().Get("Access-Control-Allow-Origin"); got != trusted {
			t.Errorf("Allow-Origin = %q, want %q", got, trusted)
		}
		if got := res.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
			t.Errorf("Allow-Credentials = %q, want true", got)
		}
		if got := res.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, "traceparent") {
			t.Errorf("Allow-Headers = %q, want it to include traceparent", got)
		}
		if res.Header().Get("Access-Control-Allow-Methods") == "" {
			t.Error("missing Allow-Methods")
		}
	})

	t.Run("preflight from another origin is not approved", func(t *testing.T) {
		req := preflight("/v1/auth/login")
		req.Header.Set("Origin", "https://evil.example")
		res := httptest.NewRecorder()
		newApp().routes().ServeHTTP(res, req)

		if res.Code == http.StatusNoContent {
			t.Error("a preflight from another origin was approved")
		}
		if got := res.Header().Get("Access-Control-Allow-Methods"); got != "" {
			t.Errorf("Allow-Methods = %q, want none", got)
		}
	})

	t.Run("preflight needs no token", func(t *testing.T) {
		res := httptest.NewRecorder()
		newApp().routes().ServeHTTP(res, preflight("/v1/auth/login"))

		if res.Code != http.StatusNoContent {
			t.Errorf("status = %d, want 204", res.Code)
		}
	})

	t.Run("preflight is not rate limited", func(t *testing.T) {
		app := newApp()
		app.config.limiter = limiterConfig{rps: 0.001, burst: 1, enabled: true}
		h := app.routes()

		for i := 1; i <= 3; i++ {
			res := httptest.NewRecorder()
			h.ServeHTTP(res, preflight("/v1/auth/login"))
			if res.Code != http.StatusNoContent {
				t.Errorf("preflight %d: status = %d, want 204", i, res.Code)
			}
		}
	})

	t.Run("a 401 carries the CORS headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
		req.Header.Set("Origin", trusted)
		res := httptest.NewRecorder()
		newApp().routes().ServeHTTP(res, req)

		if res.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", res.Code)
		}
		if got := res.Header().Get("Access-Control-Allow-Origin"); got != trusted {
			t.Errorf("Allow-Origin = %q, want %q", got, trusted)
		}
	})

	t.Run("a 429 carries the CORS headers", func(t *testing.T) {
		app := newApp()
		app.config.limiter = limiterConfig{rps: 0.001, burst: 1, enabled: true}
		h := app.routes()

		var res *httptest.ResponseRecorder
		for i := 0; i < 2; i++ {
			req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
			req.Header.Set("Origin", trusted)
			res = httptest.NewRecorder()
			h.ServeHTTP(res, req)
		}

		if res.Code != http.StatusTooManyRequests {
			t.Fatalf("status = %d, want 429", res.Code)
		}
		if got := res.Header().Get("Access-Control-Allow-Origin"); got != trusted {
			t.Errorf("Allow-Origin = %q, want %q", got, trusted)
		}
	})
}

func TestAuthRoutesIgnoreExpiredAccessToken(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")
	refresh := seedRefreshToken(t, app, user.ID, time.Hour)
	expired := signToken(t, testSecret, jwt.RegisteredClaims{
		Subject:   user.ID.String(),
		Issuer:    "blog-api",
		IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", nil)
	req.Header.Set("Authorization", "Bearer "+expired)
	req.AddCookie(&http.Cookie{Name: refreshCookieName, Value: refresh})
	res := httptest.NewRecorder()

	app.routes().ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Errorf("status = %d, want 200: %s", res.Code, res.Body.String())
	}
}
