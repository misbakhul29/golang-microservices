package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/misbakhul29/user-service/internal/models"
	"github.com/misbakhul29/user-service/internal/repository"
)

type UserService interface {
	CreateProfile(ctx context.Context, userID string, username string, fullName string) (*models.Profile, error)
	GetFullProfile(ctx context.Context, userID string) (*models.FullProfile, error)
	UpdateProfile(ctx context.Context, userID string, username, fullName, avatarURL, bio, dateOfBirth string) (*models.Profile, error)
	UpsertUserPreference(ctx context.Context, pref *models.UserPreference) (*models.UserPreference, error)
	AddAddress(ctx context.Context, addr *models.Address) (*models.Address, error)
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		userRepo: repo,
	}
}

func (s *userService) CreateProfile(ctx context.Context, userID string, username string, fullName string) (*models.Profile, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, err
	}

	profile := &models.Profile{
		UserID:   uid,
		Username: username,
		FullName: &fullName,
	}

	if err := s.userRepo.CreateProfile(ctx, profile); err != nil {
		return nil, err
	}

	return profile, nil
}

func (s *userService) GetFullProfile(ctx context.Context, userID string) (*models.FullProfile, error) {
	profile, err := s.userRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	pref, _ := s.userRepo.GetUserPreference(ctx, userID)
	addresses, _ := s.userRepo.GetAddressesByUserID(ctx, userID)
	socials, _ := s.userRepo.GetSocialLinksByUserID(ctx, userID)

	return &models.FullProfile{
		Profile:     profile,
		Preference:  pref,
		Addresses:   addresses,
		SocialLinks: socials,
	}, nil
}

func (s *userService) UpdateProfile(ctx context.Context, userID string, username, fullName, avatarURL, bio, dateOfBirth string) (*models.Profile, error) {
	_, err := uuid.Parse(userID)
	if err != nil {
		return nil, err
	}

	profile, err := s.userRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		return nil, err // not found
	}

	if username != "" {
		profile.Username = username
	}
	if fullName != "" {
		profile.FullName = &fullName
	}
	if avatarURL != "" {
		profile.AvatarURL = &avatarURL
	}
	if bio != "" {
		profile.Bio = &bio
	}
	// Note: dateOfBirth parsing is omitted here for simplicity unless requested

	if err := s.userRepo.UpdateProfile(ctx, profile); err != nil {
		return nil, err
	}

	return profile, nil
}

func (s *userService) UpsertUserPreference(ctx context.Context, pref *models.UserPreference) (*models.UserPreference, error) {
	if err := s.userRepo.UpsertUserPreference(ctx, pref); err != nil {
		return nil, err
	}

	return pref, nil
}

func (s *userService) AddAddress(ctx context.Context, addr *models.Address) (*models.Address, error) {
	if err := s.userRepo.CreateAddress(ctx, addr); err != nil {
		return nil, err
	}

	return addr, nil
}
