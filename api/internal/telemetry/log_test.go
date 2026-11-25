package telemetry

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func newTestLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(NewTraceHandler(slog.NewJSONHandler(buf, nil)))
}

func decodeLine(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()

	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("log line is not JSON: %v\n%s", err, buf.String())
	}
	return line
}

func TestTraceHandlerAddsIDs(t *testing.T) {
	traceID, _ := trace.TraceIDFromHex("0af7651916cd43dd8448eb211c80319c")
	spanID, _ := trace.SpanIDFromHex("b7ad6b7169203331")
	ctx := trace.ContextWithSpanContext(t.Context(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
	}))

	var buf bytes.Buffer
	newTestLogger(&buf).InfoContext(ctx, "hello")

	line := decodeLine(t, &buf)
	if got := line["trace_id"]; got != "0af7651916cd43dd8448eb211c80319c" {
		t.Errorf("trace_id = %v", got)
	}
	if got := line["span_id"]; got != "b7ad6b7169203331" {
		t.Errorf("span_id = %v", got)
	}
}

func TestTraceHandlerWithoutSpan(t *testing.T) {
	var buf bytes.Buffer
	newTestLogger(&buf).InfoContext(t.Context(), "hello")

	line := decodeLine(t, &buf)
	for _, key := range []string{"trace_id", "span_id"} {
		if _, ok := line[key]; ok {
			t.Errorf("%s present without a span", key)
		}
	}
}

func TestTraceHandlerKeepsIDsAfterWith(t *testing.T) {
	traceID, _ := trace.TraceIDFromHex("0af7651916cd43dd8448eb211c80319c")
	spanID, _ := trace.SpanIDFromHex("b7ad6b7169203331")
	ctx := trace.ContextWithSpanContext(t.Context(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: traceID,
		SpanID:  spanID,
	}))

	var buf bytes.Buffer
	newTestLogger(&buf).With("component", "auth").InfoContext(ctx, "hello")

	line := decodeLine(t, &buf)
	if line["component"] != "auth" {
		t.Errorf("component = %v, want auth", line["component"])
	}
	if _, ok := line["trace_id"]; !ok {
		t.Error("trace_id lost after With")
	}
}
