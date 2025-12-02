package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	authpb "github.com/example/golang-microservices/auth-service/proto"
	grpcadapter "github.com/example/golang-microservices/order-service/internal/adapter/grpc"
	repo "github.com/example/golang-microservices/order-service/internal/adapter/repository"
	"github.com/example/golang-microservices/order-service/internal/usecase"
	pb "github.com/example/golang-microservices/order-service/proto"
	"github.com/example/golang-microservices/pkg/config"
	"github.com/example/golang-microservices/pkg/grpcclient"
	pkglogger "github.com/example/golang-microservices/pkg/logger"
	"github.com/example/golang-microservices/pkg/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cfg := config.Load()
	log := pkglogger.New("order-service")

	db, err := sql.Open("pgx", cfg.DBDSN)
	if err != nil {
		log.Error("connect db", "err", err)
		os.Exit(1)
	}
	orderRepo, err := repo.NewPostgresOrderRepository(db)
	if err != nil {
		log.Error("init repo", "err", err)
		os.Exit(1)
	}

	productConn, err := grpcclient.Dial(context.Background(), cfg.ProductServiceAddr)
	if err != nil {
		log.Error("dial product", "err", err)
		os.Exit(1)
	}
	defer productConn.Close()
	paymentConn, err := grpcclient.Dial(context.Background(), cfg.PaymentServiceAddr)
	if err != nil {
		log.Error("dial payment", "err", err)
		os.Exit(1)
	}
	defer paymentConn.Close()

	productClient := repo.NewGRPCProductClient(productConn)
	paymentClient := repo.NewGRPCPaymentClient(paymentConn)
	uc := usecase.NewOrderUsecase(orderRepo, productClient, paymentClient)
	handler := grpcadapter.NewOrderHandler(uc)

	authConn, err := grpcclient.Dial(context.Background(), cfg.AuthServiceAddr)
	if err != nil {
		log.Error("dial auth", "err", err)
		os.Exit(1)
	}
	defer authConn.Close()
	authClient := authpb.NewAuthServiceClient(authConn)
	validator := func(ctx context.Context, token string) (string, string, error) {
		resp, err := authClient.ValidateToken(ctx, &authpb.ValidateTokenRequest{AccessToken: token})
		if err != nil {
			return "", "", err
		}
		if !resp.Valid {
			return "", "", status.Error(codes.Unauthenticated, "invalid token")
		}
		return resp.UserId, resp.Role, nil
	}

	server := grpc.NewServer(grpc.ChainUnaryInterceptor(middleware.UnaryLogging(log), middleware.UnaryAuth(validator)))
	pb.RegisterOrderServiceServer(server, handler)

	lis, err := net.Listen("tcp", cfg.GRPCPort)
	if err != nil {
		log.Error("failed to listen", "err", err)
		os.Exit(1)
	}

	go func() {
		if err := server.Serve(lis); err != nil {
			log.Error("gRPC serve error", "err", err)
		}
	}()

	log.Info("order service started", "port", cfg.GRPCPort)
	waitForShutdown(server, log)
}

func waitForShutdown(server *grpc.Server, log *slog.Logger) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go func() {
		<-shutdownCtx.Done()
		if shutdownCtx.Err() == context.DeadlineExceeded {
			log.Warn("forcing shutdown after timeout")
			server.Stop()
		}
	}()
	server.GracefulStop()
	log.Info("server stopped")
}
