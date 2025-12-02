package domain

import "context"

type User struct {
	ID        string
	Email     string
	Name      string
	AvatarURL string
	Role      string
}

type UserRepository interface {
	Get(ctx context.Context, id string) (*User, error)
	Update(ctx context.Context, u *User) (*User, error)
	List(ctx context.Context, page, pageSize int32) ([]User, error)
}
