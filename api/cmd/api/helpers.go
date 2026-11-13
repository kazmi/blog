package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

const maxBodyBytes = 1_048_576 // 1 MB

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

func (app *application) readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var syntaxError *json.SyntaxError
		var unmarshalTypeError *json.UnmarshalTypeError
		var maxErr *http.MaxBytesError
		var invalidUnmarshalError *json.InvalidUnmarshalError

		switch {
		case errors.As(err, &syntaxError):
			return newBadRequestError("body contains badly-formed JSON (at character %d)", syntaxError.Offset)

		case errors.Is(err, io.ErrUnexpectedEOF):
			return newBadRequestError("body contains badly-formed JSON")

		case errors.As(err, &unmarshalTypeError):
			if unmarshalTypeError.Field != "" {
				return newBadRequestError("body contains incorrect JSON type for field %q", unmarshalTypeError.Field)
			}
			return newBadRequestError("body contains incorrect JSON type (at character %d)", unmarshalTypeError.Offset)

		case errors.Is(err, io.EOF):
			return newBadRequestError("body must not be empty")

		case errors.As(err, &maxErr):
			return newBadRequestError("body must not be larger than %d bytes", maxBodyBytes)

		case strings.HasPrefix(err.Error(), "json: unknown field "):
			name := strings.TrimPrefix(err.Error(), "json: unknown field ")
			return newBadRequestError("body contains unknown key %s", name)

		case errors.As(err, &invalidUnmarshalError):
			panic(err)

		default:
			return err
		}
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

	var bre *badRequestError
	if errors.As(err, &bre) {
		app.badRequestResponse(w, r, bre)
	} else {
		app.serverErrorResponse(w, r, err)
	}
	return false
}
