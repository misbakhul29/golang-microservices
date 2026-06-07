package models

import (
	"time"

	"github.com/google/uuid"
)

type Address struct {
	ID            uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID        uuid.UUID `gorm:"type:uuid;index"`
	Label         string
	RecipientName string
	PhoneNumber   string
	AddressLine1  string
	AddressLine2  *string
	City          string
	Province      string
	PostalCode    string
	Country       string
	IsDefault     bool

	CreatedAt time.Time
	UpdatedAt time.Time
}
