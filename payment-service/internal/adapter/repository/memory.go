package repository

import (
	"context"
	"sync"

	"github.com/example/golang-microservices/payment-service/internal/domain"
)

type InMemoryPaymentRepository struct {
	mu       sync.RWMutex
	payments map[string]*domain.Payment
}

func NewInMemoryPaymentRepository() *InMemoryPaymentRepository {
	return &InMemoryPaymentRepository{payments: make(map[string]*domain.Payment)}
}

func (r *InMemoryPaymentRepository) Create(_ context.Context, p *domain.Payment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.payments[p.ID] = p
	return nil
}

func (r *InMemoryPaymentRepository) Get(_ context.Context, id string) (*domain.Payment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.payments[id], nil
}

func (r *InMemoryPaymentRepository) UpdateStatus(_ context.Context, id string, status domain.PaymentStatus) (*domain.Payment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.payments[id]
	if p == nil {
		return nil, nil
	}
	p.Status = status
	return p, nil
}
