package handler

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/misbakhul29/grpc-gateway/internal/config"
	"github.com/misbakhul29/grpc-gateway/internal/logger"
	auth "github.com/misbakhul29/proto-contracts/auth"
	blast "github.com/misbakhul29/proto-contracts/blast"
	user "github.com/misbakhul29/proto-contracts/user"
	"google.golang.org/grpc"
)

func GatewayHandler(ctx context.Context, mux *runtime.ServeMux, opts []grpc.DialOption) {
	if err := user.RegisterUserServiceHandlerFromEndpoint(
		ctx,
		mux,
		config.Cfg.UserAddr,
		opts,
	); err != nil {
		logger.Log.Fatal("Server", err.Error())
	}

	if err := auth.RegisterAuthServiceHandlerFromEndpoint(
		ctx,
		mux,
		config.Cfg.AuthAddr,
		opts,
	); err != nil {
		logger.Log.Fatal("Server", err.Error())
	}

	if err := blast.RegisterBlastServiceHandlerFromEndpoint(
		ctx,
		mux,
		config.Cfg.BlastAddr,
		opts,
	); err != nil {
		logger.Log.Fatal("Server", err.Error())
	}
}
