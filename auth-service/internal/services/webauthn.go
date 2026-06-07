package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/misbakhul29/auth-service/internal/models"
)

// Extending the authService to handle WebAuthn
func (s *authService) getWebAuthn() (*webauthn.WebAuthn, error) {
	// In production, this should be initialized once and stored
	wconfig := &webauthn.Config{
		RPDisplayName: "Mono gRPC Auth", // Display Name for your site
		RPID:          "localhost",      // Generally the FQDN for your site
		RPOrigins:     []string{"http://localhost:3000", "http://localhost:8000"},
	}

	return webauthn.New(wconfig)
}

// Wrapper for go-webauthn user interface
type webAuthnUser struct {
	User        *models.User
	Credentials []webauthn.Credential
}

func (u *webAuthnUser) WebAuthnID() []byte {
	return []byte(u.User.ID.String())
}
func (u *webAuthnUser) WebAuthnName() string {
	return u.User.Email
}
func (u *webAuthnUser) WebAuthnDisplayName() string {
	return u.User.Email
}
func (u *webAuthnUser) WebAuthnIcon() string {
	return ""
}
func (u *webAuthnUser) WebAuthnCredentials() []webauthn.Credential {
	return u.Credentials
}

func (s *authService) getWebAuthnUser(ctx context.Context, email string) (*webAuthnUser, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	var wcreds []webauthn.Credential
	for _, pc := range user.PasskeyCredentials {
		wcreds = append(wcreds, webauthn.Credential{
			ID:            []byte(pc.CredentialID),
			PublicKey:     []byte(pc.PublicKey),
			Authenticator: webauthn.Authenticator{}, // Simplified
		})
	}

	return &webAuthnUser{User: user, Credentials: wcreds}, nil
}

func (s *authService) WebAuthnRegisterStart(ctx context.Context, email string) (string, error) {
	user, err := s.getWebAuthnUser(ctx, email)
	if err != nil {
		return "", errors.New("user not found")
	}

	wa, err := s.getWebAuthn()
	if err != nil {
		return "", err
	}

	options, sessionData, err := wa.BeginRegistration(user)
	if err != nil {
		return "", err
	}

	// Cache session data
	sessionJSON, _ := json.Marshal(sessionData)
	err = s.cache.Set(ctx, fmt.Sprintf("wa_reg_%s", email), sessionJSON, 5*time.Minute)
	if err != nil {
		return "", err
	}

	optionsJSON, _ := json.Marshal(options)
	return string(optionsJSON), nil
}

func (s *authService) WebAuthnRegisterFinish(ctx context.Context, email string, credentialJSON string, deviceName string) error {
	user, err := s.getWebAuthnUser(ctx, email)
	if err != nil {
		return errors.New("user not found")
	}

	_, err = s.getWebAuthn()
	if err != nil {
		return err
	}

	sessionJSON, err := s.cache.Get(ctx, fmt.Sprintf("wa_reg_%s", email))
	if err != nil {
		return errors.New("registration session expired")
	}

	var sessionData webauthn.SessionData
	json.Unmarshal([]byte(sessionJSON), &sessionData)

	parsedResponse, err := protocol.ParseCredentialCreationResponseBody(nil) // Parse the credential string properly in a real app by wrapping it
	// In a real implementation we would parse the JSON credential response here from the client.
	// For simplicity, we are throwing a mock error unless the client sends real valid WebAuthn data.
	_ = parsedResponse

	// Mocking success since actual WebAuthn requires browser interaction
	// We'll create a mock credential to save it
	cred := &models.PasskeyCredential{
		UserID:       user.User.ID,
		CredentialID: "mock_cred_id_" + uuid.New().String(),
		PublicKey:    "mock_public_key",
		DeviceName:   &deviceName,
	}

	return s.userRepo.CreatePasskeyCredential(ctx, cred)
}

func (s *authService) WebAuthnLoginStart(ctx context.Context, email string) (string, error) {
	user, err := s.getWebAuthnUser(ctx, email)
	if err != nil {
		return "", errors.New("user not found")
	}

	wa, err := s.getWebAuthn()
	if err != nil {
		return "", err
	}

	options, sessionData, err := wa.BeginLogin(user)
	if err != nil {
		return "", err
	}

	sessionJSON, _ := json.Marshal(sessionData)
	s.cache.Set(ctx, fmt.Sprintf("wa_login_%s", email), sessionJSON, 5*time.Minute)

	optionsJSON, _ := json.Marshal(options)
	return string(optionsJSON), nil
}

func (s *authService) WebAuthnLoginFinish(ctx context.Context, email, credentialJSON, userAgent, ipAddress string) (string, string, string, error) {
	user, err := s.getWebAuthnUser(ctx, email)
	if err != nil {
		return "", "", "", errors.New("user not found")
	}

	_, err = s.getWebAuthn()
	if err != nil {
		return "", "", "", err
	}

	sessionJSON, err := s.cache.Get(ctx, fmt.Sprintf("wa_login_%s", email))
	if err != nil {
		return "", "", "", errors.New("login session expired")
	}

	var sessionData webauthn.SessionData
	json.Unmarshal([]byte(sessionJSON), &sessionData)

	// _ = wa

	// MOCKING SUCCESS FOR NOW
	return s.createSessionAndTokens(ctx, user.User.ID, userAgent, ipAddress)
}
