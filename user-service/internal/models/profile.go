package models

import (
	"time"

	"github.com/google/uuid"
)

type Profile struct {
	UserID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	Username    string    `gorm:"size:50;uniqueIndex"`
	FullName    *string
	AvatarURL   *string
	Bio         *string `gorm:"type:text"`
	DateOfBirth *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

type FullProfile struct {
	Profile     *Profile
	Preference  *UserPreference
	Addresses   []*Address
	SocialLinks []*SocialLink
}
