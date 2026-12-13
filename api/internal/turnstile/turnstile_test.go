package turnstile

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestVerify(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		want    bool
		wantErr bool
	}{
		{name: "valid", status: 200, body: `{"success":true,"action":"login"}`, want: true},
		{name: "rejected", status: 200, body: `{"success":false,"error-codes":["invalid-input-response"]}`},
		{name: "testing key", status: 200, body: `{"success":true,"metadata":{"result_with_testing_key":true}}`, want: true},
		{name: "cloudflare error", status: 500, wantErr: true},
		{name: "bad json", status: 200, body: `not json`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got url.Values
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("ParseForm: %v", err)
				}
				got = r.PostForm
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer srv.Close()

			c := New("test-secret")
			c.url = srv.URL

			ok, err := c.Verify(context.Background(), "tok", "203.0.113.7")
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if ok != tt.want {
				t.Errorf("ok = %v, want %v", ok, tt.want)
			}
			if got.Get("secret") != "test-secret" || got.Get("response") != "tok" || got.Get("remoteip") != "203.0.113.7" {
				t.Errorf("form = %v", got)
			}
		})
	}
}
