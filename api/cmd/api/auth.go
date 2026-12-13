package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/kazmi/blog/api/internal/auth"
	"github.com/kazmi/blog/api/internal/data"
	"github.com/kazmi/blog/api/internal/validator"
)

func (app *application) issueTokens(ctx context.Context, userID uuid.UUID) (access, refresh string, refreshExpires time.Time, err error) {
	access, err = app.accessTokens.Create(userID.String())
	if err != nil {
		return "", "", time.Time{}, err
	}

	var hash []byte
	refresh, hash, refreshExpires, err = app.refreshTokens.Create()
	if err != nil {
		return "", "", time.Time{}, err
	}

	rt := &data.RefreshToken{UserID: userID, TokenHash: hash, ExpiresAt: refreshExpires}
	if err := app.models.RefreshTokens.Insert(ctx, rt); err != nil {
		return "", "", time.Time{}, err
	}
	return access, refresh, refreshExpires, nil
}

func (app *application) loginHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email          string `json:"email"`
		Password       string `json:"password"`
		TurnstileToken string `json:"turnstile_token"`
	}

	if !app.readJSONOrFail(w, r, &input) {
		return
	}

	v := validator.New()

	v.Check(input.Email != "", "email", "must be provided")
	v.Check(input.Password != "", "password", "must be provided")
	v.Check(input.TurnstileToken != "", "turnstile_token", "must be provided")

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	ok, err := app.checkCaptcha(r, input.TurnstileToken)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	v.Check(ok, "turnstile_token", "verification failed, try again")
	if !v.Valid() {
		app.recordLogin(r.Context(), "failure")
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	user, err := app.models.Users.GetByEmail(r.Context(), input.Email)
	switch {
	case errors.Is(err, data.ErrRecordNotFound):
		app.recordLogin(r.Context(), "failure")
		app.invalidCredentialsResponse(w, r)
		return
	case err != nil:
		app.serverErrorResponse(w, r, err)
		return
	}

	_, span := app.tracer.Start(r.Context(), "bcrypt compare")
	passwordOK := app.hasher.Check(user.PasswordHash, input.Password)
	span.End()

	if !passwordOK {
		app.recordLogin(r.Context(), "failure")
		app.invalidCredentialsResponse(w, r)
		return
	}

	access, refresh, refreshExpires, err := app.issueTokens(r.Context(), user.ID)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	app.setRefreshCookie(w, refresh, refreshExpires)
	app.recordLogin(r.Context(), "success")

	headers := http.Header{}
	headers.Set("Cache-Control", "no-store")
	jwtResponse := map[string]any{
		"token":      access,
		"expires_in": int(accessTokenTTL.Seconds()),
	}
	err = app.writeJSON(w, http.StatusOK, jwtResponse, headers)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) refreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookieName)
	if err != nil {
		app.invalidAuthenticationTokenResponse(w, r)
		return
	}

	userID, err := app.models.RefreshTokens.Consume(r.Context(), auth.HashRefreshToken(cookie.Value))
	switch {
	case errors.Is(err, data.ErrRecordNotFound):
		app.invalidAuthenticationTokenResponse(w, r)
		return
	case err != nil:
		app.serverErrorResponse(w, r, err)
		return
	}

	access, refresh, refreshExpires, err := app.issueTokens(r.Context(), userID)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	app.setRefreshCookie(w, refresh, refreshExpires)
	headers := http.Header{}
	headers.Set("Cache-Control", "no-store")
	jwtResponse := map[string]any{
		"token":      access,
		"expires_in": int(accessTokenTTL.Seconds()),
	}
	err = app.writeJSON(w, http.StatusOK, jwtResponse, headers)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) logoutHandler(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(refreshCookieName); err == nil {
		_, err = app.models.RefreshTokens.Consume(r.Context(), auth.HashRefreshToken(cookie.Value))
		if err != nil && !errors.Is(err, data.ErrRecordNotFound) {
			app.serverErrorResponse(w, r, err)
			return
		}
	}

	app.clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}
