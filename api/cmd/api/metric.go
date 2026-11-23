package main

import "go.opentelemetry.io/otel/metric"

type metrics struct {
	duration metric.Float64Histogram
	active   metric.Int64UpDownCounter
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

	return &metrics{duration: duration, active: active}, nil
}
