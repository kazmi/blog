package main

import (
	"log/slog"
	"net/http"
	"time"
)

// The logResponseWriter type wraps an existing http.ResponseWriter and also
// contains a field for recording the response status code, and a boolean flag to
// indicate whether the response headers have already been written.
type logResponseWriter struct {
	wrapped       http.ResponseWriter
	statusCode    int
	headerWritten bool
}

// default status code of 200
func newLogResponseWriter(w http.ResponseWriter) *logResponseWriter {
	return &logResponseWriter{
		wrapped:    w,
		statusCode: http.StatusOK,
	}
}

func (lw *logResponseWriter) Header() http.Header {
	return lw.wrapped.Header()
}

func (lw *logResponseWriter) WriteHeader(statusCode int) {
	lw.wrapped.WriteHeader(statusCode)

	if !lw.headerWritten {
		lw.statusCode = statusCode
		lw.headerWritten = true
	}
}

func (lw *logResponseWriter) Write(b []byte) (int, error) {
	lw.headerWritten = true
	return lw.wrapped.Write(b)
}

// Unwrap() method returns the existing wrapped http.ResponseWriter
func (lw *logResponseWriter) Unwrap() http.ResponseWriter {
	return lw.wrapped
}

func (app *application) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		lw := newLogResponseWriter(w)

		next.ServeHTTP(lw, r)

		level := slog.LevelInfo
		switch {
		case lw.statusCode >= 500:
			level = slog.LevelError
		case r.URL.Path == "/healthz" || r.URL.Path == "/readyz":
			level = slog.LevelDebug
		}

		app.logger.LogAttrs(r.Context(), level, "request",
			slog.Int("status", lw.statusCode),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Duration("duration", time.Since(start)),
		)
	})
}
