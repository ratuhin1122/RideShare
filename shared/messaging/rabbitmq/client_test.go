package rabbitmq

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestDialRejectsInvalidAddress(t *testing.T) {
	_, err := Dial("not-an-amqp-url")
	if err == nil {
		t.Fatal("Dial accepted an invalid AMQP URL")
	}
}

func TestPublishAndConsumeWithAcknowledgements(t *testing.T) {
	amqpURL := os.Getenv("RABBITMQ_URL")
	if amqpURL == "" {
		t.Skip("RABBITMQ_URL is not set")
	}

	client, err := Dial(amqpURL)
	if err != nil {
		t.Fatalf("Dial returned error: %v", err)
	}
	defer client.Close()

	queueName := "rabbitmq.shared.test"
	if _, err := client.DeclareQueue(queueName); err != nil {
		t.Fatalf("DeclareQueue returned error: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	consumed := make(chan []byte, 1)
	go func() {
		_ = client.Consume(queueName, func(_ context.Context, delivery *Delivery) error {
			consumed <- delivery.Delivery.Body
			return delivery.Ack()
		})
	}()

	if err := client.Publish(ctx, queueName, []byte(`{"test":true}`)); err != nil {
		t.Fatalf("Publish returned error: %v", err)
	}

	select {
	case body := <-consumed:
		if string(body) != `{"test":true}` {
			t.Fatalf("body = %q, want test message", body)
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for published message")
	}

}
