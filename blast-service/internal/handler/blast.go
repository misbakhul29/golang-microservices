package handler

import (
	"context"

	"github.com/misbakhul29/blast-service/internal/broker"
	blastv1 "github.com/misbakhul29/proto-contracts/blast"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BlastHandler struct {
	blastv1.UnimplementedBlastServiceServer
	publisher broker.MessageBroker
}

func NewBlastHandler(publisher broker.MessageBroker) *BlastHandler {
	return &BlastHandler{
		publisher: publisher,
	}
}

func (h *BlastHandler) HealthCheck(ctx context.Context, req *blastv1.HealthCheckRequest) (*blastv1.HealthCheckResponse, error) {
	return &blastv1.HealthCheckResponse{
		Status: "OK",
	}, nil
}

func (h *BlastHandler) SendBlast(ctx context.Context, req *blastv1.SendBlastRequest) (*blastv1.SendBlastResponse, error) {
	if req.Target == "" {
		return nil, status.Errorf(codes.InvalidArgument, "target is required")
	}
	if req.Subject == "" {
		return nil, status.Errorf(codes.InvalidArgument, "subject is required")
	}
	if req.Body == "" {
		return nil, status.Errorf(codes.InvalidArgument, "body is required")
	}

	if req.Target == "all" {
		// Publish to broadcast_job_queue
		err := h.publisher.PublishBroadcastJob(ctx, req.Target, req.Subject, req.Body)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to enqueue broadcast job: %v", err)
		}
	} else {
		// Publish to email_delivery_queue directly
		err := h.publisher.PublishEmailDelivery(ctx, req.Target, req.Subject, req.Body)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to enqueue delivery job: %v", err)
		}
	}

	return &blastv1.SendBlastResponse{
		Success: true,
		Message: "Blast job has been queued successfully",
	}, nil
}
