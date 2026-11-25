package telemetry

import "testing"

func TestNewMeterProviderWithoutEndpoint(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", "")

	mp, err := NewMeterProvider(t.Context())
	if err != nil {
		t.Fatalf("NewMeterProvider: %v", err)
	}
	if err := mp.Shutdown(t.Context()); err != nil {
		t.Errorf("shutdown: %v", err)
	}
}

func TestNewTracerProviderWithoutEndpoint(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", "")

	tp, err := NewTraceProvider(t.Context())
	if err != nil {
		t.Fatalf("NewTraceProvider: %v", err)
	}
	if err := tp.Shutdown(t.Context()); err != nil {
		t.Errorf("shutdown: %v", err)
	}
}
