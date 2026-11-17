package main

import (
	"context"
	"net/http"

	"github.com/kazmi/blog/api/internal/data"
)

type contextKey string

const userContextKey = contextKey("user")

func (app *application) contextSetUser(r *http.Request, user *data.User) *http.Request {
	ctx := context.WithValue(r.Context(), userContextKey, user)
	return r.WithContext(ctx)
}

func (app *application) contextGetUser(r *http.Request) (*data.User, bool) {
	user, ok := r.Context().Value(userContextKey).(*data.User)
	return user, ok
}
