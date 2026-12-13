package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kazmi/blog/api/internal/auth"
)

const (
	testDSN             = "postgresql://blog:secret@localhost:5432/blog"
	testSecret          = "0123456789abcdef0123456789abcdef"    // 32 bytes, the minimum
	testTurnstileSecret = "1x0000000000000000000000000000000AA" // Cloudflare's always-pass test secret
)

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    config
		wantErr bool
	}{
		{
			name: "defaults",
			want: config{port: 4000, env: "development", db: dbConfig{dsn: testDSN}, jwt: jwtConfig{secret: testSecret},
				turnstile: turnstileConfig{secret: testTurnstileSecret},
				limiter:   limiterConfig{rps: 2, burst: 4, enabled: true}},
		},
		{
			name: "overrides",
			env:  map[string]string{"PORT": "8080", "APP_ENV": "production"},
			want: config{port: 8080, env: "production", db: dbConfig{dsn: testDSN}, jwt: jwtConfig{secret: testSecret},
				turnstile: turnstileConfig{secret: testTurnstileSecret},
				limiter:   limiterConfig{rps: 2, burst: 4, enabled: true}},
		},
		{
			name: "custom database url",
			env:  map[string]string{"DATABASE_URL": "postgresql://other@db:5432/x"},
			want: config{port: 4000, env: "development", db: dbConfig{dsn: "postgresql://other@db:5432/x"}, jwt: jwtConfig{secret: testSecret},
				turnstile: turnstileConfig{secret: testTurnstileSecret},
				limiter:   limiterConfig{rps: 2, burst: 4, enabled: true}},
		},
		{
			name: "database from parts",
			env: map[string]string{
				"DATABASE_URL": "",
				"DB_HOST":      "db.example.com",
				"DB_USER":      "app",
				"DB_PASSWORD":  "secret",
				"DB_NAME":      "blog",
			},
			want: config{port: 4000, env: "development",
				db:        dbConfig{dsn: "postgres://app:secret@db.example.com:5432/blog?sslmode=require"},
				jwt:       jwtConfig{secret: testSecret},
				turnstile: turnstileConfig{secret: testTurnstileSecret},
				limiter:   limiterConfig{rps: 2, burst: 4, enabled: true}},
		},
		{name: "incomplete database parts", env: map[string]string{
			"DATABASE_URL": "", "DB_HOST": "db.example.com",
		}, wantErr: true},
		{name: "port not a number", env: map[string]string{"PORT": "abc"}, wantErr: true},
		{name: "port out of range", env: map[string]string{"PORT": "70000"}, wantErr: true},
		{name: "missing database url", env: map[string]string{"DATABASE_URL": ""}, wantErr: true},
		{name: "missing jwt secret", env: map[string]string{"JWT_SECRET": ""}, wantErr: true},
		{name: "jwt secret one byte short", env: map[string]string{"JWT_SECRET": strings.Repeat("x", auth.MinSecretBytes-1)}, wantErr: true},
		{name: "missing turnstile secret", env: map[string]string{"TURNSTILE_SECRET_KEY": ""}, wantErr: true},
		{name: "limiter rps zero", env: map[string]string{"LIMITER_RPS": "0"}, wantErr: true},
		{name: "limiter burst zero", env: map[string]string{"LIMITER_BURST": "0"}, wantErr: true},
		{name: "limiter enabled invalid", env: map[string]string{"LIMITER_ENABLED": "maybe"}, wantErr: true},
		{
			name: "trust proxy",
			env:  map[string]string{"TRUST_PROXY": "true"},
			want: config{port: 4000, env: "development", db: dbConfig{dsn: testDSN}, jwt: jwtConfig{secret: testSecret},
				turnstile: turnstileConfig{secret: testTurnstileSecret},
				limiter:   limiterConfig{rps: 2, burst: 4, enabled: true}, trustProxy: true},
		},
		{name: "trust proxy invalid", env: map[string]string{"TRUST_PROXY": "maybe"}, wantErr: true},
		{
			name: "cors origins",
			env:  map[string]string{"CORS_ALLOWED_ORIGINS": "https://panel.example.com,https://web.example.com"},
			want: config{port: 4000, env: "development", db: dbConfig{dsn: testDSN}, jwt: jwtConfig{secret: testSecret},
				turnstile: turnstileConfig{secret: testTurnstileSecret},
				limiter:   limiterConfig{rps: 2, burst: 4, enabled: true},
				cors:      corsConfig{trustedOrigins: []string{"https://panel.example.com", "https://web.example.com"}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Start from a clean slate so the test doesn't depend on the shell.
			t.Setenv("PORT", "")
			t.Setenv("APP_ENV", "")
			t.Setenv("DATABASE_URL", testDSN)
			t.Setenv("DB_HOST", "")
			t.Setenv("DB_PORT", "")
			t.Setenv("DB_USER", "")
			t.Setenv("DB_PASSWORD", "")
			t.Setenv("DB_NAME", "")
			t.Setenv("DB_SSLMODE", "")
			t.Setenv("JWT_SECRET", testSecret)
			t.Setenv("LIMITER_ENABLED", "")
			t.Setenv("LIMITER_RPS", "")
			t.Setenv("LIMITER_BURST", "")
			t.Setenv("TRUST_PROXY", "")
			t.Setenv("CORS_ALLOWED_ORIGINS", "")
			t.Setenv("TURNSTILE_SECRET_KEY", testTurnstileSecret)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			got, err := loadConfig()
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
