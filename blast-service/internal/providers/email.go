package providers

import (
	"context"
	"fmt"
	"net/smtp"

	"github.com/misbakhul29/blast-service/internal/config"
)

type EmailProvider interface {
	SendEmail(ctx context.Context, to, subject, body string) error
}

type smtpEmailProvider struct{}

func NewEmailProvider() EmailProvider {
	return &smtpEmailProvider{}
}

func (p *smtpEmailProvider) SendEmail(ctx context.Context, to, subject, body string) error {
	auth := smtp.PlainAuth("", config.Cfg.SMTPUser, config.Cfg.SMTPPass, config.Cfg.SMTPHost)

	msg := []byte(fmt.Sprintf("To: %s\r\n"+
		"From: %s\r\n"+
		"Reply-To: %s\r\n"+
		"Subject: %s\r\n"+
		"MIME-version: 1.0;\n"+
		"Content-Type: text/html; charset=\"UTF-8\";\n\n"+
		"%s\r\n", to, config.Cfg.SMTPFrom, config.Cfg.SMTPFrom, subject, body))

	addr := fmt.Sprintf("%s:%s", config.Cfg.SMTPHost, config.Cfg.SMTPPort)

	err := smtp.SendMail(addr, auth, config.Cfg.SMTPFrom, []string{to}, msg)
	if err != nil {
		return fmt.Errorf("failed to send email via smtp: %w", err)
	}

	return nil
}
