package main

import (
	"log"
	"net"

	"github.com/misbakhul29/blast-service/internal/broker"
	"github.com/misbakhul29/blast-service/internal/config"
	"github.com/misbakhul29/blast-service/internal/handler"
	"github.com/misbakhul29/blast-service/internal/providers"
	"github.com/misbakhul29/blast-service/internal/services"
	"github.com/misbakhul29/blast-service/internal/worker"
	authv1 "github.com/misbakhul29/proto-contracts/auth"
	blastv1 "github.com/misbakhul29/proto-contracts/blast"
	"google.golang.org/grpc"
)

type BlastServer struct {
	blastv1.UnimplementedBlastServiceServer
}

func main() {
	config.LoadEnv()

	if err := config.ConnectRabbitMQ(); err != nil {
		log.Fatalf("failed to connect to rabbitmq: %v", err)
	}
	defer config.CloseRabbitMQ()

	emailProvider := providers.NewEmailProvider()
	blastService := services.NewBlastService(emailProvider)

	publisher, err := broker.NewRabbitMQBroker(config.RabbitMQConn)
	if err != nil {
		log.Fatalf("failed to create message broker: %v", err)
	}

	deliveryWorker := worker.NewDeliveryWorker(config.RabbitMQConn, blastService)
	if err := deliveryWorker.Start(); err != nil {
		log.Fatalf("failed to start delivery worker: %v", err)
	}

	// Connect to Auth Service via gRPC
	authConn, err := grpc.NewClient(config.Cfg.AuthServiceURL, grpc.WithInsecure())
	if err != nil {
		log.Fatalf("failed to connect to auth service: %v", err)
	}
	defer authConn.Close()
	authClient := authv1.NewAuthServiceClient(authConn)

	dispatcherWorker := worker.NewDispatcherWorker(config.RabbitMQConn, publisher, authClient)
	if err := dispatcherWorker.Start(); err != nil {
		log.Fatalf("failed to start dispatcher worker: %v", err)
	}

	server := grpc.NewServer()
	blastHandler := handler.NewBlastHandler(publisher)
	blastv1.RegisterBlastServiceServer(server, blastHandler)

	port := config.Cfg.Port
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		panic("failed to listen: " + err.Error())
	}

	log.Printf("blast-service started on port %s\n", port)
	if err := server.Serve(lis); err != nil {
		panic("failed to serve: " + err.Error())
	}
}
