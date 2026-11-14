package main

import "testing"

const testDSN = "postgresql://blog:secret@localhost:5432/blog"

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    config
		wantErr bool
	}{
		{
			name: "defaults",
			want: config{port: 4000, env: "development", db: dbConfig{dsn: testDSN}},
		},
		{
			name: "overrides",
			env:  map[string]string{"PORT": "8080", "APP_ENV": "production"},
			want: config{port: 8080, env: "production", db: dbConfig{dsn: testDSN}},
		},
		{
			name: "custom database url",
			env:  map[string]string{"DATABASE_URL": "postgresql://other@db:5432/x"},
			want: config{port: 4000, env: "development", db: dbConfig{dsn: "postgresql://other@db:5432/x"}},
		},
		{name: "port not a number", env: map[string]string{"PORT": "abc"}, wantErr: true},
		{name: "port out of range", env: map[string]string{"PORT": "70000"}, wantErr: true},
		{name: "missing database url", env: map[string]string{"DATABASE_URL": ""}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Start from a clean slate so the test doesn't depend on the shell.
			t.Setenv("PORT", "")
			t.Setenv("APP_ENV", "")
			t.Setenv("DATABASE_URL", testDSN)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			got, err := loadConfig()
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
