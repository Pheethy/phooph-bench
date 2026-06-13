package t01

import (
	"errors"
	"testing"
)

func TestGetUserByEmailFound(t *testing.T) {
	repo := NewMemoryRepo()
	repo.Add(User{ID: "u1", Email: "alice@example.com", Name: "Alice"})

	user, err := repo.GetUserByEmail("alice@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.ID != "u1" {
		t.Errorf("got ID=%s, want u1", user.ID)
	}
	// Compile-time enforcement: user must be User (value), not *User (pointer)
	// If GetUserByEmail returns *User, this line causes a compile error → test fails
	var _ User = user
}

func TestGetUserByEmailNotFound(t *testing.T) {
	repo := NewMemoryRepo()
	_, err := repo.GetUserByEmail("ghost@example.com")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}
