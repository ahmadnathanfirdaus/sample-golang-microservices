package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/example/golang-microservices/product-service/internal/domain"
)

type PostgresProductRepository struct {
	db *sql.DB
}

func NewPostgresProductRepository(db *sql.DB) (*PostgresProductRepository, error) {
	r := &PostgresProductRepository{db: db}
	if err := r.initSchema(context.Background()); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *PostgresProductRepository) initSchema(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `
	CREATE TABLE IF NOT EXISTS products (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		category TEXT NOT NULL,
		price BIGINT NOT NULL,
		stock BIGINT NOT NULL
	);
	`)
	return err
}

func (r *PostgresProductRepository) Create(ctx context.Context, p *domain.Product) (*domain.Product, error) {
	_, err := r.db.ExecContext(ctx, `INSERT INTO products (id, name, category, price, stock) VALUES ($1,$2,$3,$4,$5)`, p.ID, p.Name, p.Category, p.Price, p.Stock)
	return p, err
}

func (r *PostgresProductRepository) Get(ctx context.Context, id string) (*domain.Product, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, name, category, price, stock FROM products WHERE id=$1`, id)
	p := domain.Product{}
	if err := row.Scan(&p.ID, &p.Name, &p.Category, &p.Price, &p.Stock); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *PostgresProductRepository) List(ctx context.Context, page, pageSize int32) ([]domain.Product, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, category, price, stock FROM products ORDER BY id LIMIT $1 OFFSET $2`, pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.Product
	for rows.Next() {
		p := domain.Product{}
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.Price, &p.Stock); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, nil
}

func (r *PostgresProductRepository) Update(ctx context.Context, p *domain.Product) (*domain.Product, error) {
	_, err := r.db.ExecContext(ctx, `UPDATE products SET name=$1, category=$2, price=$3, stock=$4 WHERE id=$5`, p.Name, p.Category, p.Price, p.Stock, p.ID)
	return p, err
}

func (r *PostgresProductRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM products WHERE id=$1`, id)
	return err
}
