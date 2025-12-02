package config

import (
	"os"
	"time"
)

type Config struct {
	GRPCPort            string
	AuthServiceAddr     string
	ProductServiceAddr  string
	PaymentServiceAddr  string
	DBDSN               string
	JWTSecret           string
	AccessTokenTTL      time.Duration
	RefreshTokenTTL     time.Duration
}

func Load() Config {
	return Config{
		GRPCPort:           getEnv("GRPC_PORT", ":50051"),
		AuthServiceAddr:    getEnv("AUTH_SERVICE_ADDR", "localhost:50051"),
		ProductServiceAddr: getEnv("PRODUCT_SERVICE_ADDR", "localhost:50052"),
		PaymentServiceAddr: getEnv("PAYMENT_SERVICE_ADDR", "localhost:50053"),
		DBDSN:              getEnv("DB_DSN", "postgres://postgres@host.docker.internal:5432/postgres?sslmode=disable"),
		JWTSecret:          getEnv("JWT_SECRET", "change-me"),
		AccessTokenTTL:     getDuration("ACCESS_TOKEN_TTL", time.Hour),
		RefreshTokenTTL:    getDuration("REFRESH_TOKEN_TTL", 24*time.Hour),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
