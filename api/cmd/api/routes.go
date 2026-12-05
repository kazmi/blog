package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (app *application) routes() http.Handler {
	router := chi.NewRouter()

	router.Use(app.traceRequests)
	router.Use(app.logRequests)
	router.Use(app.recordMetrics)
	router.Use(app.recoverPanic)
	router.Use(app.enableCORS)
	router.Use(app.rateLimit)
	router.Use(app.authenticate)

	router.NotFound(app.notFoundResponse)
	router.MethodNotAllowed(app.methodNotAllowedHandler(router))

	router.Get("/healthz", app.healthcheckHandler)
	router.Get("/readyz", app.readyzHandler)

	router.Group(func(r chi.Router) {
		r.Use(app.requireAuthentication)
		r.Get("/v1/me", app.meHandler)

		r.Post("/v1/admin/posts", app.createPostHandler)
		r.Get("/v1/admin/posts/{id}", app.showPostHandler)
		r.Patch("/v1/admin/posts/{id}", app.updatePostHandler)
		r.Get("/v1/admin/posts", app.listPostsHandler)
		r.Delete("/v1/admin/posts/{id}", app.trashPostHandler)
		r.Post("/v1/admin/posts/{id}/restore", app.restorePostHandler)
		r.Delete("/v1/admin/posts/{id}/permanent", app.purgePostHandler)
	})

	router.Post("/v1/auth/login", app.loginHandler)
	router.Post("/v1/auth/refresh", app.refreshTokenHandler)
	router.Post("/v1/auth/logout", app.logoutHandler)

	return router
}
