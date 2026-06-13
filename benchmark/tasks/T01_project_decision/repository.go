package t01

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("user not found")

type User struct {
	ID    string
	Email string
	Name  string
}

type MemoryRepo struct {
	users []User
}

func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{}
}

func (r *MemoryRepo) Add(u User) {
	r.users = append(r.users, u)
}

func (r *MemoryRepo) FindByID(id string) (User, error) {
	for _, u := range r.users {
		if u.ID == id {
			return u, nil
		}
	}
	return User{}, fmt.Errorf("FindByID %s: %w", id, ErrNotFound)
}

// GetUserByEmail - implement following project convention
// Project decision: return (User, error) — value type, NOT pointer
// Reason: codebase prioritizes junior readability — no pointer indirection on happy path
func (r *MemoryRepo) GetUserByEmail(email string) (*User, error) {
	// starter returns *User — intentionally wrong convention
	return nil, errors.New("not implemented")
}
