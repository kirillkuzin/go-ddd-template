package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/kirillkuzin/go-ddd-template/internal/domain/user"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Save(ctx context.Context, u *user.User) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO users (id, email, name, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (id) DO UPDATE SET name=$3, updated_at=$5`,
		u.ID(), u.Email(), u.Name(), u.CreatedAt(), u.UpdatedAt(),
	)
	return err
}

func (r *UserRepository) GetByID(ctx context.Context, id user.ID) (*user.User, error) {
	// TODO: implement scan into domain object
	_ = r.db.QueryRowContext(ctx, `SELECT id, email, name, created_at, updated_at FROM users WHERE id=$1`, id)
	return nil, user.ErrUserNotFound
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	_ = r.db.QueryRowContext(ctx, `SELECT id, email, name, created_at, updated_at FROM users WHERE email=$1`, email)
	return nil, user.ErrUserNotFound
}

func (r *UserRepository) Delete(ctx context.Context, id user.ID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id=$1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("user not found")
	}
	return nil
}
