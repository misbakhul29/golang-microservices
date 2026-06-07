package models

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;index"`
	TokenHash  string    `gorm:"type:text;not null"`
	IPAddress  *string
	UserAgent  *string
	DeviceName *string
	LastUsedAt time.Time
	ExpiresAt  time.Time
	Revoked    bool `gorm:"default:false"`

	CreatedAt time.Time
	UpdatedAt time.Time

	User User `gorm:"foreignKey:UserID"`
}
