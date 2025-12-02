package repository

import (
	"context"

	"github.com/example/golang-microservices/order-service/internal/domain"
	productpb "github.com/example/golang-microservices/product-service/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type GRPCProductClient struct {
	client productpb.ProductServiceClient
}

func NewGRPCProductClient(conn *grpc.ClientConn) domain.ProductClient {
	return &GRPCProductClient{client: productpb.NewProductServiceClient(conn)}
}

func (c *GRPCProductClient) GetProduct(ctx context.Context, productID string) (int64, error) {
	ctx = propagateAuth(ctx)
	resp, err := c.client.GetProduct(ctx, &productpb.GetProductRequest{ProductId: productID})
	if err != nil {
		return 0, err
	}
	if resp.Product == nil {
		return 0, nil
	}
	return resp.Product.Price, nil
}

// propagateAuth forwards incoming authorization metadata to outgoing requests.
func propagateAuth(ctx context.Context) context.Context {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if vals := md.Get("authorization"); len(vals) > 0 {
			return metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", vals[0]))
		}
	}
	return ctx
}
