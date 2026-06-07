package repository

import (
	"context"
	"time"

	"github.com/misbakhul29/auth-service/internal/models"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type UserRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	ListUsers(ctx context.Context, page, limit int, status string) ([]*models.User, int64, error)
	CreateUser(ctx context.Context, user *models.User) error
	UpdateUser(ctx context.Context, user *models.User) error

	GetAccountByProvider(ctx context.Context, provider, providerID string) (*models.Account, error)

	CreateSession(ctx context.Context, session *models.Session) error
	GetSessionByTokenHash(ctx context.Context, tokenHash string) (*models.Session, error)
	UpdateSession(ctx context.Context, session *models.Session) error
	RevokeSession(ctx context.Context, sessionID string) error

	CreatePasskeyCredential(ctx context.Context, cred *models.PasskeyCredential) error
	GetPasskeyCredentialsByUserID(ctx context.Context, userID string) ([]models.PasskeyCredential, error)

	CreateVerification(ctx context.Context, v *models.Verification) error
	GetLatestVerification(ctx context.Context, identifier, vType string) (*models.Verification, error)
	DeleteVerification(ctx context.Context, id string) error
}

type Cache interface {
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error
}

type userRepository struct {
	db *gorm.DB
}

type cache struct {
	client *redis.Client
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func NewCache(client *redis.Client) Cache {
	return &cache{client: client}
}

func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	if err := r.db.Where("email = ?", email).Preload("PasswordCredential").Preload("Accounts").Preload("PasskeyCredentials").First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	var user models.User
	if err := r.db.Where("id = ?", id).Preload("PasswordCredential").Preload("Accounts").Preload("PasskeyCredentials").First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) ListUsers(ctx context.Context, page, limit int, status string) ([]*models.User, int64, error) {
	var users []*models.User
	var total int64

	query := r.db.Model(&models.User{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *userRepository) CreateUser(ctx context.Context, user *models.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) UpdateUser(ctx context.Context, user *models.User) error {
	return r.db.Save(user).Error
}

func (r *userRepository) GetAccountByProvider(ctx context.Context, provider, providerID string) (*models.Account, error) {
	var account models.Account
	if err := r.db.Where("provider = ? AND provider_account_id = ?", provider, providerID).First(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *userRepository) CreateSession(ctx context.Context, session *models.Session) error {
	return r.db.Create(session).Error
}

func (r *userRepository) GetSessionByTokenHash(ctx context.Context, tokenHash string) (*models.Session, error) {
	var session models.Session
	if err := r.db.Where("token_hash = ?", tokenHash).Preload("User").First(&session).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *userRepository) UpdateSession(ctx context.Context, session *models.Session) error {
	return r.db.Save(session).Error
}

func (r *userRepository) RevokeSession(ctx context.Context, sessionID string) error {
	return r.db.Model(&models.Session{}).Where("id = ?", sessionID).Update("revoked", true).Error
}

func (r *userRepository) CreatePasskeyCredential(ctx context.Context, cred *models.PasskeyCredential) error {
	return r.db.Create(cred).Error
}

func (r *userRepository) GetPasskeyCredentialsByUserID(ctx context.Context, userID string) ([]models.PasskeyCredential, error) {
	var creds []models.PasskeyCredential
	if err := r.db.Where("user_id = ?", userID).Find(&creds).Error; err != nil {
		return nil, err
	}
	return creds, nil
}

func (r *userRepository) CreateVerification(ctx context.Context, v *models.Verification) error {
	return r.db.Create(v).Error
}

func (r *userRepository) GetLatestVerification(ctx context.Context, identifier, vType string) (*models.Verification, error) {
	var v models.Verification
	if err := r.db.Where("identifier = ? AND type = ? AND expires_at > ?", identifier, vType, time.Now()).Order("created_at DESC").First(&v).Error; err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *userRepository) DeleteVerification(ctx context.Context, id string) error {
	return r.db.Where("id = ?", id).Delete(&models.Verification{}).Error
}

// Cache
func (c *cache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return c.client.Set(ctx, key, value, ttl).Err()
}

func (c *cache) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

func (c *cache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}
