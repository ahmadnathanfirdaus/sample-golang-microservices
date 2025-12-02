package domain

import "context"

type Product struct {
	ID       string
	Name     string
	Category string
	Price    int64
	Stock    int64
}

type ProductRepository interface {
	Create(ctx context.Context, p *Product) (*Product, error)
	Get(ctx context.Context, id string) (*Product, error)
	List(ctx context.Context, page, pageSize int32) ([]Product, error)
	Update(ctx context.Context, p *Product) (*Product, error)
	Delete(ctx context.Context, id string) error
}
