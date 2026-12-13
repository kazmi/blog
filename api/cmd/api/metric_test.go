package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/kazmi/blog/api/internal/testdb"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

func newMetricsTestApp(t *testing.T) (*application, *sdkmetric.ManualReader) {
	t.Helper()

	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))

	m, err := newMetrics(mp.Meter("test"))
	if err != nil {
		t.Fatalf("newMetrics: %v", err)
	}

	app := newTestApp()
	app.metrics = m
	return app, reader
}

func durationPoints(t *testing.T, reader *sdkmetric.ManualReader) []metricdata.HistogramDataPoint[float64] {
	t.Helper()

	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatalf("collect: %v", err)
	}

	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != "http.server.request.duration" {
				continue
			}
			h, ok := m.Data.(metricdata.Histogram[float64])
			if !ok {
				t.Fatalf("duration data is %T, want Histogram[float64]", m.Data)
			}
			return h.DataPoints
		}
	}
	return nil
}

func assertAttr(t *testing.T, p metricdata.HistogramDataPoint[float64], key, want string) {
	t.Helper()

	got, ok := p.Attributes.Value(attribute.Key(key))
	if !ok {
		t.Errorf("attribute %q missing", key)
		return
	}
	if got.AsString() != want {
		t.Errorf("%s = %q, want %q", key, got.AsString(), want)
	}
}

func assertStatus(t *testing.T, p metricdata.HistogramDataPoint[float64], want int64) {
	t.Helper()

	got, ok := p.Attributes.Value("http.response.status_code")
	if !ok {
		t.Error("attribute http.response.status_code missing")
		return
	}
	if got.AsInt64() != want {
		t.Errorf("http.response.status_code = %d, want %d", got.AsInt64(), want)
	}
}

func TestRecordMetrics(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantRoute  string
		wantStatus int64
	}{
		{"matched route", http.MethodGet, "/posts", "/posts", 200},
		{"unknown path", http.MethodGet, "/nope", "unmatched", 404},
		{"wrong method", http.MethodDelete, "/posts", "unmatched", 405},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, reader := newMetricsTestApp(t)

			router := chi.NewRouter()
			router.Use(app.recordMetrics)
			router.Get("/posts", func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(tt.method, tt.path, nil))

			points := durationPoints(t, reader)
			if len(points) != 1 {
				t.Fatalf("got %d data points, want 1", len(points))
			}

			assertAttr(t, points[0], "http.request.method", tt.method)
			assertAttr(t, points[0], "http.route", tt.wantRoute)
			assertStatus(t, points[0], tt.wantStatus)
		})
	}
}

func TestRecordMetricsCardinality(t *testing.T) {
	app, reader := newMetricsTestApp(t)

	router := chi.NewRouter()
	router.Use(app.recordMetrics)
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {})

	for _, path := range []string{"/a", "/b", "/c"} {
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}

	points := durationPoints(t, reader)
	if len(points) != 1 {
		t.Fatalf("got %d data points, want 1 shared series", len(points))
	}
	if points[0].Count != 3 {
		t.Errorf("count = %d, want 3", points[0].Count)
	}
}

func TestRecordMetricsPanic(t *testing.T) {
	app, reader := newMetricsTestApp(t)

	router := chi.NewRouter()
	router.Use(app.recordMetrics, app.recoverPanic)
	router.Get("/boom", func(w http.ResponseWriter, r *http.Request) { panic("boom") })

	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/boom", nil))

	points := durationPoints(t, reader)
	if len(points) != 1 {
		t.Fatalf("got %d data points, want 1", len(points))
	}
	assertAttr(t, points[0], "http.route", "/boom")
	assertStatus(t, points[0], 500)
}

func TestRecordMetricsSkipsProbes(t *testing.T) {
	app, reader := newMetricsTestApp(t)

	router := chi.NewRouter()
	router.Use(app.recordMetrics)
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {})
	router.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {})

	for _, path := range []string{"/healthz", "/readyz"} {
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}

	if points := durationPoints(t, reader); len(points) != 0 {
		t.Errorf("got %d data points for probe requests, want 0", len(points))
	}
}

func TestRegisterPoolMetrics(t *testing.T) {
	pool := testdb.New(t)

	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	if err := registerPoolMetrics(mp.Meter("test"), pool); err != nil {
		t.Fatalf("registerPoolMetrics: %v", err)
	}

	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatalf("collect: %v", err)
	}

	var gotMax int64 = -1
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != "db.client.connection.max" {
				continue
			}
			sum, ok := m.Data.(metricdata.Sum[int64])
			if !ok || len(sum.DataPoints) != 1 {
				t.Fatalf("max data = %#v, want one Sum[int64] point", m.Data)
			}
			gotMax = sum.DataPoints[0].Value
		}
	}

	if want := int64(pool.Config().MaxConns); gotMax != want {
		t.Errorf("db.client.connection.max = %d, want %d", gotMax, want)
	}
}

func TestLoginAttemptsMetric(t *testing.T) {
	app := newTestAppWithDB(t)

	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	m, err := newMetrics(mp.Meter("test"))
	if err != nil {
		t.Fatalf("newMetrics: %v", err)
	}
	app.metrics = m

	createTestUser(t, app, "a@example.com", "correct-password")

	postJSON(app, "/v1/auth/login", `{"email":"a@example.com","password":"correct-password","turnstile_token":"good-token"}`)
	postJSON(app, "/v1/auth/login", `{"email":"a@example.com","password":"wrong-password","turnstile_token":"good-token"}`)
	postJSON(app, "/v1/auth/login", `{"email":"nobody@example.com","password":"whatever","turnstile_token":"good-token"}`)

	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatalf("collect: %v", err)
	}

	got := map[string]int64{}
	for _, sm := range rm.ScopeMetrics {
		for _, md := range sm.Metrics {
			if md.Name != "auth.login.attempts" {
				continue
			}
			sum, ok := md.Data.(metricdata.Sum[int64])
			if !ok {
				t.Fatalf("data is %T, want Sum[int64]", md.Data)
			}
			for _, dp := range sum.DataPoints {
				if dp.Attributes.Len() != 1 {
					t.Errorf("data point has %d attributes, want only outcome", dp.Attributes.Len())
				}
				v, _ := dp.Attributes.Value("outcome")
				got[v.AsString()] = dp.Value
			}
		}
	}

	want := map[string]int64{"success": 1, "failure": 2}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("login attempts = %v, want %v", got, want)
	}
}
