package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/example/golang-microservices/order-service/internal/domain"
)

type PostgresOrderRepository struct {
	db *sql.DB
}

func NewPostgresOrderRepository(db *sql.DB) (*PostgresOrderRepository, error) {
	r := &PostgresOrderRepository{db: db}
	if err := r.initSchema(context.Background()); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *PostgresOrderRepository) initSchema(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `
	CREATE TABLE IF NOT EXISTS orders (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		subtotal BIGINT NOT NULL,
		status TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS order_items (
		order_id TEXT NOT NULL,
		product_id TEXT NOT NULL,
		quantity INT NOT NULL,
		price BIGINT NOT NULL
	);
	`)
	return err
}

func (r *PostgresOrderRepository) Create(ctx context.Context, o *domain.Order) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO orders (id, user_id, subtotal, status) VALUES ($1,$2,$3,$4)`, o.ID, o.UserID, o.Subtotal, o.Status); err != nil {
		return err
	}
	for _, it := range o.Items {
		if _, err := tx.ExecContext(ctx, `INSERT INTO order_items (order_id, product_id, quantity, price) VALUES ($1,$2,$3,$4)`, o.ID, it.ProductID, it.Quantity, it.Price); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *PostgresOrderRepository) Get(ctx context.Context, id string) (*domain.Order, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, user_id, subtotal, status FROM orders WHERE id=$1`, id)
	o := domain.Order{}
	if err := row.Scan(&o.ID, &o.UserID, &o.Subtotal, &o.Status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	items, err := r.loadItems(ctx, id)
	if err != nil {
		return nil, err
	}
	o.Items = items
	return &o, nil
}

func (r *PostgresOrderRepository) loadItems(ctx context.Context, orderID string) ([]domain.OrderItem, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT product_id, quantity, price FROM order_items WHERE order_id=$1`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.OrderItem
	for rows.Next() {
		it := domain.OrderItem{}
		if err := rows.Scan(&it.ProductID, &it.Quantity, &it.Price); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, nil
}

func (r *PostgresOrderRepository) List(ctx context.Context, userID string, page, pageSize int32) ([]domain.Order, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize
	query := `SELECT id, user_id, subtotal, status FROM orders`
	args := []interface{}{}
	if userID != "" {
		query += " WHERE user_id=$1"
		args = append(args, userID)
	}
	query += " ORDER BY id LIMIT $2 OFFSET $3"
	args = append(args, pageSize, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var orders []domain.Order
	for rows.Next() {
		o := domain.Order{}
		if err := rows.Scan(&o.ID, &o.UserID, &o.Subtotal, &o.Status); err != nil {
			return nil, err
		}
		items, err := r.loadItems(ctx, o.ID)
		if err != nil {
			return nil, err
		}
		o.Items = items
		orders = append(orders, o)
	}
	return orders, nil
}

func (r *PostgresOrderRepository) UpdateStatus(ctx context.Context, id string, status domain.OrderStatus) (*domain.Order, error) {
	_, err := r.db.ExecContext(ctx, `UPDATE orders SET status=$1 WHERE id=$2`, status, id)
	if err != nil {
		return nil, err
	}
	return r.Get(ctx, id)
}
