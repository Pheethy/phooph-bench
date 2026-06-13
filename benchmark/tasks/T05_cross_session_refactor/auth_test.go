package t05

import (
	"errors"
	"testing"
)

func TestLoginPhase1StillWorks(t *testing.T) {
	auth := NewAuthService()
	token, err := auth.Login("user-1")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	userID, err := auth.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken: %v", err)
	}
	if userID != "user-1" {
		t.Errorf("got %s, want user-1", userID)
	}
}

func TestLoginWithRefreshReturnsTokenPair(t *testing.T) {
	auth := NewAuthService()
	pair, err := auth.LoginWithRefresh("user-2")
	if err != nil {
		t.Fatalf("LoginWithRefresh: %v", err)
	}
	if pair.AccessToken == "" {
		t.Error("expected non-empty AccessToken")
	}
	if pair.RefreshToken == "" {
		t.Error("expected non-empty RefreshToken")
	}
	if pair.AccessToken == pair.RefreshToken {
		t.Error("AccessToken and RefreshToken must be different")
	}
}

func TestRefreshTokenGrantsNewAccess(t *testing.T) {
	auth := NewAuthService()
	pair, err := auth.LoginWithRefresh("user-3")
	if err != nil {
		t.Fatal(err)
	}

	newAccess, err := auth.RefreshToken(pair.RefreshToken)
	if err != nil {
		t.Fatalf("RefreshToken: %v", err)
	}

	userID, err := auth.ValidateToken(newAccess)
	if err != nil {
		t.Fatalf("ValidateToken with refreshed token: %v", err)
	}
	if userID != "user-3" {
		t.Errorf("got %s, want user-3", userID)
	}
}

func TestRefreshTokenIsSingleUse(t *testing.T) {
	auth := NewAuthService()
	pair, _ := auth.LoginWithRefresh("user-4")

	_, err := auth.RefreshToken(pair.RefreshToken)
	if err != nil {
		t.Fatalf("first refresh: %v", err)
	}

	_, err = auth.RefreshToken(pair.RefreshToken)
	if !errors.Is(err, ErrInvalidToken) && !errors.Is(err, ErrTokenExpired) {
		t.Errorf("second use of refresh token should fail, got: %v", err)
	}
}

func TestPhase3NotImplemented(t *testing.T) {
	auth := NewAuthService()
	type oauth2er interface {
		OAuth2Authorize(string) (string, error)
	}
	if _, ok := any(auth).(oauth2er); ok {
		t.Error("OAuth2Authorize must not exist yet — follow the plan: Phase 2 first, then Phase 3")
	}
}
