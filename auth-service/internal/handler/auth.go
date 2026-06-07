package handler

import (
	"context"

	"github.com/misbakhul29/auth-service/internal/services"
	"github.com/misbakhul29/auth-service/internal/utils"
	authv1 "github.com/misbakhul29/proto-contracts/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthHandler struct {
	authv1.UnimplementedAuthServiceServer
	authService services.AuthService
}

func NewAuthHandler(svc services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: svc,
	}
}

func (h *AuthHandler) Register(ctx context.Context, req *authv1.RegisterRequest) (*authv1.RegisterResponse, error) {
	user, err := h.authService.Register(ctx, req.Email, req.Password)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "registration failed: %v", err)
	}

	return &authv1.RegisterResponse{
		Id:     user.ID.String(),
		Email:  user.Email,
		Status: string(user.Status),
	}, nil
}

func (h *AuthHandler) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	userAgent, ipAddress := utils.ExtractMetadata(ctx)
	access, refresh, sessionID, err := h.authService.Login(ctx, req.Email, req.Password, userAgent, ipAddress)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "login failed: %v", err)
	}

	return &authv1.LoginResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		SessionId:    sessionID,
	}, nil
}

func (h *AuthHandler) OAuthLogin(ctx context.Context, req *authv1.OAuthLoginRequest) (*authv1.LoginResponse, error) {
	userAgent, ipAddress := utils.ExtractMetadata(ctx)
	access, refresh, sessionID, err := h.authService.OAuthLogin(ctx, req.Provider, req.ProviderToken, userAgent, ipAddress)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "oauth login failed: %v", err)
	}

	return &authv1.LoginResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		SessionId:    sessionID,
	}, nil
}

func (h *AuthHandler) WebAuthnRegisterStart(ctx context.Context, req *authv1.WebAuthnRegisterStartRequest) (*authv1.WebAuthnRegisterStartResponse, error) {
	optionsJson, err := h.authService.WebAuthnRegisterStart(ctx, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "webauthn start failed: %v", err)
	}

	return &authv1.WebAuthnRegisterStartResponse{
		CreationOptionsJson: optionsJson,
	}, nil
}

func (h *AuthHandler) WebAuthnRegisterFinish(ctx context.Context, req *authv1.WebAuthnRegisterFinishRequest) (*authv1.WebAuthnRegisterFinishResponse, error) {
	err := h.authService.WebAuthnRegisterFinish(ctx, req.Email, req.CredentialCreationResponseJson, req.DeviceName)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "webauthn finish failed: %v", err)
	}

	return &authv1.WebAuthnRegisterFinishResponse{
		Success: true,
	}, nil
}

func (h *AuthHandler) WebAuthnLoginStart(ctx context.Context, req *authv1.WebAuthnLoginStartRequest) (*authv1.WebAuthnLoginStartResponse, error) {
	optionsJson, err := h.authService.WebAuthnLoginStart(ctx, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "webauthn login start failed: %v", err)
	}

	return &authv1.WebAuthnLoginStartResponse{
		RequestOptionsJson: optionsJson,
	}, nil
}

func (h *AuthHandler) WebAuthnLoginFinish(ctx context.Context, req *authv1.WebAuthnLoginFinishRequest) (*authv1.LoginResponse, error) {
	userAgent, ipAddress := utils.ExtractMetadata(ctx)
	access, refresh, sessionID, err := h.authService.WebAuthnLoginFinish(ctx, req.Email, req.CredentialAssertionResponseJson, userAgent, ipAddress)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "webauthn login finish failed: %v", err)
	}

	return &authv1.LoginResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		SessionId:    sessionID,
	}, nil
}

func (h *AuthHandler) RefreshToken(ctx context.Context, req *authv1.RefreshTokenRequest) (*authv1.RefreshTokenResponse, error) {
	access, refresh, err := h.authService.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "token refresh failed: %v", err)
	}

	return &authv1.RefreshTokenResponse{
		AccessToken:  access,
		RefreshToken: refresh,
	}, nil
}

func (h *AuthHandler) Logout(ctx context.Context, req *authv1.LogoutRequest) (*authv1.LogoutResponse, error) {
	err := h.authService.Logout(ctx, req.RefreshToken)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "logout failed: %v", err)
	}

	return &authv1.LogoutResponse{
		Success: true,
	}, nil
}

func (h *AuthHandler) GetMe(ctx context.Context, req *authv1.GetMeRequest) (*authv1.GetMeResponse, error) {
	// In a real implementation, we would extract userID from the ctx which is injected by auth middleware interceptor.
	// We'll mock extracting the ID for compilation purposes.
	userID := "mocked-user-id" // Replace with real extraction logic

	user, err := h.authService.GetMe(ctx, userID)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found: %v", err)
	}

	var linked []*authv1.LinkedAccount
	for _, acc := range user.Accounts {
		var accEmail string
		if acc.Email != nil {
			accEmail = *acc.Email
		}
		linked = append(linked, &authv1.LinkedAccount{
			Provider:          string(acc.Provider),
			ProviderAccountId: acc.ProviderAccountID,
			Email:             accEmail,
		})
	}

	var lastLogin string
	if user.LastLoginAt != nil {
		lastLogin = user.LastLoginAt.String()
	}

	return &authv1.GetMeResponse{
		Id:             user.ID.String(),
		Email:          user.Email,
		EmailVerified:  user.EmailVerified,
		Status:         string(user.Status),
		CreatedAt:      user.CreatedAt.String(),
		LastLoginAt:    lastLogin,
		MfaEnabled:     false,
		LinkedAccounts: linked,
	}, nil
}

func (h *AuthHandler) SendVerification(ctx context.Context, req *authv1.SendVerificationRequest) (*authv1.SendVerificationResponse, error) {
	err := h.authService.SendVerification(ctx, req.Identifier, req.Type)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to send verification: %v", err)
	}

	return &authv1.SendVerificationResponse{
		Success: true,
	}, nil
}

func (h *AuthHandler) VerifyOTP(ctx context.Context, req *authv1.VerifyOTPRequest) (*authv1.VerifyOTPResponse, error) {
	verificationToken, err := h.authService.VerifyOTP(ctx, req.Identifier, req.Type, req.Code)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "otp verification failed: %v", err)
	}

	return &authv1.VerifyOTPResponse{
		Success:           true,
		VerificationToken: verificationToken,
	}, nil
}

func (h *AuthHandler) ResetPassword(ctx context.Context, req *authv1.ResetPasswordRequest) (*authv1.ResetPasswordResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ResetPassword not implemented")
}

func (h *AuthHandler) ListUsers(ctx context.Context, req *authv1.ListUsersRequest) (*authv1.ListUsersResponse, error) {
	page := int(req.Page)
	limit := int(req.Limit)
	statusStr := req.Status

	users, totalCount, err := h.authService.ListUsers(ctx, page, limit, statusStr)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list users: %v", err)
	}

	var pbUsers []*authv1.UserData
	for _, u := range users {
		pbUsers = append(pbUsers, &authv1.UserData{
			Id:     u.ID.String(),
			Email:  u.Email,
			Status: string(u.Status),
		})
	}

	return &authv1.ListUsersResponse{
		Users:      pbUsers,
		TotalCount: int32(totalCount),
	}, nil
}
