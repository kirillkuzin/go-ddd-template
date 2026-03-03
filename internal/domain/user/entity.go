package user

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrEmailAlreadyTaken = errors.New("email already taken")
	ErrInvalidEmail      = errors.New("invalid email")
)

type ID = uuid.UUID

type User struct {
	id        ID
	email     string
	name      string
	createdAt time.Time
	updatedAt time.Time
}

type CreateUserCmd struct {
	Email string
	Name  string
}

func New(cmd CreateUserCmd) (*User, error) {
	if cmd.Email == "" {
		return nil, ErrInvalidEmail
	}
	now := time.Now()
	return &User{
		id:        uuid.New(),
		email:     cmd.Email,
		name:      cmd.Name,
		createdAt: now,
		updatedAt: now,
	}, nil
}

func (u *User) ID() ID            { return u.id }
func (u *User) Email() string     { return u.email }
func (u *User) Name() string      { return u.name }
func (u *User) CreatedAt() time.Time { return u.createdAt }
func (u *User) UpdatedAt() time.Time { return u.updatedAt }

func (u *User) Rename(name string) {
	u.name = name
	u.updatedAt = time.Now()
}
