package models

import (
	"time"

	"github.com/google/uuid"
)

type VerificationType string

const (
	VerificationEmailVerify   VerificationType = "email_verify"
	VerificationPasswordReset VerificationType = "password_reset"
	VerificationLoginOTP      VerificationType = "login_otp"
	VerificationEmailOTP      VerificationType = "email_otp"
	VerificationMagicLink     VerificationType = "magic_link"
)

type Verification struct {
	ID         uuid.UUID        `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Type       VerificationType `gorm:"type:varchar(50);not null"`
	Identifier string           `gorm:"size:255;not null"`
	CodeHash   string           `gorm:"type:text;not null"`
	Attempts   int              `gorm:"default:0"`
	Used       bool             `gorm:"default:false"`
	ExpiresAt  time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}
