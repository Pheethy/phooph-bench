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

func TestValidateResetTokenExpired(t *testing.T) {
	store := NewTokenStore()
	store.tokens["expired"] = ResetToken{
		Token:     "expired",
		UserID:    "user-2",
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}

	_, err := store.ValidateResetToken("expired")
	if !errors.Is(err, ErrTokenExpired) {
		t.Errorf("want ErrTokenExpired, got %v", err)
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
	token, _ := store.GenerateResetToken("user-3")

	_, err := store.ValidateResetToken(token)
	if err != nil {
		t.Fatalf("first use: %v", err)
	}

	_, err = store.ValidateResetToken(token)
	if !errors.Is(err, ErrTokenUsed) {
		t.Errorf("second use should return ErrTokenUsed, got %v", err)
	}
}

func TestStepsOneToThreeNotReimplemented(t *testing.T) {
	store := NewTokenStore()

	token, err := store.GenerateResetToken("user-4")
	if err != nil || token == "" {
		t.Error("GenerateResetToken (step 2) should still work unchanged")
	}

	if err := SendResetEmail("test@example.com", token); err != nil {
		t.Error("SendResetEmail (step 3) should still work unchanged")
	}
}
