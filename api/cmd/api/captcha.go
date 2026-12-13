package main

import (
	"context"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

// captcha verifies a Turnstile token. *turnstile.Client satisfies it; tests use a fake.
type captcha interface {
	Verify(ctx context.Context, token, remoteIP string) (bool, error)
}

// checkCaptcha verifies the token in its own span.
func (app *application) checkCaptcha(r *http.Request, token string) (bool, error) {
	ip, _ := app.clientIP(r)

	ctx, span := app.tracer.Start(r.Context(), "turnstile verification")
	defer span.End()

	ok, err := app.captcha.Verify(ctx, token, ip)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "turnstile siteverify failed")
		return false, err
	}
	span.SetAttributes(attribute.Bool("turnstile.success", ok))
	return ok, nil
}
