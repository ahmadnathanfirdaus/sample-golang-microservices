package repository

import (
	"context"

	"github.com/example/golang-microservices/order-service/internal/domain"
	paymentpb "github.com/example/golang-microservices/payment-service/proto"
	"google.golang.org/grpc"
)

type GRPCPaymentClient struct {
	client paymentpb.PaymentServiceClient
}

func NewGRPCPaymentClient(conn *grpc.ClientConn) domain.PaymentClient {
	return &GRPCPaymentClient{client: paymentpb.NewPaymentServiceClient(conn)}
}

func (c *GRPCPaymentClient) InitPayment(ctx context.Context, orderID string, amount int64) (string, error) {
	ctx = propagateAuth(ctx)
	resp, err := c.client.InitPayment(ctx, &paymentpb.InitPaymentRequest{OrderId: orderID, Amount: amount})
	if err != nil {
		return "", err
	}
	if resp.Payment == nil {
		return "", nil
	}
	return resp.Payment.Id, nil
}
