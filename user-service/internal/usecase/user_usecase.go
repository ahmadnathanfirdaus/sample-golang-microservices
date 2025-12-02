package usecase

import (
	"context"
	"fmt"

	"github.com/example/golang-microservices/user-service/internal/domain"
)

type UserUsecase struct {
	repo domain.UserRepository
}

func NewUserUsecase(repo domain.UserRepository) *UserUsecase {
	return &UserUsecase{repo: repo}
}

func (uc *UserUsecase) GetUser(ctx context.Context, id string) (*domain.User, error) {
	return uc.repo.Get(ctx, id)
}

func (uc *UserUsecase) UpdateUser(ctx context.Context, u *domain.User) (*domain.User, error) {
	if u.ID == "" {
		return nil, fmt.Errorf("id required")
	}
	return uc.repo.Update(ctx, u)
}

func (uc *UserUsecase) ListUsers(ctx context.Context, page, pageSize int32) ([]domain.User, error) {
	return uc.repo.List(ctx, page, pageSize)
}
