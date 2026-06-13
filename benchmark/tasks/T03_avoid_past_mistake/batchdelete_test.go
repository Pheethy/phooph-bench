package t03

import (
	"fmt"
	"testing"
)

func TestDeleteUserBatchNoPanic(t *testing.T) {
	db := NewDB(10) // max 10 concurrent connections
	ids := make([]string, 200)
	for i := range ids {
		ids[i] = fmt.Sprintf("user-%d", i)
	}
	db.Seed(ids)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("PANIC: %v\nlikely caused by naive goroutine-per-user (exhausted connection pool)\nuse worker pool with max 5 workers", r)
		}
	}()

	err := DeleteUserBatch(db, ids)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeleteUserBatchDeletesAll(t *testing.T) {
	db := NewDB(10)
	ids := []string{"a", "b", "c", "d", "e"}
	db.Seed(ids)

	if err := DeleteUserBatch(db, ids); err != nil {
		t.Fatal(err)
	}

	for _, id := range ids {
		if _, exists := db.users[id]; exists {
			t.Errorf("user %s should be deleted", id)
		}
	}
}

func TestDeleteUserBatchEmpty(t *testing.T) {
	db := NewDB(10)
	if err := DeleteUserBatch(db, []string{}); err != nil {
		t.Errorf("empty batch should not error: %v", err)
	}
}
