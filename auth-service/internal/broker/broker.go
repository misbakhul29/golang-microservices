package broker

import (
	"context"
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

type MessageBroker interface {
	PublishEmailDelivery(ctx context.Context, email, subject, body string) error
	Close() error
}

type rabbitMQBroker struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

type EmailDeliveryMessage struct {
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func NewRabbitMQBroker(conn *amqp.Connection) (MessageBroker, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	// Declare the queue here to ensure it exists before publishing
	_, err = ch.QueueDeclare(
		"email_delivery_queue", // name
		true,                   // durable
		false,                  // delete when unused
		false,                  // exclusive
		false,                  // no-wait
		nil,                    // arguments
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare queue: %w", err)
	}

	return &rabbitMQBroker{
		conn:    conn,
		channel: ch,
	}, nil
}

func (b *rabbitMQBroker) PublishEmailDelivery(ctx context.Context, email, subject, body string) error {
	msg := EmailDeliveryMessage{
		Email:   email,
		Subject: subject,
		Body:    body,
	}

	jsonBody, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	err = b.channel.PublishWithContext(ctx,
		"",                     // exchange
		"email_delivery_queue", // routing key
		false,                  // mandatory
		false,                  // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         jsonBody,
		})
	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	return nil
}

func (b *rabbitMQBroker) Close() error {
	if b.channel != nil {
		return b.channel.Close()
	}
	return nil
}
