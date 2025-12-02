package grpcclient

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Dial wraps grpc.DialContext with sane defaults and a timeout.
func Dial(ctx context.Context, target string, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
	dialCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	baseOpts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	baseOpts = append(baseOpts, opts...)
	return grpc.DialContext(dialCtx, target, baseOpts...)
}
