package rabbitmq

import (
	"context"
	"fmt"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Client struct {
	connection *amqp.Connection
	mu         sync.Mutex
	channel    *amqp.Channel
}

type Delivery struct {
	Delivery amqp.Delivery
	channel  *amqp.Channel
	once     sync.Once
}

func (d *Delivery) Ack() error {
	var err error
	d.once.Do(func() {
		err = d.channel.Ack(d.Delivery.DeliveryTag, false)
	})
	return err
}

func (d *Delivery) Nack(requeue bool) error {
	var err error
	d.once.Do(func() {
		err = d.channel.Nack(d.Delivery.DeliveryTag, false, requeue)
	})
	return err
}

func (d *Delivery) Reject(requeue bool) error {
	var err error
	d.once.Do(func() {
		err = d.channel.Reject(d.Delivery.DeliveryTag, requeue)
	})
	return err
}

func Dial(amqpURL string) (*Client, error) {
	connection, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, fmt.Errorf("connect to RabbitMQ: %w", err)
	}

	channel, err := connection.Channel()
	if err != nil {
		connection.Close()
		return nil, fmt.Errorf("open RabbitMQ channel: %w", err)
	}

	return &Client{
		connection: connection,
		channel:    channel,
	}, nil
}

func (c *Client) Channel() *amqp.Channel {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.channel
}

func (c *Client) DeclareQueue(name string) (amqp.Queue, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	queue, err := c.channel.QueueDeclare(name, true, false, false, false, nil)
	if err != nil {
		return amqp.Queue{}, fmt.Errorf("declare RabbitMQ queue %q: %w", name, err)
	}
	return queue, nil
}

// Publish sends the trace context from ctx in the message headers.
func (c *Client) Publish(ctx context.Context, queueName string, body []byte) (err error) {
	span, headers := startPublish(ctx, queueName)
	defer func() { endSpan(span, err) }()

	c.mu.Lock()
	defer c.mu.Unlock()

	err = c.channel.PublishWithContext(ctx, "", queueName, false, false, amqp.Publishing{
		Headers:      headers,
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
		Timestamp:    now(),
	})
	if err != nil {
		return fmt.Errorf("publish to RabbitMQ queue %q: %w", queueName, err)
	}
	return nil
}

// Consume calls handler for each message. The handler's context continues the
// trace of the service that published the message.
func (c *Client) Consume(queueName string, handler func(context.Context, *Delivery) error) error {
	c.mu.Lock()
	channel := c.channel
	c.mu.Unlock()

	deliveries, err := channel.Consume(queueName, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume RabbitMQ queue %q: %w", queueName, err)
	}

	for delivery := range deliveries {
		message := Delivery{
			Delivery: delivery,
			channel:  channel,
		}
		ctx, span := startProcess(delivery.Headers, queueName)
		err := handler(ctx, &message)
		endSpan(span, err)
		if err != nil {
			if outcomeErr := message.Nack(true); outcomeErr != nil {
				return fmt.Errorf("nack RabbitMQ delivery: %w", outcomeErr)
			}
			continue
		}
		if outcomeErr := message.Ack(); outcomeErr != nil {
			return fmt.Errorf("ack RabbitMQ delivery: %w", outcomeErr)
		}
	}

	return nil
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var channelErr error
	if c.channel != nil {
		channelErr = c.channel.Close()
	}
	connectionErr := c.connection.Close()
	if channelErr != nil {
		return channelErr
	}
	return connectionErr
}
