package middleware

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/misbakhul29/grpc-gateway/internal/logger"
	"google.golang.org/grpc"
)

func RateLimitMiddleware(ctx context.Context, mux *runtime.ServeMux, opts []grpc.DialOption) {
	logger.Log.Info("rate limit middleware", "rate limit middleware started")
}
