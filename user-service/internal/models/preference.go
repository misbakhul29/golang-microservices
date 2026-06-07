package models

import (
	"time"

	"github.com/google/uuid"
)

type UserPreference struct {
	UserID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	Language string    `gorm:"default:'en'"`
	Timezone string    `gorm:"default:'UTC'"`
	DarkMode bool      `gorm:"default:false"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
