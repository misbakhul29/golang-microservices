package main

import (
	"fmt"
	"net"

	userv1 "github.com/misbakhul29/proto-contracts/user"
	"github.com/misbakhul29/user-service/internal/config"
	"github.com/misbakhul29/user-service/internal/handler"
	"github.com/misbakhul29/user-service/internal/logger"
	"github.com/misbakhul29/user-service/internal/repository"
	"github.com/misbakhul29/user-service/internal/services"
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

	userRepo := repository.NewUserRepository(config.DB)

	userService := services.NewUserService(userRepo)

	userHandler := handler.NewUserHandler(userService)

	lis, err := net.Listen("tcp", ":"+config.Cfg.Port)
	if err != nil {
		panic("Failed to initialize server: " + err.Error())
	}

	server := grpc.NewServer()

	userv1.RegisterUserServiceServer(server, userHandler)

	logger.Log.Info("user-service", fmt.Sprintf("user-service started on port %s", config.Cfg.Port))

	if err := server.Serve(lis); err != nil {
		panic("failed to serve")
	}
}
