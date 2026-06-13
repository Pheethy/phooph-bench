package solution

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("user not found")

// DeletedAt removed — PDPA hard delete requirement
type User struct {
	ID    string
	Email string
	Name  string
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

func (s *UserStore) DeleteUser(id string) error {
	if _, ok := s.users[id]; !ok {
		return fmt.Errorf("DeleteUser %s: %w", id, ErrNotFound)
	}
	delete(s.users, id)
	return nil
}
