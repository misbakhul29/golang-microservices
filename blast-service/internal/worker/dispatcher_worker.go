package worker

import (
	"context"
	"encoding/json"
	"log"

	"github.com/misbakhul29/blast-service/internal/broker"
	"github.com/misbakhul29/blast-service/internal/models"
	authv1 "github.com/misbakhul29/proto-contracts/auth"
	amqp "github.com/rabbitmq/amqp091-go"
)

type dispatcherWorker struct {
	conn       *amqp.Connection
	publisher  broker.MessageBroker
	authClient authv1.AuthServiceClient
}

func NewDispatcherWorker(conn *amqp.Connection, publisher broker.MessageBroker, authClient authv1.AuthServiceClient) Worker {
	return &dispatcherWorker{
		conn:       conn,
		publisher:  publisher,
		authClient: authClient,
	}
}

func (w *dispatcherWorker) Start() error {
	ch, err := w.conn.Channel()
	if err != nil {
		return err
	}

	msgs, err := ch.Consume(
		"broadcast_job_queue", // queue
		"",                    // consumer tag
		false,                 // auto-ack
		false,                 // exclusive
		false,                 // no-local
		false,                 // no-wait
		nil,                   // args
	)
	if err != nil {
		return err
	}

	log.Println("[Dispatcher Worker] Started listening on broadcast_job_queue")

	go func() {
		for d := range msgs {
			var payload models.BroadcastJobMessage
			if err := json.Unmarshal(d.Body, &payload); err != nil {
				log.Printf("[Dispatcher Worker] Error unmarshalling message: %v\n", err)
				d.Nack(false, false)
				continue
			}

			if payload.Target == "all" {
				log.Println("[Dispatcher Worker] Processing FAN-OUT broadcast to ALL users")
				w.processFanOut(payload)
			} else {
				// Single target
				log.Printf("[Dispatcher Worker] Forwarding single email to %s\n", payload.Target)
				w.publisher.PublishEmailDelivery(context.Background(), payload.Target, payload.Subject, payload.Body)
			}

			d.Ack(false)
		}
	}()

	return nil
}

func (w *dispatcherWorker) processFanOut(job models.BroadcastJobMessage) {
	page := int32(1)
	limit := int32(500)

	for {
		req := &authv1.ListUsersRequest{
			Page:  page,
			Limit: limit,
			Status: "active", // Only send to active users
		}

		res, err := w.authClient.ListUsers(context.Background(), req)
		if err != nil {
			log.Printf("[Dispatcher Worker] Failed to fetch users page %d: %v\n", page, err)
			break
		}

		if len(res.Users) == 0 {
			break // No more users
		}

		for _, u := range res.Users {
			err := w.publisher.PublishEmailDelivery(context.Background(), u.Email, job.Subject, job.Body)
			if err != nil {
				log.Printf("[Dispatcher Worker] Failed to publish delivery for %s: %v\n", u.Email, err)
			}
		}

		log.Printf("[Dispatcher Worker] Fanned out to %d users on page %d\n", len(res.Users), page)

		if int32(len(res.Users)) < limit {
			break // Last page
		}
		page++
	}
}
