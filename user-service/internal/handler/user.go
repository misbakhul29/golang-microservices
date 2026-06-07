package handler

import (
	"context"

	"github.com/google/uuid"
	userv1 "github.com/misbakhul29/proto-contracts/user"
	"github.com/misbakhul29/user-service/internal/models"
	"github.com/misbakhul29/user-service/internal/services"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserHandler struct {
	userv1.UnimplementedUserServiceServer

	userService services.UserService
}

func NewUserHandler(svc services.UserService) *UserHandler {
	return &UserHandler{
		userService: svc,
	}
}

func (h *UserHandler) CreateProfile(
	ctx context.Context,
	req *userv1.CreateProfileRequest,
) (*userv1.CreateProfileResponse, error) {

	profile, err := h.userService.CreateProfile(ctx, req.UserId, req.Username, req.FullName)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create profile: %v", err)
	}

	var fullName string
	if profile.FullName != nil {
		fullName = *profile.FullName
	}

	return &userv1.CreateProfileResponse{
		Profile: &userv1.Profile{
			UserId:    profile.UserID.String(),
			Username:  profile.Username,
			FullName:  fullName,
			CreatedAt: profile.CreatedAt.String(),
			UpdatedAt: profile.UpdatedAt.String(),
		},
	}, nil
}

func (h *UserHandler) GetProfile(
	ctx context.Context,
	req *userv1.GetProfileRequest,
) (*userv1.GetProfileResponse, error) {

	fullProfile, err := h.userService.GetFullProfile(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "profile not found: %v", err)
	}

	// Map profile
	var bio, avatar, fullName string
	if fullProfile.Profile.Bio != nil {
		bio = *fullProfile.Profile.Bio
	}
	if fullProfile.Profile.AvatarURL != nil {
		avatar = *fullProfile.Profile.AvatarURL
	}
	if fullProfile.Profile.FullName != nil {
		fullName = *fullProfile.Profile.FullName
	}

	pbProfile := &userv1.Profile{
		UserId:    fullProfile.Profile.UserID.String(),
		Username:  fullProfile.Profile.Username,
		FullName:  fullName,
		AvatarUrl: avatar,
		Bio:       bio,
		CreatedAt: fullProfile.Profile.CreatedAt.String(),
		UpdatedAt: fullProfile.Profile.UpdatedAt.String(),
	}
	if fullProfile.Profile.DateOfBirth != nil {
		pbProfile.DateOfBirth = fullProfile.Profile.DateOfBirth.String()
	}

	// Map Preference
	var pbPref *userv1.UserPreference
	if fullProfile.Preference != nil {
		pbPref = &userv1.UserPreference{
			UserId:   fullProfile.Preference.UserID.String(),
			Language: fullProfile.Preference.Language,
			Timezone: fullProfile.Preference.Timezone,
			DarkMode: fullProfile.Preference.DarkMode,
		}
	}

	// Map Addresses
	var pbAddrs []*userv1.Address
	for _, a := range fullProfile.Addresses {
		var addrLine2 string
		if a.AddressLine2 != nil {
			addrLine2 = *a.AddressLine2
		}
		pbAddrs = append(pbAddrs, &userv1.Address{
			Id:            a.ID.String(),
			UserId:        a.UserID.String(),
			Label:         a.Label,
			RecipientName: a.RecipientName,
			PhoneNumber:   a.PhoneNumber,
			AddressLine_1: a.AddressLine1,
			AddressLine_2: addrLine2,
			City:          a.City,
			Province:      a.Province,
			PostalCode:    a.PostalCode,
			Country:       a.Country,
			IsDefault:     a.IsDefault,
			CreatedAt:     a.CreatedAt.String(),
			UpdatedAt:     a.UpdatedAt.String(),
		})
	}

	// Map Socials
	var pbSocials []*userv1.SocialLink
	for _, s := range fullProfile.SocialLinks {
		pbSocials = append(pbSocials, &userv1.SocialLink{
			Id:       s.ID.String(),
			UserId:   s.UserID.String(),
			Platform: s.Platform,
			Url:      s.URL,
		})
	}

	return &userv1.GetProfileResponse{
		Profile:     pbProfile,
		Preference:  pbPref,
		Addresses:   pbAddrs,
		SocialLinks: pbSocials,
	}, nil
}

func (h *UserHandler) UpdateProfile(
	ctx context.Context,
	req *userv1.UpdateProfileRequest,
) (*userv1.UpdateProfileResponse, error) {

	profile, err := h.userService.UpdateProfile(ctx, req.UserId, req.Username, req.FullName, req.AvatarUrl, req.Bio, req.DateOfBirth)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update profile: %v", err)
	}

	var bio, avatar, fullName string
	if profile.Bio != nil {
		bio = *profile.Bio
	}
	if profile.AvatarURL != nil {
		avatar = *profile.AvatarURL
	}
	if profile.FullName != nil {
		fullName = *profile.FullName
	}

	pbProfile := &userv1.Profile{
		UserId:    profile.UserID.String(),
		Username:  profile.Username,
		FullName:  fullName,
		AvatarUrl: avatar,
		Bio:       bio,
		CreatedAt: profile.CreatedAt.String(),
		UpdatedAt: profile.UpdatedAt.String(),
	}

	if profile.DateOfBirth != nil {
		pbProfile.DateOfBirth = profile.DateOfBirth.String()
	}

	return &userv1.UpdateProfileResponse{
		Profile: pbProfile,
	}, nil
}

func (h *UserHandler) UpsertUserPreference(
	ctx context.Context,
	req *userv1.UpsertUserPreferenceRequest,
) (*userv1.UpsertUserPreferenceResponse, error) {

	uid, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user id")
	}

	prefModel := &models.UserPreference{
		UserID:   uid,
		Language: req.Language,
		Timezone: req.Timezone,
		DarkMode: req.DarkMode,
	}

	pref, err := h.userService.UpsertUserPreference(ctx, prefModel)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to upsert preference: %v", err)
	}

	return &userv1.UpsertUserPreferenceResponse{
		Preference: &userv1.UserPreference{
			UserId:   pref.UserID.String(),
			Language: pref.Language,
			Timezone: pref.Timezone,
			DarkMode: pref.DarkMode,
		},
	}, nil
}

func (h *UserHandler) AddAddress(
	ctx context.Context,
	req *userv1.AddAddressRequest,
) (*userv1.AddAddressResponse, error) {

	uid, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user id")
	}

	addrLine2 := req.AddressLine_2
	addrModel := &models.Address{
		UserID:        uid,
		Label:         req.Label,
		RecipientName: req.RecipientName,
		PhoneNumber:   req.PhoneNumber,
		AddressLine1:  req.AddressLine_1,
		AddressLine2:  &addrLine2,
		City:          req.City,
		Province:      req.Province,
		PostalCode:    req.PostalCode,
		Country:       req.Country,
		IsDefault:     req.IsDefault,
	}

	addr, err := h.userService.AddAddress(ctx, addrModel)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to add address: %v", err)
	}

	var outAddrLine2 string
	if addr.AddressLine2 != nil {
		outAddrLine2 = *addr.AddressLine2
	}

	return &userv1.AddAddressResponse{
		Address: &userv1.Address{
			Id:            addr.ID.String(),
			UserId:        addr.UserID.String(),
			Label:         addr.Label,
			RecipientName: addr.RecipientName,
			PhoneNumber:   addr.PhoneNumber,
			AddressLine_1: addr.AddressLine1,
			AddressLine_2: outAddrLine2,
			City:          addr.City,
			Province:      addr.Province,
			PostalCode:    addr.PostalCode,
			Country:       addr.Country,
			IsDefault:     addr.IsDefault,
			CreatedAt:     addr.CreatedAt.String(),
			UpdatedAt:     addr.UpdatedAt.String(),
		},
	}, nil
}
