package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type metrics struct {
	duration      metric.Float64Histogram
	active        metric.Int64UpDownCounter
	loginAttempts metric.Int64Counter
}

func newMetrics(m metric.Meter) (*metrics, error) {
	duration, err := m.Float64Histogram(
		"http.server.request.duration",
		metric.WithUnit("s"),
		metric.WithDescription("Duration of HTTP server requests."),
		metric.WithExplicitBucketBoundaries(
			0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.25, 0.5, 0.75, 1, 2.5, 5, 7.5, 10,
		),
	)
	if err != nil {
		return nil, err
	}

	active, err := m.Int64UpDownCounter(
		"http.server.active_requests",
		metric.WithUnit("{request}"),
		metric.WithDescription("Number of in-flight HTTP server requests."),
	)
	if err != nil {
		return nil, err
	}

	loginAttempts, err := m.Int64Counter(
		"auth.login.attempts",
		metric.WithUnit("{attempt}"),
		metric.WithDescription("Login attempts, by outcome."),
	)
	if err != nil {
		return nil, err
	}

	return &metrics{duration: duration, active: active, loginAttempts: loginAttempts}, nil
}

func registerPoolMetrics(m metric.Meter, pool *pgxpool.Pool) error {
	count, err := m.Int64ObservableUpDownCounter(
		"db.client.connection.count",
		metric.WithUnit("{connection}"),
		metric.WithDescription("Connections in the pool, by state."),
	)
	if err != nil {
		return err
	}

	maxConns, err := m.Int64ObservableUpDownCounter(
		"db.client.connection.max",
		metric.WithUnit("{connection}"),
		metric.WithDescription("Maximum number of connections allowed in the pool"),
	)
	if err != nil {
		return err
	}

	waits, err := m.Int64ObservableCounter(
		"db.client.connection.waits",
		metric.WithUnit("{wait}"),
		metric.WithDescription("Acquires that had to wait for a connection."),
	)
	if err != nil {
		return err
	}

	waitTime, err := m.Float64ObservableCounter(
		"db.client.connection.wait.duration",
		metric.WithUnit("s"),
		metric.WithDescription("Total time spent waiting for a connection."),
	)
	if err != nil {
		return err
	}

	_, err = m.RegisterCallback(
		func(_ context.Context, o metric.Observer) error {
			s := pool.Stat()
			state := func(v string) metric.MeasurementOption {
				return metric.WithAttributes(attribute.String("db.client.connection.state", v))
			}
			o.ObserveInt64(count, int64(s.AcquiredConns()), state("used"))
			o.ObserveInt64(count, int64(s.IdleConns()), state("idle"))
			o.ObserveInt64(maxConns, int64(s.MaxConns()))
			o.ObserveInt64(waits, s.EmptyAcquireCount())
			o.ObserveFloat64(waitTime, s.EmptyAcquireWaitTime().Seconds())
			return nil
		},
		count, maxConns, waits, waitTime)
	return err
}

func (app *application) recordLogin(ctx context.Context, outcome string) {
	app.metrics.loginAttempts.Add(ctx, 1,
		metric.WithAttributes(attribute.String("outcome", outcome)))
}
