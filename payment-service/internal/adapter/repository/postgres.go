package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/example/golang-microservices/payment-service/internal/domain"
)

type PostgresPaymentRepository struct {
	db *sql.DB
}

func NewPostgresPaymentRepository(db *sql.DB) (*PostgresPaymentRepository, error) {
	r := &PostgresPaymentRepository{db: db}
	if err := r.initSchema(context.Background()); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *PostgresPaymentRepository) initSchema(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `
	CREATE TABLE IF NOT EXISTS payments (
		id TEXT PRIMARY KEY,
		order_id TEXT NOT NULL,
		status TEXT NOT NULL,
		amount BIGINT NOT NULL
	);
	`)
	return err
}

func (r *PostgresPaymentRepository) Create(ctx context.Context, p *domain.Payment) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO payments (id, order_id, status, amount) VALUES ($1,$2,$3,$4)`, p.ID, p.OrderID, p.Status, p.Amount)
	return err
}

func (r *PostgresPaymentRepository) Get(ctx context.Context, id string) (*domain.Payment, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, order_id, status, amount FROM payments WHERE id=$1`, id)
	p := domain.Payment{}
	if err := row.Scan(&p.ID, &p.OrderID, &p.Status, &p.Amount); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *PostgresPaymentRepository) UpdateStatus(ctx context.Context, id string, status domain.PaymentStatus) (*domain.Payment, error) {
	_, err := r.db.ExecContext(ctx, `UPDATE payments SET status=$1 WHERE id=$2`, status, id)
	if err != nil {
		return nil, err
	}
	return r.Get(ctx, id)
}
