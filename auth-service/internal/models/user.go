package models

import (
	"time"

	"github.com/google/uuid"
)

type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusPending   UserStatus = "pending"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusDeleted   UserStatus = "deleted"
)

type User struct {
	ID            uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email         string     `gorm:"size:255;not null;uniqueIndex"`
	EmailVerified bool       `gorm:"default:false"`
	Status        UserStatus `gorm:"type:varchar(20);default:'active';not null"`
	LastLoginAt   *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time

	Accounts           []Account
	PasswordCredential *PasswordCredential
	PasskeyCredentials []PasskeyCredential
	Sessions           []Session
}

type UserMetadata struct {
	UserID               uuid.UUID `gorm:"type:uuid;primaryKey"`
	LastPasswordChangeAt *time.Time
	FailedLoginAttempts  int
	LockedUntil          *time.Time
	MFAEnabled           bool

	CreatedAt time.Time
	UpdatedAt time.Time
}
