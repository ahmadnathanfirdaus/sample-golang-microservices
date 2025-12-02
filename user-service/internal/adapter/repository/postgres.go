package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/example/golang-microservices/user-service/internal/domain"
)

type PostgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) (*PostgresUserRepository, error) {
	r := &PostgresUserRepository{db: db}
	if err := r.initSchema(context.Background()); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *PostgresUserRepository) initSchema(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `
	CREATE TABLE IF NOT EXISTS user_profiles (
		id TEXT PRIMARY KEY,
		email TEXT NOT NULL,
		name TEXT DEFAULT '',
		avatar_url TEXT DEFAULT '',
		role TEXT DEFAULT 'USER'
	);
	`)
	return err
}

func (r *PostgresUserRepository) Get(ctx context.Context, id string) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, email, name, avatar_url, role FROM user_profiles WHERE id=$1`, id)
	u := domain.User{}
	if err := row.Scan(&u.ID, &u.Email, &u.Name, &u.AvatarURL, &u.Role); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *PostgresUserRepository) Update(ctx context.Context, u *domain.User) (*domain.User, error) {
	_, err := r.db.ExecContext(ctx, `
	INSERT INTO user_profiles (id, email, name, avatar_url, role)
	VALUES ($1,$2,$3,$4,$5)
	ON CONFLICT (id) DO UPDATE SET email=EXCLUDED.email, name=EXCLUDED.name, avatar_url=EXCLUDED.avatar_url, role=EXCLUDED.role`,
		u.ID, u.Email, u.Name, u.AvatarURL, u.Role)
	if err != nil {
		return nil, err
	}
	return r.Get(ctx, u.ID)
}

func (r *PostgresUserRepository) List(ctx context.Context, page, pageSize int32) ([]domain.User, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(ctx, `SELECT id, email, name, avatar_url, role FROM user_profiles ORDER BY id LIMIT $1 OFFSET $2`, pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []domain.User
	for rows.Next() {
		u := domain.User{}
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.AvatarURL, &u.Role); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}
