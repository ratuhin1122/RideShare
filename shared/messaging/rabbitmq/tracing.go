package rabbitmq

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// headerCarrier lets OpenTelemetry read and write RabbitMQ message headers.
type headerCarrier amqp.Table

func (c headerCarrier) Get(key string) string {
	value, _ := c[key].(string)
	return value
}

func (c headerCarrier) Set(key, value string) { c[key] = value }

func (c headerCarrier) Keys() []string {
	keys := make([]string, 0, len(c))
	for key := range c {
		keys = append(keys, key)
	}
	return keys
}

// startPublish starts a span and returns headers that carry its trace context.
func startPublish(ctx context.Context, queueName string) (trace.Span, amqp.Table) {
	ctx, span := startSpan(ctx, "send "+queueName, queueName, trace.SpanKindProducer)
	headers := amqp.Table{}
	otel.GetTextMapPropagator().Inject(ctx, headerCarrier(headers))
	return span, headers
}

// startProcess starts a span that continues the trace found in the headers.
func startProcess(headers amqp.Table, queueName string) (context.Context, trace.Span) {
	ctx := otel.GetTextMapPropagator().Extract(context.Background(), headerCarrier(headers))
	return startSpan(ctx, "process "+queueName, queueName, trace.SpanKindConsumer)
}

func startSpan(ctx context.Context, name, queueName string, kind trace.SpanKind) (context.Context, trace.Span) {
	return otel.Tracer("rideshare/rabbitmq").Start(ctx, name,
		trace.WithSpanKind(kind),
		trace.WithAttributes(
			attribute.String("messaging.system", "rabbitmq"),
			attribute.String("messaging.destination.name", queueName),
		),
	)
}

func endSpan(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}
