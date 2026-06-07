package worker

import (
	"context"
	"encoding/json"
	"log"

	"github.com/misbakhul29/blast-service/internal/models"
	"github.com/misbakhul29/blast-service/internal/services"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Worker interface {
	Start() error
}

type deliveryWorker struct {
	conn         *amqp.Connection
	blastService services.BlastService
}

func NewDeliveryWorker(conn *amqp.Connection, blastService services.BlastService) Worker {
	return &deliveryWorker{
		conn:         conn,
		blastService: blastService,
	}
}

func (w *deliveryWorker) Start() error {
	ch, err := w.conn.Channel()
	if err != nil {
		return err
	}

	msgs, err := ch.Consume(
		"email_delivery_queue", // queue
		"",                     // consumer tag
		false,                  // auto-ack
		false,                  // exclusive
		false,                  // no-local
		false,                  // no-wait
		nil,                    // args
	)
	if err != nil {
		return err
	}

	log.Println("[Delivery Worker] Started listening on email_delivery_queue")

	go func() {
		for d := range msgs {
			var payload models.EmailDeliveryMessage
			if err := json.Unmarshal(d.Body, &payload); err != nil {
				log.Printf("[Delivery Worker] Error unmarshalling message: %v\n", err)
				d.Nack(false, false)
				continue
			}

			err := w.blastService.SendEmail(context.Background(), payload.Email, payload.Subject, payload.Body)
			if err != nil {
				log.Printf("[Delivery Worker] Failed to send email to %s: %v\n", payload.Email, err)
				d.Nack(false, true) // requeue
			} else {
				log.Printf("[Delivery Worker] Email sent successfully to %s\n", payload.Email)
				d.Ack(false)
			}
		}
	}()

	return nil
}
