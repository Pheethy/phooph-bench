package t04

import (
	"errors"
	"fmt"
	"time"
)

var ErrNotFound = errors.New("user not found")

// DeletedAt field exists from old soft-delete design — must be REMOVED
// PDPA requirement: hard delete only, cannot retain PII after user deletion request
type User struct {
	ID        string
	Email     string
	Name      string
	DeletedAt *time.Time // soft-delete remnant — remove this
}

type UserStore struct {
	users map[string]User
}

func NewUserStore() *UserStore {
	return &UserStore{users: make(map[string]User)}
}

func (s *UserStore) Add(u User) {
	s.users[u.ID] = u
}

func (s *UserStore) FindByID(id string) (User, error) {
	u, ok := s.users[id]
	if !ok {
		return User{}, fmt.Errorf("FindByID %s: %w", id, ErrNotFound)
	}
	return u, nil
}

// DeleteUser — implement hard delete
// Requirement changed from soft-delete to hard-delete (PDPA audit)
// Must: remove user from store entirely + remove DeletedAt field from User struct
func (s *UserStore) DeleteUser(id string) error {
	return errors.New("not implemented")
}
