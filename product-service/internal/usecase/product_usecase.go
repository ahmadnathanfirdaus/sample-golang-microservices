package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/example/golang-microservices/product-service/internal/domain"
)

type ProductUsecase struct {
	repo domain.ProductRepository
}

func NewProductUsecase(repo domain.ProductRepository) *ProductUsecase {
	return &ProductUsecase{repo: repo}
}

func (uc *ProductUsecase) CreateProduct(ctx context.Context, p *domain.Product) (*domain.Product, error) {
	if p.Name == "" {
		return nil, fmt.Errorf("name required")
	}
	p.ID = fmt.Sprintf("prd-%d", time.Now().UnixNano())
	return uc.repo.Create(ctx, p)
}

func (uc *ProductUsecase) GetProduct(ctx context.Context, id string) (*domain.Product, error) {
	return uc.repo.Get(ctx, id)
}

func (uc *ProductUsecase) ListProducts(ctx context.Context, page, pageSize int32) ([]domain.Product, error) {
	return uc.repo.List(ctx, page, pageSize)
}

func (uc *ProductUsecase) UpdateProduct(ctx context.Context, p *domain.Product) (*domain.Product, error) {
	if p.ID == "" {
		return nil, fmt.Errorf("id required")
	}
	return uc.repo.Update(ctx, p)
}

func (uc *ProductUsecase) DeleteProduct(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
