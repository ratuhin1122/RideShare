package rabbitmq

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestTraceContinuesThroughHeaders(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	previousProvider, previousPropagator := otel.GetTracerProvider(), otel.GetTextMapPropagator()
	defer otel.SetTracerProvider(previousProvider)
	defer otel.SetTextMapPropagator(previousPropagator)
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	otel.SetTextMapPropagator(propagation.TraceContext{})

	sendSpan, headers := startPublish(context.Background(), "trip.created")
	endSpan(sendSpan, nil)
	_, processSpan := startProcess(headers, "trip.created")
	endSpan(processSpan, nil)

	spans := recorder.Ended()
	if len(spans) != 2 {
		t.Fatalf("got %d spans, want 2", len(spans))
	}
	send, process := spans[0], spans[1]
	if process.Parent().SpanID() != send.SpanContext().SpanID() ||
		process.SpanContext().TraceID() != send.SpanContext().TraceID() {
		t.Fatalf("process span is not a child of the send span; headers = %v", headers)
	}

	// Messages without headers still work and start a new trace.
	_, orphan := startProcess(nil, "trip.created")
	if !orphan.SpanContext().IsValid() || orphan.SpanContext().TraceID() == send.SpanContext().TraceID() {
		t.Fatal("a message without headers must start its own trace")
	}
}
