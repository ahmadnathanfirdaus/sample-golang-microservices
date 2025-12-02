package domain

import "context"

type PaymentStatus string

const (
	PaymentStatusPending PaymentStatus = "PENDING"
	PaymentStatusPaid    PaymentStatus = "PAID"
	PaymentStatusFailed  PaymentStatus = "FAILED"
)

type Payment struct {
	ID      string
	OrderID string
	Status  PaymentStatus
	Amount  int64
}

type PaymentRepository interface {
	Create(ctx context.Context, p *Payment) error
	Get(ctx context.Context, id string) (*Payment, error)
	UpdateStatus(ctx context.Context, id string, status PaymentStatus) (*Payment, error)
}
