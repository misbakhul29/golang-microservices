package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"

	"github.com/misbakhul29/grpc-gateway/internal/config"
	"github.com/misbakhul29/grpc-gateway/internal/handler"
	"github.com/misbakhul29/grpc-gateway/internal/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx := context.Background()
	mux := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, handler.NewCustomMarshaler()),
		runtime.WithErrorHandler(handler.CustomErrorHandler),
	)

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	}

	handler.GatewayHandler(ctx, mux, opts)

	httpMux := http.NewServeMux()

	// REST API
	httpMux.Handle("/", mux)

	// Swagger
	httpMux.Handle(
		"/swagger/",
		http.StripPrefix(
			"/swagger/",
			http.FileServer(
				http.Dir("./swagger"),
			),
		),
	)

	logger.Log.Info("grpc gateway", fmt.Sprintf("grpc gateway started on :%s", config.Cfg.Port))
	logger.Log.Info("grpc gateway", fmt.Sprintf("grpc gateway docs: http://localhost:%s/swagger/", config.Cfg.Port))

	if err := http.ListenAndServe(
		":"+config.Cfg.Port,
		httpMux,
	); err != nil {
		logger.Log.Fatal("Server", err.Error())
	}
}
