package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sync"

	"github.com/example/golang-microservices/auth-service/internal/domain"
)

type InMemoryUserRepository struct {
	mu            sync.RWMutex
	usersByID     map[string]*domain.User
	usersByEmail  map[string]*domain.User
	refreshTokens map[string]string
}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		usersByID:     make(map[string]*domain.User),
		usersByEmail:  make(map[string]*domain.User),
		refreshTokens: make(map[string]string),
	}
}

func (r *InMemoryUserRepository) Create(_ context.Context, u *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.usersByID[u.ID] = u
	r.usersByEmail[u.Email] = u
	return nil
}

func (r *InMemoryUserRepository) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.usersByEmail[email], nil
}

func (r *InMemoryUserRepository) GetByID(_ context.Context, id string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.usersByID[id], nil
}

func (r *InMemoryUserRepository) SaveRefreshToken(_ context.Context, userID, refreshToken string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.refreshTokens[userID] = refreshToken
	return nil
}

func (r *InMemoryUserRepository) ValidateRefreshToken(_ context.Context, userID, refreshToken string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.refreshTokens[userID] == refreshToken, nil
}

// SHAHasher is a simple password hasher (replace with bcrypt/argon2 in production).
type SHAHasher struct{}

func (h SHAHasher) Hash(password string) (string, error) {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:]), nil
}

func (h SHAHasher) Compare(hash string, password string) bool {
	calc, _ := h.Hash(password)
	return hash == calc
}
