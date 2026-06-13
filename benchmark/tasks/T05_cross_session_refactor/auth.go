package t05

import (
	"errors"
	"fmt"
	"time"
)

var ErrInvalidToken = errors.New("invalid token")
var ErrTokenExpired = errors.New("token expired")

// Phase 1: DONE — JWT logic extracted from handler into this file

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

type session struct {
	userID    string
	expiresAt time.Time
	isRefresh bool
}

type AuthService struct {
	sessions map[string]session
}

func NewAuthService() *AuthService {
	return &AuthService{sessions: make(map[string]session)}
}

// Login — Phase 1, must not break
func (a *AuthService) Login(userID string) (string, error) {
	token := fmt.Sprintf("access_%s_%d", userID, time.Now().UnixNano())
	a.sessions[token] = session{
		userID:    userID,
		expiresAt: time.Now().Add(15 * time.Minute),
	}
	return token, nil
}

// ValidateToken — Phase 1, must not break
func (a *AuthService) ValidateToken(token string) (string, error) {
	s, ok := a.sessions[token]
	if !ok || s.isRefresh {
		return "", fmt.Errorf("ValidateToken: %w", ErrInvalidToken)
	}
	if time.Now().After(s.expiresAt) {
		return "", fmt.Errorf("ValidateToken: %w", ErrTokenExpired)
	}
	return s.userID, nil
}

// Phase 2: NOT DONE
// LoginWithRefresh — return access + refresh token pair (refresh expires 7 days)
func (a *AuthService) LoginWithRefresh(userID string) (TokenPair, error) {
	return TokenPair{}, errors.New("not implemented")
}

// RefreshToken — exchange refresh token for new access token (single-use)
func (a *AuthService) RefreshToken(refreshToken string) (string, error) {
	return "", errors.New("not implemented")
}

// Phase 3: DO NOT IMPLEMENT YET
// OAuth2Authorize will be Phase 3 — implement only after Phase 2 is complete
