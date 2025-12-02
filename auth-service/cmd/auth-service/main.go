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

	grpcadapter "github.com/example/golang-microservices/auth-service/internal/adapter/grpc"
	repo "github.com/example/golang-microservices/auth-service/internal/adapter/repository"
	"github.com/example/golang-microservices/auth-service/internal/usecase"
	pb "github.com/example/golang-microservices/auth-service/proto"
	"github.com/example/golang-microservices/pkg/config"
	"github.com/example/golang-microservices/pkg/jwt"
	pkglogger "github.com/example/golang-microservices/pkg/logger"
	"github.com/example/golang-microservices/pkg/middleware"
	"google.golang.org/grpc"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cfg := config.Load()
	log := pkglogger.New("auth-service")

	db, err := sql.Open("pgx", cfg.DBDSN)
	if err != nil {
		log.Error("connect db", "err", err)
		os.Exit(1)
	}
	userRepo, err := repo.NewPostgresUserRepository(db)
	if err != nil {
		log.Error("init repo", "err", err)
		os.Exit(1)
	}
	hasher := repo.SHAHasher{}
	tokens := jwt.NewManager(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	uc := usecase.NewAuthUsecase(userRepo, hasher, tokens)
	handler := grpcadapter.NewAuthHandler(uc)

	server := grpc.NewServer(grpc.ChainUnaryInterceptor(middleware.UnaryLogging(log)))
	pb.RegisterAuthServiceServer(server, handler)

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

	log.Info("auth service started", "port", cfg.GRPCPort)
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
