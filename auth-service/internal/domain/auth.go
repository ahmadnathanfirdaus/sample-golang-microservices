package domain

import "context"

type Role string

const (
	RoleAdmin Role = "ADMIN"
	RoleUser  Role = "USER"
)

type User struct {
	ID           string
	Email        string
	PasswordHash string
	Role         Role
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

type UserRepository interface {
	Create(ctx context.Context, u *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
	SaveRefreshToken(ctx context.Context, userID, refreshToken string) error
	ValidateRefreshToken(ctx context.Context, userID, refreshToken string) (bool, error)
}

// PasswordHasher abstracts hashing so usecases avoid concrete crypto choice.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash string, password string) bool
}
