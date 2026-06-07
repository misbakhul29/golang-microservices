package main

import (
	"fmt"
	"net"

	"github.com/misbakhul29/auth-service/internal/broker"
	"github.com/misbakhul29/auth-service/internal/config"
	"github.com/misbakhul29/auth-service/internal/handler"
	"github.com/misbakhul29/auth-service/internal/logger"
	"github.com/misbakhul29/auth-service/internal/repository"
	"github.com/misbakhul29/auth-service/internal/services"
	authv1 "github.com/misbakhul29/proto-contracts/auth"
	"google.golang.org/grpc"
)

func main() {
	err := config.InitDB()
	if err != nil {
		panic("Failed to initialize database: " + err.Error())
	}

	err = config.ConnectRedis()
	if err != nil {
		panic("Failed to initialize redis: " + err.Error())
	}

	err = config.ConnectRabbitMQ()
	if err != nil {
		logger.Log.Warn("auth-service", "Failed to initialize rabbitmq, continuing without message broker: "+err.Error())
	} else {
		defer config.CloseRabbitMQ()
	}

	lis, err := net.Listen("tcp", ":"+config.Cfg.Port)
	if err != nil {
		panic("Failed to initialize server: " + err.Error())
	}

	server := grpc.NewServer()

	userRepo := repository.NewUserRepository(config.DB)
	cache := repository.NewCache(config.RDB)

	var msgBroker broker.MessageBroker
	if config.RabbitMQConn != nil {
		msgBroker, err = broker.NewRabbitMQBroker(config.RabbitMQConn)
		if err != nil {
			logger.Log.Error("auth-service", "Failed to initialize message broker: "+err.Error())
		} else {
			defer msgBroker.Close()
		}
	}

	authSvc := services.NewAuthService(userRepo, cache, msgBroker)
	authHandler := handler.NewAuthHandler(authSvc)

	authv1.RegisterAuthServiceServer(server, authHandler)

	logger.Log.Info("auth-service", fmt.Sprintf("auth-service started on port %s", config.Cfg.Port))

	if err := server.Serve(lis); err != nil {
		panic("failed to serve")
	}
}
