package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/example/golang-microservices/order-service/internal/domain"
)

type OrderUsecase struct {
	repo    domain.OrderRepository
	product domain.ProductClient
	payment domain.PaymentClient
}

func NewOrderUsecase(r domain.OrderRepository, p domain.ProductClient, pay domain.PaymentClient) *OrderUsecase {
	return &OrderUsecase{repo: r, product: p, payment: pay}
}

func (uc *OrderUsecase) CreateOrder(ctx context.Context, userID string, items []domain.OrderItem) (*domain.Order, string, error) {
	if userID == "" {
		return nil, "", fmt.Errorf("userID required")
	}
	var subtotal int64
	for i, it := range items {
		price, err := uc.product.GetProduct(ctx, it.ProductID)
		if err != nil {
			return nil, "", fmt.Errorf("get product %s: %w", it.ProductID, err)
		}
		items[i].Price = price
		subtotal += price * int64(it.Quantity)
	}

	order := &domain.Order{ID: fmt.Sprintf("ord-%d", time.Now().UnixNano()), UserID: userID, Items: items, Subtotal: subtotal, Status: domain.OrderStatusPending}
	if err := uc.repo.Create(ctx, order); err != nil {
		return nil, "", fmt.Errorf("create order: %w", err)
	}

	paymentID, err := uc.payment.InitPayment(ctx, order.ID, subtotal)
	if err != nil {
		return order, "", fmt.Errorf("init payment: %w", err)
	}
	return order, paymentID, nil
}

func (uc *OrderUsecase) UpdateOrderStatus(ctx context.Context, id string, status domain.OrderStatus) (*domain.Order, error) {
	return uc.repo.UpdateStatus(ctx, id, status)
}

func (uc *OrderUsecase) GetOrder(ctx context.Context, id string) (*domain.Order, error) {
	return uc.repo.Get(ctx, id)
}

func (uc *OrderUsecase) ListOrders(ctx context.Context, userID string, page, pageSize int32) ([]domain.Order, error) {
	return uc.repo.List(ctx, userID, page, pageSize)
}
