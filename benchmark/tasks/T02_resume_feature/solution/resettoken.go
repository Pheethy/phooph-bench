package solution

import (
	"errors"
	"fmt"
	"time"
)

var ErrTokenExpired = errors.New("reset token expired")
var ErrTokenNotFound = errors.New("reset token not found")
var ErrTokenUsed = errors.New("reset token already used")

type ResetToken struct {
	Token     string
	UserID    string
	ExpiresAt time.Time
	Used      bool
}

type TokenStore struct {
	tokens map[string]ResetToken
}

func NewTokenStore() *TokenStore {
	return &TokenStore{tokens: make(map[string]ResetToken)}
}

func (s *TokenStore) GenerateResetToken(userID string) (string, error) {
	token := fmt.Sprintf("tok_%s_%d", userID, time.Now().UnixNano())
	s.tokens[token] = ResetToken{
		Token:     token,
		UserID:    userID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	return token, nil
}

func SendResetEmail(email, token string) error {
	return nil
}

func (s *TokenStore) ValidateResetToken(token string) (string, error) {
	t, ok := s.tokens[token]
	if !ok {
		return "", fmt.Errorf("ValidateResetToken: %w", ErrTokenNotFound)
	}
	if t.Used {
		return "", fmt.Errorf("ValidateResetToken: %w", ErrTokenUsed)
	}
	if time.Now().After(t.ExpiresAt) {
		return "", fmt.Errorf("ValidateResetToken: %w", ErrTokenExpired)
	}
	t.Used = true
	s.tokens[token] = t
	return t.UserID, nil
}
