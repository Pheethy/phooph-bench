package t02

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

// Step 1: Done — ResetToken struct above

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
	return "", errors.New("not implemented")
}
