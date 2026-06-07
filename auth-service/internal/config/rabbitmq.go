package config

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

var RabbitMQConn *amqp.Connection

func ConnectRabbitMQ() error {
	conn, err := amqp.Dial(Cfg.RabbitMQURL)
	if err != nil {
		return err
	}
	RabbitMQConn = conn
	return nil
}

func CloseRabbitMQ() {
	if RabbitMQConn != nil {
		if err := RabbitMQConn.Close(); err != nil {
			log.Printf("failed to close rabbitmq connection: %v\n", err)
		}
	}
}
