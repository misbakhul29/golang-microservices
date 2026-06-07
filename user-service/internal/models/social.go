package models

import (
	"time"

	"github.com/google/uuid"
)

type SocialLink struct {
	ID       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID   uuid.UUID `gorm:"type:uuid;index"`
	Platform string
	URL      string

	CreatedAt time.Time
	UpdatedAt time.Time
}
