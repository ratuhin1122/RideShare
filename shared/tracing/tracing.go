// Package tracing sets up OpenTelemetry the same way in every service.
package tracing

import (
	"context"
	"fmt"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// Setup sends spans to OTEL_EXPORTER_OTLP_ENDPOINT, under the name in
// OTEL_SERVICE_NAME. The OpenTelemetry SDK reads both itself. Without an
// endpoint, tracing stays off.
func Setup(ctx context.Context) error {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		return nil
	}
	// This does not wait for Jaeger; spans are sent in the background.
	exporter, err := otlptracegrpc.New(ctx)
	if err != nil {
		return fmt.Errorf("create trace exporter: %w", err)
	}
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter)))
	// Passes the trace ID along in gRPC calls, HTTP calls and RabbitMQ messages.
	otel.SetTextMapPropagator(propagation.TraceContext{})
	return nil
}
