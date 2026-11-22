package dbconfig

import (
	"strings"
	"testing"
)

var allVars = []string{
	"DATABASE_URL", "DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE",
}

// setEnv blanks every variable the package reads, then applies overrides, so
// the test doesn't depend on what the developer's shell has exported.
func setEnv(t *testing.T, overrides map[string]string) {
	t.Helper()

	for _, k := range allVars {
		t.Setenv(k, "")
	}
	for k, v := range overrides {
		t.Setenv(k, v)
	}
}

func TestDSNDatabaseURLWins(t *testing.T) {
	setEnv(t, map[string]string{
		"DATABASE_URL": "postgresql://u:p@urlhost:5432/urldb",
		"DB_HOST":      "parthost",
		"DB_USER":      "u",
		"DB_PASSWORD":  "p",
		"DB_NAME":      "partdb",
	})

	got, err := DSN()
	if err != nil {
		t.Fatal(err)
	}
	if want := "postgresql://u:p@urlhost:5432/urldb"; got != want {
		t.Errorf("DSN() = %q, want %q", got, want)
	}
}

func TestDSNFromParts(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{
			name: "defaults",
			env: map[string]string{
				"DB_HOST": "db.example.com", "DB_USER": "app", "DB_PASSWORD": "secret", "DB_NAME": "blog",
			},
			want: "postgres://app:secret@db.example.com:5432/blog?sslmode=require",
		},
		{
			name: "port and sslmode overridden",
			env: map[string]string{
				"DB_HOST": "localhost", "DB_PORT": "5433", "DB_USER": "app",
				"DB_PASSWORD": "secret", "DB_NAME": "blog", "DB_SSLMODE": "disable",
			},
			want: "postgres://app:secret@localhost:5433/blog?sslmode=disable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.env)

			got, err := DSN()
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("DSN() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDSNMissingParts(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		mention []string
		absent  []string
	}{
		{
			name:    "nothing set",
			env:     nil,
			mention: []string{"DATABASE_URL", "DB_HOST", "DB_USER", "DB_PASSWORD", "DB_NAME"},
		},
		{
			name:    "only some set",
			env:     map[string]string{"DB_HOST": "db", "DB_USER": "app"},
			mention: []string{"DB_PASSWORD", "DB_NAME"},
			absent:  []string{"DB_HOST", "DB_USER"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.env)

			_, err := DSN()
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			for _, s := range tt.mention {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("err = %q, want it to mention %s", err, s)
				}
			}
			for _, s := range tt.absent {
				if strings.Contains(err.Error(), s) {
					t.Errorf("err = %q, should not mention %s", err, s)
				}
			}
		})
	}
}
