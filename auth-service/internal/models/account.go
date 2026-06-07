package models

import (
	"time"

	"github.com/google/uuid"
)

type ProviderType string

const (
	ProviderGoogle    ProviderType = "google"
	ProviderGithub    ProviderType = "github"
	ProviderMicrosoft ProviderType = "microsoft"
	ProviderApple     ProviderType = "apple"
	ProviderDiscord   ProviderType = "discord"
	ProviderEmail     ProviderType = "email"
)

type Account struct {
	ID                    uuid.UUID    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID                uuid.UUID    `gorm:"type:uuid;not null;index"`
	Provider              ProviderType `gorm:"type:varchar(50);not null"`
	ProviderAccountID     string       `gorm:"size:255;not null"`
	Email                 *string      `gorm:"size:255"`
	AccessToken           *string      `gorm:"type:text"`
	RefreshToken          *string      `gorm:"type:text"`
	IDToken               *string      `gorm:"type:text"`
	AccessTokenExpiresAt  *time.Time
	RefreshTokenExpiresAt *time.Time
	Scope                 *string `gorm:"type:text"`

	CreatedAt time.Time
	UpdatedAt time.Time

	User User `gorm:"foreignKey:UserID"`
}

func (Account) TableName() string {
	return "accounts"
}
