package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazmi/blog/api/internal/validator"
)

const (
	maxBodyBytes      = 1_048_576 // 1 MB
	refreshCookieName = "refresh_cookie"
)

func (app *application) write(w http.ResponseWriter, status int, contentType string, data any, headers http.Header) error {
	js, err := json.Marshal(data)
	if err != nil {
		return err
	}

	js = append(js, '\n')

	for key, values := range headers {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	_, err = w.Write(js)
	return err
}

func (app *application) writeJSON(w http.ResponseWriter, status int, data any, headers http.Header) error {
	return app.write(w, status, "application/json", data, headers)
}

func (app *application) setRefreshCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name: refreshCookieName, Value: token, Path: "/v1/auth", Expires: expires,
		HttpOnly: true, Secure: app.config.env == "production", SameSite: http.SameSiteStrictMode,
		MaxAge: int(refreshTokenTTL.Seconds()),
	})
}

func (app *application) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: refreshCookieName, Value: "", Path: "/v1/auth",
		HttpOnly: true, Secure: app.config.env == "production", SameSite: http.SameSiteStrictMode,
		MaxAge: -1,
	})
}

func (app *application) readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		if syntaxError, ok := errors.AsType[*json.SyntaxError](err); ok {
			return newBadRequestError("body contains badly-formed JSON (at character %d)", syntaxError.Offset)
		}

		if errors.Is(err, io.ErrUnexpectedEOF) {
			return newBadRequestError("body contains badly-formed JSON")
		}

		if typeError, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
			if typeError.Field != "" {
				return newBadRequestError("body contains incorrect JSON type for field %q", typeError.Field)
			}
			return newBadRequestError("body contains incorrect JSON type (at character %d)", typeError.Offset)
		}

		if errors.Is(err, io.EOF) {
			return newBadRequestError("body must not be empty")
		}

		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return newBadRequestError("body must not be larger than %d bytes", maxBodyBytes)
		}

		if name, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
			return newBadRequestError("body contains unknown key %s", name)
		}

		if _, ok := errors.AsType[*json.InvalidUnmarshalError](err); ok {
			panic(err)
		}

		return err
	}

	// A second Decode must hit EOF, otherwise the body held extra data.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return newBadRequestError("body must only contain a single JSON value")
	}

	return nil
}

func (app *application) readJSONOrFail(w http.ResponseWriter, r *http.Request, dst any) bool {
	err := app.readJSON(w, r, dst)
	if err == nil {
		return true
	}

	if bre, ok := errors.AsType[*badRequestError](err); ok {
		app.badRequestResponse(w, r, bre)
	} else {
		app.serverErrorResponse(w, r, err)
	}
	return false
}

func (app *application) readIDParam(r *http.Request) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(r, "id"))
}

func (app *application) readInt(qs url.Values, key string, defaultValue int, v *validator.Validator) int {
	s := qs.Get(key)

	if s == "" {
		return defaultValue
	}

	i, err := strconv.Atoi(s)
	if err != nil {
		v.AddError(key, "must be an integer value")
		return defaultValue
	}

	return i
}

func (app *application) readBool(qs url.Values, key string, defaultValue bool, v *validator.Validator) bool {
	s := qs.Get(key)

	if s == "" {
		return defaultValue
	}

	b, err := strconv.ParseBool(s)
	if err != nil {
		v.AddError(key, "must be a boolean value")
		return defaultValue
	}

	return b
}
