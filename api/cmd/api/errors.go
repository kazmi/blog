package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/kazmi/blog/api/internal/validator"
)

const validationErrorType = "https://github.com/kazmi/blog/blob/main/api/README.md#validation-errors"

type validationError struct {
	Detail  string `json:"detail"`
	Pointer string `json:"pointer"`
}

// problemDetails is an RFC 9457 problem details response body.
type problemDetails struct {
	Type     string            `json:"type"`
	Title    string            `json:"title"`
	Status   int               `json:"status"`
	Detail   string            `json:"detail,omitempty"`
	Instance string            `json:"instance,omitempty"`
	Errors   []validationError `json:"errors,omitempty"`
}

type badRequestError struct{ msg string }

func (e *badRequestError) Error() string {
	return e.msg
}

func newBadRequestError(format string, args ...any) *badRequestError {
	return &badRequestError{msg: fmt.Sprintf(format, args...)}
}

func (app *application) logError(r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
	)

	app.logger.ErrorContext(r.Context(), err.Error(), "method", method, "uri", uri)
}

func (app *application) errorResponse(w http.ResponseWriter, r *http.Request, p problemDetails) {
	err := app.write(w, p.Status, "application/problem+json", p, nil)
	if err != nil {
		app.logError(r, err)
	}
}

func (app *application) serverErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.logError(r, err)

	detail := "The server encountered a problem and could not process your request"
	app.errorResponse(w, r, problemDetails{
		Type:     "about:blank",
		Title:    http.StatusText(http.StatusInternalServerError),
		Status:   http.StatusInternalServerError,
		Detail:   detail,
		Instance: r.URL.Path,
	})
}

func (app *application) notFoundResponse(w http.ResponseWriter, r *http.Request) {
	detail := "The requested resource could not be found."
	app.errorResponse(w, r, problemDetails{
		Type:     "about:blank",
		Title:    http.StatusText(http.StatusNotFound),
		Status:   http.StatusNotFound,
		Detail:   detail,
		Instance: r.URL.Path,
	})
}

func (app *application) methodNotAllowedHandler(router chi.Routes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var methods = []string{
			http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
			http.MethodPatch, http.MethodDelete, http.MethodConnect,
			http.MethodOptions, http.MethodTrace,
		}
		var allowed []string

		for _, m := range methods {
			if router.Match(chi.NewRouteContext(), m, r.URL.Path) {
				allowed = append(allowed, m)
			}
		}

		if len(allowed) > 0 {
			w.Header().Set("Allow", strings.Join(allowed, ", "))
		}

		detail := fmt.Sprintf("%s is not supported on %s", r.Method, r.URL.Path)
		app.errorResponse(w, r, problemDetails{
			Type:     "about:blank",
			Title:    http.StatusText(http.StatusMethodNotAllowed),
			Status:   http.StatusMethodNotAllowed,
			Detail:   detail,
			Instance: r.URL.Path,
		})
	}
}

func (app *application) badRequestResponse(w http.ResponseWriter, r *http.Request, err *badRequestError) {
	app.errorResponse(w, r, problemDetails{
		Type:     "about:blank",
		Title:    http.StatusText(http.StatusBadRequest),
		Status:   http.StatusBadRequest,
		Detail:   err.Error(),
		Instance: r.URL.Path,
	})
}

func (app *application) invalidCredentialsResponse(w http.ResponseWriter, r *http.Request) {
	detail := "Invalid email or password"
	app.errorResponse(w, r, problemDetails{
		Type:     "about:blank",
		Title:    http.StatusText(http.StatusUnauthorized),
		Status:   http.StatusUnauthorized,
		Detail:   detail,
		Instance: r.URL.Path,
	})
}

func (app *application) invalidAuthenticationTokenResponse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	app.errorResponse(w, r, problemDetails{
		Type:     "about:blank",
		Title:    http.StatusText(http.StatusUnauthorized),
		Status:   http.StatusUnauthorized,
		Detail:   "Invalid or expired authentication token",
		Instance: r.URL.Path,
	})
}

func (app *application) authenticationRequiredResponse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	app.errorResponse(w, r, problemDetails{
		Type:     "about:blank",
		Title:    http.StatusText(http.StatusUnauthorized),
		Status:   http.StatusUnauthorized,
		Detail:   "You must be authenticated to access this resource",
		Instance: r.URL.Path,
	})
}

func (app *application) failedValidationResponse(w http.ResponseWriter, r *http.Request, errs []validator.Error) {
	out := make([]validationError, 0, len(errs))
	for _, e := range errs {
		out = append(out, validationError{Pointer: "#/" + e.Field, Detail: e.Detail})
	}
	app.errorResponse(w, r, problemDetails{
		Type:     validationErrorType,
		Title:    http.StatusText(http.StatusUnprocessableEntity),
		Status:   http.StatusUnprocessableEntity,
		Detail:   "Validation errors",
		Instance: r.URL.Path,
		Errors:   out,
	})
}

func (app *application) serviceUnavailableResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.logError(r, err)

	detail := "The service is not ready to handle requests."
	app.errorResponse(w, r, problemDetails{
		Type:     "about:blank",
		Title:    http.StatusText(http.StatusServiceUnavailable),
		Status:   http.StatusServiceUnavailable,
		Detail:   detail,
		Instance: r.URL.Path,
	})
}

func (app *application) rateLimitExceededResponse(w http.ResponseWriter, r *http.Request) {
	app.errorResponse(w, r, problemDetails{
		Type:     "about:blank",
		Title:    http.StatusText(http.StatusTooManyRequests),
		Status:   http.StatusTooManyRequests,
		Detail:   "Rate limit exceeded",
		Instance: r.URL.Path,
	})
}

func (app *application) conflictResponse(w http.ResponseWriter, r *http.Request, detail string) {
	app.errorResponse(w, r, problemDetails{
		Type:     "about:blank",
		Title:    http.StatusText(http.StatusConflict),
		Status:   http.StatusConflict,
		Detail:   detail,
		Instance: r.URL.Path,
	})
}
