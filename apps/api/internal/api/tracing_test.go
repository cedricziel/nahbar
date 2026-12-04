package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"matthias/api/internal/config"
)

func TestServerSpansAreNamedAfterTheRoute(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	h := New(config.Config{CORSOrigins: "*"}, nil).Handler()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/v1/clients/0b9c3a1e-2f4d-4c55-9a51-7d3f1c2b8e90", nil))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/healthz", nil))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/v1/telemetry/v1/logs", strings.NewReader("{}")))

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("got %d spans, want 1 (probes and the telemetry relay are not traced)", len(spans))
	}
	if got := spans[0].Name(); got != "GET /api/v1/clients/{id}" {
		t.Fatalf("span name %q, want the route pattern", got)
	}
}

// Search terms are client names; they must not reach the collector.
func TestServerSpansOmitTheQueryString(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	h := New(config.Config{CORSOrigins: "*"}, nil).Handler()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/v1/clients?query=Mustermann&careLevel=3", nil))

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("got %d spans, want 1", len(spans))
	}
	for _, kv := range spans[0].Attributes() {
		if v := kv.Value.Emit(); strings.Contains(v, "Mustermann") || strings.Contains(v, "query=") || strings.Contains(v, "careLevel") {
			t.Errorf("attribute %s carries the query string: %q", kv.Key, v)
		}
	}
}
