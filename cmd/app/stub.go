package main

import (
	"context"
	"sync"

	"github.com/kirillkuzin/go-ddd-template/internal/domain/user"
)

// stubUserRepo — in-memory repository for local dev/testing.
// Replace with postgres.UserRepository in production.
type stubUserRepo struct {
	mu    sync.RWMutex
	users map[user.ID]*user.User
}

func (r *stubUserRepo) Save(ctx context.Context, u *user.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.users == nil {
		r.users = make(map[user.ID]*user.User)
	}
	r.users[u.ID()] = u
	return nil
}

func (r *stubUserRepo) GetByID(ctx context.Context, id user.ID) (*user.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.users[id]
	if !ok {
		return nil, user.ErrUserNotFound
	}
	return u, nil
}

func (r *stubUserRepo) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, u := range r.users {
		if u.Email() == email {
			return u, nil
		}
	}
	return nil, user.ErrUserNotFound
}

func (r *stubUserRepo) Delete(ctx context.Context, id user.ID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.users, id)
	return nil
}
