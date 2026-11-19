package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	router := httprouter.New()

	router.NotFound = http.HandlerFunc(app.notFoundResponse)
	router.MethodNotAllowed = http.HandlerFunc(app.methodNotAllowedResponse)

	router.HandlerFunc(http.MethodGet, "/healthz", app.healthcheckHandler)
	router.HandlerFunc(http.MethodGet, "/readyz", app.readyzHandler)

	router.HandlerFunc(http.MethodPost, "/v1/auth/login", app.loginHandler)
	router.HandlerFunc(http.MethodPost, "/v1/auth/refresh", app.refreshTokenHandler)
	router.HandlerFunc(http.MethodGet, "/v1/me", app.requireAuthentication(app.meHandler))
	router.HandlerFunc(http.MethodPost, "/v1/auth/logout", app.logoutHandler)

	return app.logRequests(app.rateLimit(app.authenticate(router)))
}
