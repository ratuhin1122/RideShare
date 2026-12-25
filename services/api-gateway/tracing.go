package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// setupTracing sends spans to OTEL_EXPORTER_OTLP_ENDPOINT, under the name in
// OTEL_SERVICE_NAME. The OpenTelemetry SDK reads both itself. Without an
// endpoint, tracing stays off.
func setupTracing(ctx context.Context) error {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		return nil
	}
	// This does not wait for Jaeger; spans are sent in the background.
	exporter, err := otlptracegrpc.New(ctx)
	if err != nil {
		return fmt.Errorf("create trace exporter: %w", err)
	}
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter)))
	// Passes the trace ID along in gRPC calls to other services.
	otel.SetTextMapPropagator(propagation.TraceContext{})
	return nil
}

// traceHTTP creates one span per request. It skips health checks and CORS
// preflights, which are noise, and WebSockets, whose span would stay open for as
// long as the page does.
func traceHTTP(next http.Handler) http.Handler {
	return otelhttp.NewHandler(next, "http",
		otelhttp.WithFilter(func(r *http.Request) bool {
			return r.URL.Path != "/health" &&
				r.Method != http.MethodOptions &&
				!strings.HasPrefix(r.URL.Path, "/ws/")
		}),
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
			return r.Method + " " + r.URL.Path
		}),
	)
}
