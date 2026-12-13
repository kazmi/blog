package turnstile

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	secret string
	url    string
	http   *http.Client
}

func New(secret string) *Client {
	return &Client{secret: secret, url: "https://challenges.cloudflare.com/turnstile/v0/siteverify", http: &http.Client{Timeout: 5 * time.Second}}
}

func (c *Client) Verify(ctx context.Context, token, remoteIP string) (bool, error) {
	form := url.Values{"secret": {c.secret}, "response": {token}, "remoteip": {remoteIP}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, strings.NewReader(form.Encode()))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	res, err := c.http.Do(req)
	if err != nil {
		return false, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("turnstile siteverify: status %d", res.StatusCode)
	}

	var out struct {
		Success bool   `json:"success"`
		Action  string `json:"action"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return false, err
	}

	return out.Success && out.Action == "login", nil
}
