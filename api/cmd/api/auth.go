package main

import (
	"errors"
	"net/http"

	"github.com/kazmi/blog/api/internal/data"
)

func (app *application) loginHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if !app.readJSONOrFail(w, r, &input) {
		return
	}

	var errs []validationError
	if input.Email == "" {
		errs = append(errs, validationError{Pointer: "#/email", Detail: "must be provided"})
	}
	if input.Password == "" {
		errs = append(errs, validationError{Pointer: "#/password", Detail: "must be provided"})
	}
	if len(errs) > 0 {
		app.failedValidationResponse(w, r, errs)
		return
	}

	user, err := app.models.Users.GetByEmail(r.Context(), input.Email)
	switch {
	case errors.Is(err, data.ErrRecordNotFound):
		app.invalidCredentialsResponse(w, r)
		return
	case err != nil:
		app.serverErrorResponse(w, r, err)
		return
	}

	if !app.hasher.Check(user.PasswordHash, input.Password) {
		app.invalidCredentialsResponse(w, r)
		return
	}

	token, err := app.accessTokens.Create(user.ID.String())
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	jwtResponse := map[string]any{
		"token":      token,
		"expires_in": int(accessTokenTTL.Seconds()),
	}
	err = app.writeJSON(w, http.StatusOK, jwtResponse, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
