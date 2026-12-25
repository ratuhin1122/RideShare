package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestTraceHTTPSkipsNoise(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	defer otel.SetTracerProvider(previous)

	handler := traceHTTP(newHandler(defaultFrontendOrigin))
	for _, request := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/health", nil),
		httptest.NewRequest(http.MethodOptions, "/trip/preview", nil),
		httptest.NewRequest(http.MethodGet, "/ws/rider", nil),
		httptest.NewRequest(http.MethodPost, "/trip/preview", nil),
	} {
		handler.ServeHTTP(httptest.NewRecorder(), request)
	}

	spans := recorder.Ended()
	if len(spans) != 1 || spans[0].Name() != "POST /trip/preview" {
		t.Fatalf("got %d spans %v, want only POST /trip/preview", len(spans), spans)
	}
}
