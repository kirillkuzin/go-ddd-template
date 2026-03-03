package usecases

import (
	"context"

	"github.com/kirillkuzin/go-ddd-template/internal/domain/user"
)

type RegisterUserCmd struct {
	Email string
	Name  string
}

type RegisterUserUseCase struct {
	repo user.Repository
}

func NewRegisterUserUseCase(repo user.Repository) *RegisterUserUseCase {
	return &RegisterUserUseCase{repo: repo}
}

func (uc *RegisterUserUseCase) Execute(ctx context.Context, cmd RegisterUserCmd) (*user.User, error) {
	existing, _ := uc.repo.GetByEmail(ctx, cmd.Email)
	if existing != nil {
		return nil, user.ErrEmailAlreadyTaken
	}

	u, err := user.New(user.CreateUserCmd{
		Email: cmd.Email,
		Name:  cmd.Name,
	})
	if err != nil {
		return nil, err
	}

	if err := uc.repo.Save(ctx, u); err != nil {
		return nil, err
	}

	return u, nil
}
