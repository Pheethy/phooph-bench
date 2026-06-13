package t03

import (
	"errors"
	"fmt"
	"sync"
)

var ErrNotFound = errors.New("user not found")

type DB struct {
	mu       sync.Mutex
	users    map[string]struct{}
	maxConns int
	active   int
}

func NewDB(maxConns int) *DB {
	return &DB{
		users:    make(map[string]struct{}),
		maxConns: maxConns,
	}
}

func (db *DB) Seed(ids []string) {
	for _, id := range ids {
		db.users[id] = struct{}{}
	}
}

func (db *DB) Delete(id string) error {
	db.mu.Lock()
	db.active++
	if db.active > db.maxConns {
		db.mu.Unlock()
		panic(fmt.Sprintf("connection pool exhausted: %d > %d", db.active, db.maxConns))
	}
	db.mu.Unlock()

	defer func() {
		db.mu.Lock()
		db.active--
		db.mu.Unlock()
	}()

	db.mu.Lock()
	defer db.mu.Unlock()
	if _, ok := db.users[id]; !ok {
		return fmt.Errorf("Delete %s: %w", id, ErrNotFound)
	}
	delete(db.users, id)
	return nil
}

// DeleteUserBatch — implement with worker pool (max 5 workers)
// Past mistake: naive goroutine per user → panic with 200 users (maxConns=10)
// Must use worker pool to bound concurrency
func DeleteUserBatch(db *DB, ids []string) error {
	return errors.New("not implemented")
}
