package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/example/golang-microservices/auth-service/internal/domain"
	"github.com/example/golang-microservices/pkg/jwt"
)

type AuthUsecase struct {
	repo   domain.UserRepository
	hasher domain.PasswordHasher
	tokens jwt.Manager
}

func NewAuthUsecase(repo domain.UserRepository, hasher domain.PasswordHasher, tokens jwt.Manager) *AuthUsecase {
	return &AuthUsecase{repo: repo, hasher: hasher, tokens: tokens}
}

func (uc *AuthUsecase) Register(ctx context.Context, email, password string, role domain.Role) (*domain.User, error) {
	if email == "" || password == "" {
		return nil, errors.New("email and password required")
	}

	hash, err := uc.hasher.Hash(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	u := &domain.User{ID: newID("usr"), Email: email, PasswordHash: hash, Role: role}
	if err := uc.repo.Create(ctx, u); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

func (uc *AuthUsecase) Login(ctx context.Context, email, password string) (*domain.TokenPair, error) {
	u, err := uc.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if u == nil || !uc.hasher.Compare(u.PasswordHash, password) {
		return nil, errors.New("invalid credentials")
	}

	access, exp, err := uc.tokens.GenerateAccessToken(ctx, u.ID, string(u.Role))
	if err != nil {
		return nil, fmt.Errorf("generate access: %w", err)
	}

	refresh, err := uc.tokens.GenerateRefreshToken(ctx, u.ID)
	if err != nil {
		return nil, fmt.Errorf("generate refresh: %w", err)
	}

	if err := uc.repo.SaveRefreshToken(ctx, u.ID, refresh); err != nil {
		return nil, fmt.Errorf("persist refresh: %w", err)
	}

	_ = exp // kept for possible response mapping at handler
	return &domain.TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func (uc *AuthUsecase) Validate(ctx context.Context, accessToken string) (*jwt.Claims, error) {
	return uc.tokens.Validate(ctx, accessToken)
}

func newID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}
