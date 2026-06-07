package services

import (
	"context"

	"github.com/misbakhul29/blast-service/internal/providers"
)

type BlastService interface {
	SendEmail(ctx context.Context, email, subject, body string) error
}

type blastService struct {
	emailProvider providers.EmailProvider
}

func NewBlastService(emailProvider providers.EmailProvider) BlastService {
	return &blastService{
		emailProvider: emailProvider,
	}
}

func (s *blastService) SendEmail(ctx context.Context, email, subject, body string) error {
	return s.emailProvider.SendEmail(ctx, email, subject, body)
}
