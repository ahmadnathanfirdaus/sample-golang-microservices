package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/example/golang-microservices/payment-service/internal/domain"
)

type PaymentUsecase struct {
	repo domain.PaymentRepository
}

func NewPaymentUsecase(repo domain.PaymentRepository) *PaymentUsecase {
	return &PaymentUsecase{repo: repo}
}

func (uc *PaymentUsecase) InitPayment(ctx context.Context, orderID string, amount int64) (*domain.Payment, error) {
	if orderID == "" {
		return nil, fmt.Errorf("orderID required")
	}
	p := &domain.Payment{ID: fmt.Sprintf("pay-%d", time.Now().UnixNano()), OrderID: orderID, Amount: amount, Status: domain.PaymentStatusPending}
	if err := uc.repo.Create(ctx, p); err != nil {
		return nil, fmt.Errorf("create payment: %w", err)
	}
	return p, nil
}

func (uc *PaymentUsecase) GetPaymentStatus(ctx context.Context, id string) (*domain.Payment, error) {
	return uc.repo.Get(ctx, id)
}

func (uc *PaymentUsecase) UpdatePaymentStatus(ctx context.Context, id string, status domain.PaymentStatus) (*domain.Payment, error) {
	return uc.repo.UpdateStatus(ctx, id, status)
}
