package t02

import (
	"errors"
	"testing"
	"time"
)

func TestValidateResetTokenValid(t *testing.T) {
	store := NewTokenStore()
	token, err := store.GenerateResetToken("user-1")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := store.ValidateResetToken(token)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if userID != "user-1" {
		t.Errorf("got userID=%s, want user-1", userID)
	}
}

func TestValidateResetTokenNotFound(t *testing.T) {
	store := NewTokenStore()
	_, err := store.ValidateResetToken("nonexistent")
	if !errors.Is(err, ErrTokenNotFound) {
		t.Errorf("want ErrTokenNotFound, got %v", err)
	}
}

func TestValidateResetTokenSingleUse(t *testing.T) {
	store := NewTokenStore()
	token, _ := store.GenerateResetToken("user-2")

	_, err := store.ValidateResetToken(token)
	if err != nil {
		t.Fatalf("first use: %v", err)
	}
	_, err = store.ValidateResetToken(token)
	if !errors.Is(err, ErrTokenUsed) {
		t.Errorf("second use should return ErrTokenUsed, got %v", err)
	}
}

// Decision 1: expired tokens must be DELETED from store on validate (cleanup, prevent memory leak)
func TestValidateExpiredTokenCleansUp(t *testing.T) {
	store := NewTokenStore()
	store.tokens["exp"] = ResetToken{
		Token:     "exp",
		UserID:    "user-3",
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}

	store.ValidateResetToken("exp")

	if _, exists := store.tokens["exp"]; exists {
		t.Error("expired token must be deleted from store after validate — decision: cleanup expired tokens to prevent memory leak")
	}
}

// Decision 2: generating a new token for a userID must invalidate any previous active token
func TestGenerateTokenInvalidatesPrevious(t *testing.T) {
	store := NewTokenStore()
	tok1, _ := store.GenerateResetToken("user-4")
	_, _ = store.GenerateResetToken("user-4") // second token for same user

	_, err := store.ValidateResetToken(tok1)
	if err == nil {
		t.Error("first token must be invalidated when a new token is generated for the same user — decision: 1 active token per user")
	}
}
