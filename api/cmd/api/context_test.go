package main

import (
	"net/http/httptest"
	"testing"

	"github.com/kazmi/blog/api/internal/data"
)

func TestContextUser(t *testing.T) {
	app := &application{}
	user := &data.User{Email: "a@example.com"}

	r := httptest.NewRequest("GET", "/", nil)
	r2 := app.contextSetUser(r, user)

	got, ok := app.contextGetUser(r2)
	if !ok || got != user {
		t.Errorf("got (%v, %v) want (%v, true)", got, ok, user)
	}

	if _, ok := app.contextGetUser(r); ok {
		t.Error("the original request should have no user")
	}
}
