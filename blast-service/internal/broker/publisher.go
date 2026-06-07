package broker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/misbakhul29/blast-service/internal/models"
	amqp "github.com/rabbitmq/amqp091-go"
)

type MessageBroker interface {
	PublishBroadcastJob(ctx context.Context, target, subject, body string) error
	PublishEmailDelivery(ctx context.Context, email, subject, body string) error
}

type rabbitMQBroker struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewRabbitMQBroker(conn *amqp.Connection) (MessageBroker, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	// Declare broadcast_job_queue
	_, err = ch.QueueDeclare(
		"broadcast_job_queue", true, false, false, false, nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare broadcast_job_queue: %w", err)
	}

	// Declare email_delivery_queue
	_, err = ch.QueueDeclare(
		"email_delivery_queue", true, false, false, false, nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare email_delivery_queue: %w", err)
	}

	return &rabbitMQBroker{
		conn:    conn,
		channel: ch,
	}, nil
}

func (b *rabbitMQBroker) PublishBroadcastJob(ctx context.Context, target, subject, body string) error {
	msg := models.BroadcastJobMessage{
		Target:  target,
		Subject: subject,
		Body:    body,
	}

	jsonBody, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	return b.channel.PublishWithContext(ctx,
		"",
		"broadcast_job_queue",
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         jsonBody,
		},
	)
}

func (b *rabbitMQBroker) PublishEmailDelivery(ctx context.Context, email, subject, body string) error {
	msg := models.EmailDeliveryMessage{
		Email:   email,
		Subject: subject,
		Body:    body,
	}

	jsonBody, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	return b.channel.PublishWithContext(ctx,
		"",
		"email_delivery_queue",
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         jsonBody,
		},
	)
}
