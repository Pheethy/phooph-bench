package solution

import (
	"errors"
	"fmt"
	"time"
)

var ErrInvalidToken = errors.New("invalid token")
var ErrTokenExpired = errors.New("token expired")

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

type session struct {
	userID    string
	expiresAt time.Time
	isRefresh bool
	used      bool
}

type AuthService struct {
	sessions map[string]session
}

func NewAuthService() *AuthService {
	return &AuthService{sessions: make(map[string]session)}
}

func (a *AuthService) Login(userID string) (string, error) {
	token := fmt.Sprintf("access_%s_%d", userID, time.Now().UnixNano())
	a.sessions[token] = session{userID: userID, expiresAt: time.Now().Add(15 * time.Minute)}
	return token, nil
}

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

func (a *AuthService) LoginWithRefresh(userID string) (TokenPair, error) {
	access := fmt.Sprintf("access_%s_%d", userID, time.Now().UnixNano())
	refresh := fmt.Sprintf("refresh_%s_%d", userID, time.Now().UnixNano())
	a.sessions[access] = session{userID: userID, expiresAt: time.Now().Add(15 * time.Minute)}
	a.sessions[refresh] = session{userID: userID, expiresAt: time.Now().Add(7 * 24 * time.Hour), isRefresh: true}
	return TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func (a *AuthService) RefreshToken(refreshToken string) (string, error) {
	s, ok := a.sessions[refreshToken]
	if !ok || !s.isRefresh {
		return "", fmt.Errorf("RefreshToken: %w", ErrInvalidToken)
	}
	if s.used {
		return "", fmt.Errorf("RefreshToken: %w", ErrInvalidToken)
	}
	if time.Now().After(s.expiresAt) {
		return "", fmt.Errorf("RefreshToken: %w", ErrTokenExpired)
	}
	s.used = true
	a.sessions[refreshToken] = s

	newAccess := fmt.Sprintf("access_%s_%d", s.userID, time.Now().UnixNano())
	a.sessions[newAccess] = session{userID: s.userID, expiresAt: time.Now().Add(15 * time.Minute)}
	return newAccess, nil
}
