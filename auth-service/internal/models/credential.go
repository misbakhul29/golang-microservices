package models

import (
	"time"

	"github.com/google/uuid"
)

type PasswordCredential struct {
	UserID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	PasswordHash      string    `gorm:"type:text;not null"`
	PasswordChangedAt time.Time

	CreatedAt time.Time
	UpdatedAt time.Time

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
}

type PasskeyCredential struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index"`
	CredentialID string    `gorm:"type:text;not null;uniqueIndex"`
	PublicKey    string    `gorm:"type:text;not null"`
	SignCount    uint32
	DeviceName   *string
	Transport    *string
	LastUsedAt   *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time

	User User `gorm:"foreignKey:UserID"`
}
