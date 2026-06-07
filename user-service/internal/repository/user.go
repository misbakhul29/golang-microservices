package repository

import (
	"context"

	"github.com/misbakhul29/user-service/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository interface {
	CreateProfile(ctx context.Context, profile *models.Profile) error
	GetProfileByUserID(ctx context.Context, userID string) (*models.Profile, error)
	UpdateProfile(ctx context.Context, profile *models.Profile) error

	UpsertUserPreference(ctx context.Context, pref *models.UserPreference) error
	GetUserPreference(ctx context.Context, userID string) (*models.UserPreference, error)

	CreateAddress(ctx context.Context, address *models.Address) error
	GetAddressesByUserID(ctx context.Context, userID string) ([]*models.Address, error)

	GetSocialLinksByUserID(ctx context.Context, userID string) ([]*models.SocialLink, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) CreateProfile(ctx context.Context, profile *models.Profile) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

func (r *userRepository) GetProfileByUserID(ctx context.Context, userID string) (*models.Profile, error) {
	var profile models.Profile
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *userRepository) UpdateProfile(ctx context.Context, profile *models.Profile) error {
	return r.db.WithContext(ctx).Save(profile).Error
}

func (r *userRepository) UpsertUserPreference(ctx context.Context, pref *models.UserPreference) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"language", "timezone", "dark_mode", "updated_at"}),
	}).Create(pref).Error
}

func (r *userRepository) GetUserPreference(ctx context.Context, userID string) (*models.UserPreference, error) {
	var pref models.UserPreference
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&pref).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // Not found is fine, we can return nil
		}
		return nil, err
	}
	return &pref, nil
}

func (r *userRepository) CreateAddress(ctx context.Context, address *models.Address) error {
	return r.db.WithContext(ctx).Create(address).Error
}

func (r *userRepository) GetAddressesByUserID(ctx context.Context, userID string) ([]*models.Address, error) {
	var addresses []*models.Address
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&addresses).Error
	return addresses, err
}

func (r *userRepository) GetSocialLinksByUserID(ctx context.Context, userID string) ([]*models.SocialLink, error) {
	var links []*models.SocialLink
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&links).Error
	return links, err
}
