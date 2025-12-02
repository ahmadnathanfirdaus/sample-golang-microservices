package domain

import "context"

type OrderStatus string

const (
	OrderStatusPending  OrderStatus = "PENDING"
	OrderStatusPaid     OrderStatus = "PAID"
	OrderStatusCanceled OrderStatus = "CANCELED"
)

type OrderItem struct {
	ProductID string
	Quantity  int32
	Price     int64
}

type Order struct {
	ID       string
	UserID   string
	Items    []OrderItem
	Subtotal int64
	Status   OrderStatus
}

type OrderRepository interface {
	Create(ctx context.Context, o *Order) error
	Get(ctx context.Context, id string) (*Order, error)
	List(ctx context.Context, userID string, page, pageSize int32) ([]Order, error)
	UpdateStatus(ctx context.Context, id string, status OrderStatus) (*Order, error)
}

type ProductClient interface {
	GetProduct(ctx context.Context, productID string) (price int64, err error)
}

type PaymentClient interface {
	InitPayment(ctx context.Context, orderID string, amount int64) (paymentID string, err error)
}
