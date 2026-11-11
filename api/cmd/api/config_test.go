package main

import "testing"

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    config
		wantErr bool
	}{
		{"defaults", nil, config{4000, "development"}, false},
		{"overrides", map[string]string{"PORT": "8080", "APP_ENV": "production"}, config{8080, "production"}, false},
		{"port not a number", map[string]string{"PORT": "abc"}, config{}, true},
		{"port out of range", map[string]string{"PORT": "70000"}, config{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Start from a clean slate so the test doesn't depend on the shell.
			t.Setenv("PORT", "")
			t.Setenv("APP_ENV", "")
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
