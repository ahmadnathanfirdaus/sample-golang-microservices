package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/example/golang-microservices/auth-service/internal/domain"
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
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL,
		refresh_token TEXT
	);
	`)
	return err
}

func (r *PostgresUserRepository) Create(ctx context.Context, u *domain.User) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO users (id, email, password_hash, role) VALUES ($1,$2,$3,$4)`, u.ID, u.Email, u.PasswordHash, u.Role)
	return err
}

func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, email, password_hash, role, COALESCE(refresh_token,'') FROM users WHERE email=$1`, email)
	u := domain.User{}
	var refresh string
	if err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &refresh); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, email, password_hash, role, COALESCE(refresh_token,'') FROM users WHERE id=$1`, id)
	u := domain.User{}
	var refresh string
	if err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &refresh); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *PostgresUserRepository) SaveRefreshToken(ctx context.Context, userID, refreshToken string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET refresh_token=$1 WHERE id=$2`, refreshToken, userID)
	return err
}

func (r *PostgresUserRepository) ValidateRefreshToken(ctx context.Context, userID, refreshToken string) (bool, error) {
	row := r.db.QueryRowContext(ctx, `SELECT refresh_token FROM users WHERE id=$1`, userID)
	var stored string
	if err := row.Scan(&stored); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return stored == refreshToken, nil
}
