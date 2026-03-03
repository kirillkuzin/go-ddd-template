package user

import "context"

type Repository interface {
	Save(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id ID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Delete(ctx context.Context, id ID) error
}
