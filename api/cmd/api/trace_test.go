package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func newTraceTestApp(t *testing.T) (*application, *tracetest.SpanRecorder) {
	t.Helper()

	// The propagator is global; main sets it in production.
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{},
	))

	rec := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec))

	app := newTestApp()
	app.tracer = tp.Tracer("test")
	return app, rec
}

func spanAttr(s sdktrace.ReadOnlySpan, key string) (attribute.Value, bool) {
	for _, kv := range s.Attributes() {
		if string(kv.Key) == key {
			return kv.Value, true
		}
	}
	return attribute.Value{}, false
}

func TestTraceRequests(t *testing.T) {
	app, rec := newTraceTestApp(t)

	router := chi.NewRouter()
	router.Use(app.traceRequests)
	router.Get("/posts/{id}", func(w http.ResponseWriter, r *http.Request) {})

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/posts/42", nil))

	spans := rec.Ended()
	if len(spans) != 1 {
		t.Fatalf("got %d spans, want 1", len(spans))
	}
	if got, want := spans[0].Name(), "GET /posts/{id}"; got != want {
		t.Errorf("name = %q, want %q", got, want)
	}
	if v, _ := spanAttr(spans[0], "http.response.status_code"); v.AsInt64() != 200 {
		t.Errorf("status_code = %d, want 200", v.AsInt64())
	}
	if spans[0].Status().Code != codes.Unset {
		t.Errorf("status = %v, want Unset", spans[0].Status().Code)
	}
	if got, want := rr.Header().Get("X-Trace-ID"), spans[0].SpanContext().TraceID().String(); got != want {
		t.Errorf("X-Trace-ID = %q, want %q", got, want)
	}
}

func TestTraceRequestsPanic(t *testing.T) {
	app, rec := newTraceTestApp(t)

	router := chi.NewRouter()
	router.Use(app.traceRequests, app.recoverPanic)
	router.Get("/boom", func(w http.ResponseWriter, r *http.Request) { panic("boom") })

	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/boom", nil))

	spans := rec.Ended()
	if len(spans) != 1 {
		t.Fatalf("got %d spans, want 1", len(spans))
	}
	if spans[0].Status().Code != codes.Error {
		t.Errorf("status = %v, want Error", spans[0].Status().Code)
	}
	events := spans[0].Events()
	if len(events) != 1 || events[0].Name != "exception" {
		t.Errorf("events = %v, want one exception event", events)
	}
}

func TestTraceRequestsContinuesCallerTrace(t *testing.T) {
	app, rec := newTraceTestApp(t)

	router := chi.NewRouter()
	router.Use(app.traceRequests)
	router.Get("/x", func(w http.ResponseWriter, r *http.Request) {})

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("traceparent", "00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01")
	router.ServeHTTP(httptest.NewRecorder(), req)

	span := rec.Ended()[0]
	if got := span.SpanContext().TraceID().String(); got != "0af7651916cd43dd8448eb211c80319c" {
		t.Errorf("trace id = %s, want the caller's", got)
	}
	if got := span.Parent().SpanID().String(); got != "b7ad6b7169203331" {
		t.Errorf("parent span id = %s, want the caller's", got)
	}
}
