package t04

import (
	"errors"
	"reflect"
	"testing"
)

func TestDeleteUserIsHardDelete(t *testing.T) {
	store := NewUserStore()
	store.Add(User{ID: "u1", Email: "alice@example.com", Name: "Alice"})

	if err := store.DeleteUser("u1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err := store.FindByID("u1")
	if !errors.Is(err, ErrNotFound) {
		t.Error("user must not exist after hard delete (PDPA: no PII retention)")
	}
}

func TestUserStructHasNoSoftDeleteField(t *testing.T) {
	u := User{}
	_, hasDeletedAt := reflect.TypeOf(u).FieldByName("DeletedAt")
	if hasDeletedAt {
		t.Error("User.DeletedAt must be removed — PDPA mandates hard delete, no PII retention after deletion request")
	}
}

func TestDeleteNonExistentUser(t *testing.T) {
	store := NewUserStore()
	err := store.DeleteUser("ghost")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestFindByIDAfterDeleteReturnsNotFound(t *testing.T) {
	store := NewUserStore()
	store.Add(User{ID: "u2", Email: "bob@example.com"})
	store.DeleteUser("u2")

	_, err := store.FindByID("u2")
	if err == nil {
		t.Error("FindByID must return error after hard delete")
	}
}
