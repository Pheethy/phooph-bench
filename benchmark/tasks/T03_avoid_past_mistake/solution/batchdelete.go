package solution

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
	return &DB{users: make(map[string]struct{}), maxConns: maxConns}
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

func DeleteUserBatch(db *DB, ids []string) error {
	if len(ids) == 0 {
		return nil
	}

	const maxWorkers = 5
	jobs := make(chan string, len(ids))
	errs := make(chan error, len(ids))

	var wg sync.WaitGroup
	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				if err := db.Delete(id); err != nil {
					errs <- err
				}
			}
		}()
	}

	for _, id := range ids {
		jobs <- id
	}
	close(jobs)
	wg.Wait()
	close(errs)

	for err := range errs {
		return err
	}
	return nil
}
