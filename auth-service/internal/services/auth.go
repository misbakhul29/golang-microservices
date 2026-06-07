package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/misbakhul29/auth-service/internal/broker"
	"github.com/misbakhul29/auth-service/internal/config"
	"github.com/misbakhul29/auth-service/internal/models"
	"github.com/misbakhul29/auth-service/internal/repository"
	"github.com/misbakhul29/auth-service/internal/utils"
	"golang.org/x/oauth2"
)

type AuthService interface {
	Register(ctx context.Context, email, password string) (*models.User, error)
	Login(ctx context.Context, email, password, userAgent, ipAddress string) (accessToken, refreshToken, sessionID string, err error)
	RefreshToken(ctx context.Context, incomingRefreshToken string) (newAccessToken, newRefreshToken string, err error)
	Logout(ctx context.Context, incomingRefreshToken string) error
	GetMe(ctx context.Context, userID string) (*models.User, error)
	ListUsers(ctx context.Context, page, limit int, status string) ([]*models.User, int64, error)
	OAuthLogin(ctx context.Context, provider string, providerToken string, userAgent string, ipAddress string) (accessToken, refreshToken, sessionID string, err error)

	WebAuthnRegisterStart(ctx context.Context, email string) (string, error)
	WebAuthnRegisterFinish(ctx context.Context, email string, credentialJSON string, deviceName string) error
	WebAuthnLoginStart(ctx context.Context, email string) (string, error)
	WebAuthnLoginFinish(ctx context.Context, email, credentialJSON, userAgent, ipAddress string) (accessToken, refreshToken, sessionID string, err error)

	SendVerification(ctx context.Context, identifier string, verifyType string) error
	VerifyOTP(ctx context.Context, identifier string, verifyType string, code string) (string, error)
}

type authService struct {
	userRepo repository.UserRepository
	cache    repository.Cache
	broker   broker.MessageBroker
}

func NewAuthService(userRepo repository.UserRepository, cache repository.Cache, b broker.MessageBroker) AuthService {
	return &authService{
		userRepo: userRepo,
		cache:    cache,
		broker:   b,
	}
}

func (s *authService) Register(ctx context.Context, email, password string) (*models.User, error) {
	passHash, err := utils.HashPassword(password, config.Cfg.UsrPassSalt)
	if err != nil {
		return nil, err
	}

	uid := uuid.New()

	user := &models.User{
		ID:            uid,
		Email:         email,
		Status:        models.UserStatusPending,
		EmailVerified: false,
		PasswordCredential: &models.PasswordCredential{
			UserID:       uid,
			PasswordHash: string(passHash),
		},
		Accounts: []models.Account{
			{
				UserID:            uid,
				Provider:          models.ProviderEmail,
				ProviderAccountID: email,
				Email:             &email,
			},
		},
	}

	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	rawToken, err := utils.GenereateOtpToken()
	if err != nil {
		return nil, err
	}

	hashedToken, err := utils.HashOtpToken(rawToken)
	if err == nil {
		verification := &models.Verification{
			ID:         uuid.New(),
			Type:       models.VerificationEmailVerify,
			Identifier: email,
			CodeHash:   string(hashedToken),
			ExpiresAt:  time.Now().Add(5 * time.Minute),
		}

		if err := s.userRepo.CreateVerification(ctx, verification); err == nil {
			// Publish to RabbitMQ
			if s.broker != nil {
				subject := "Verify Your Email - Mono App"
				body := fmt.Sprintf(`
					<h1>Welcome to Mono App!</h1>
					<p>Please verify your email address by using the following OTP code:</p>
					<h2>%s</h2>
					<p>This code will expire in 5 minutes.</p>
				`, rawToken)
				_ = s.broker.PublishEmailDelivery(ctx, email, subject, body)
			}
		}
	}

	return user, nil
}

func (s *authService) Login(ctx context.Context, email, password, userAgent, ipAddress string) (string, string, string, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return "", "", "", errors.New("invalid email or password")
	}

	if user.PasswordCredential == nil {
		return "", "", "", errors.New("invalid email or password")
	}

	if user.Status != models.UserStatusActive {
		return "", "", "", errors.New("account is not active")
	}

	match, err := utils.VerifyPassword(password, user.PasswordCredential.PasswordHash, config.Cfg.UsrPassSalt)
	if err != nil || !match {
		return "", "", "", errors.New("invalid email or password")
	}

	return s.createSessionAndTokens(ctx, user.ID, userAgent, ipAddress)
}

func (s *authService) RefreshToken(ctx context.Context, incomingRefreshToken string) (string, string, error) {
	tokenHash := utils.HashRefreshToken(incomingRefreshToken)
	session, err := s.userRepo.GetSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}

	if session.Revoked || time.Now().After(session.ExpiresAt) {
		return "", "", errors.New("session expired or revoked")
	}

	// Rotate token
	newRefresh, err := utils.GenerateRefreshToken()
	if err != nil {
		return "", "", err
	}

	newHash := utils.HashRefreshToken(newRefresh)
	session.TokenHash = newHash
	session.ExpiresAt = time.Now().Add(7 * 24 * time.Hour) // 7 days
	session.LastUsedAt = time.Now()

	if err := s.userRepo.UpdateSession(ctx, session); err != nil {
		return "", "", err
	}

	newAccess, err := utils.GenerateAccessToken(session.UserID.String(), session.ID.String(), 15*time.Minute)
	if err != nil {
		return "", "", err
	}

	return newAccess, newRefresh, nil
}

func (s *authService) Logout(ctx context.Context, incomingRefreshToken string) error {
	tokenHash := utils.HashRefreshToken(incomingRefreshToken)
	session, err := s.userRepo.GetSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil // Not found means already logged out or invalid
	}

	return s.userRepo.RevokeSession(ctx, session.ID.String())
}

func (s *authService) GetMe(ctx context.Context, userID string) (*models.User, error) {
	return s.userRepo.GetUserByID(ctx, userID)
}

func (s *authService) ListUsers(ctx context.Context, page, limit int, status string) ([]*models.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 1000 {
		limit = 100 // default reasonable limit
	}
	return s.userRepo.ListUsers(ctx, page, limit, status)
}

func (s *authService) OAuthLogin(ctx context.Context, provider string, providerToken string, userAgent string, ipAddress string) (string, string, string, error) {
	if provider != "google" {
		return "", "", "", errors.New("unsupported oauth provider")
	}

	// We assume providerToken is the access_token from NextAuth
	token := &oauth2.Token{
		AccessToken: providerToken,
	}

	client := oauth2.NewClient(ctx, oauth2.StaticTokenSource(token))
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return "", "", "", fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	var profile struct {
		ID            string `json:"id"`
		Email         string `json:"email"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
		VerifiedEmail bool   `json:"verified_email"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return "", "", "", errors.New("failed to decode user profile")
	}

	if profile.Email == "" || profile.ID == "" {
		return "", "", "", errors.New("missing required oauth profile fields (email or id)")
	}

	// Try to find existing account
	account, err := s.userRepo.GetAccountByProvider(ctx, provider, profile.ID)
	var userID uuid.UUID

	if err != nil {
		// Try to find user by email to link account
		user, err := s.userRepo.GetUserByEmail(ctx, profile.Email)
		if err != nil {
			// Create new user completely
			userID = uuid.New()
			newUser := &models.User{
				ID:            userID,
				Email:         profile.Email,
				EmailVerified: profile.VerifiedEmail,
				Status:        models.UserStatusActive,
				Accounts: []models.Account{
					{
						UserID:            userID,
						Provider:          models.ProviderType(provider),
						ProviderAccountID: profile.ID,
						Email:             &profile.Email,
					},
				},
			}
			if err := s.userRepo.CreateUser(ctx, newUser); err != nil {
				return "", "", "", err
			}
		} else {
			// Link to existing user
			userID = user.ID
			// In a real app we would explicitly create the new account row here
		}
	} else {
		userID = account.UserID
	}

	return s.createSessionAndTokens(ctx, userID, userAgent, ipAddress)
}

func (s *authService) createSessionAndTokens(ctx context.Context, userID uuid.UUID, userAgent, ipAddress string) (string, string, string, error) {
	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		return "", "", "", err
	}

	sessionID := uuid.New()
	session := &models.Session{
		ID:         sessionID,
		UserID:     userID,
		TokenHash:  utils.HashRefreshToken(refreshToken),
		UserAgent:  &userAgent,
		IPAddress:  &ipAddress,
		ExpiresAt:  time.Now().Add(7 * 24 * time.Hour), // 7 days
		LastUsedAt: time.Now(),
	}

	if err := s.userRepo.CreateSession(ctx, session); err != nil {
		return "", "", "", err
	}

	accessToken, err := utils.GenerateAccessToken(userID.String(), sessionID.String(), 15*time.Minute)
	if err != nil {
		return "", "", "", err
	}

	return accessToken, refreshToken, sessionID.String(), nil
}

func (s *authService) SendVerification(ctx context.Context, identifier string, verifyType string) error {
	user, err := s.userRepo.GetUserByEmail(ctx, identifier)
	if err != nil {
		// Prevent user enumeration by not returning an error if user doesn't exist,
		// or just return nil. Here we return an error for simplicity of debugging.
		return errors.New("user not found")
	}

	rawToken, err := utils.GenereateOtpToken()
	if err != nil {
		return err
	}

	hashedToken, err := utils.HashOtpToken(rawToken)
	if err != nil {
		return err
	}

	verification := &models.Verification{
		ID:         uuid.New(),
		Type:       models.VerificationType(verifyType),
		Identifier: user.Email,
		CodeHash:   hashedToken,
		ExpiresAt:  time.Now().Add(5 * time.Minute),
	}

	if err := s.userRepo.CreateVerification(ctx, verification); err != nil {
		return err
	}

	if s.broker != nil {
		subject := "Verify Your Email - Mono App"
		body := fmt.Sprintf(`
			<h1>Welcome to Mono App!</h1>
			<p>Please verify your request by using the following OTP code:</p>
			<h2>%s</h2>
			<p>This code will expire in 5 minutes.</p>
		`, rawToken)
		_ = s.broker.PublishEmailDelivery(ctx, user.Email, subject, body)
	}

	return nil
}

func (s *authService) VerifyOTP(ctx context.Context, identifier string, verifyType string, code string) (string, error) {
	verification, err := s.userRepo.GetLatestVerification(ctx, identifier, verifyType)
	if err != nil {
		return "", errors.New("invalid or expired OTP")
	}

	if err := utils.ValidateOtpToken(verification.CodeHash, code); err != nil {
		return "", errors.New("invalid OTP code")
	}

	// Update user status
	user, err := s.userRepo.GetUserByEmail(ctx, identifier)
	if err == nil {
		user.EmailVerified = true
		user.Status = models.UserStatusActive
		_ = s.userRepo.UpdateUser(ctx, user)
	}

	// Delete verification to prevent reuse
	_ = s.userRepo.DeleteVerification(ctx, verification.ID.String())

	// Return a temporary token or session token
	verificationToken := uuid.New().String()
	return verificationToken, nil
}
