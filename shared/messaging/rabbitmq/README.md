# RabbitMQ Messaging

Small Go helpers for publishing and consuming RabbitMQ messages.

```go
client, err := rabbitmq.Dial("amqp://rideshare:rideshare-dev-password@rabbitmq:5672/")
if err != nil {
    log.Fatal(err)
}
defer client.Close()

if _, err := client.DeclareQueue("ride.events"); err != nil {
    log.Fatal(err)
}

if err := client.Publish(ctx, "ride.events", []byte(`{"type":"ride.preview"}`)); err != nil {
    log.Fatal(err)
}

err = client.Consume("ride.events", func(delivery *rabbitmq.Delivery) error {
    // Process delivery.Delivery.Body.
    return delivery.Ack()
})
```

`Consume` nacks and requeues deliveries when the handler returns an error.
Call `Ack`, `Nack`, or `Reject` explicitly for custom acknowledgement behavior.
