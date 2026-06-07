package models

import (
	"time"

	"github.com/google/uuid"
)

type Role struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name        string    `gorm:"size:100;uniqueIndex"`
	Description *string

	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserRole struct {
	UserID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	RoleID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	AssignedAt time.Time

	User User
	Role Role
}
