package models

import (
	"time"

	"github.com/google/uuid"
)

type LoginHistory struct {
	ID            uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID        *uuid.UUID `gorm:"type:uuid;index"`
	Provider      string     `gorm:"size:50"`
	IPAddress     *string
	UserAgent     *string
	Success       bool
	FailureReason *string

	CreatedAt time.Time
}
