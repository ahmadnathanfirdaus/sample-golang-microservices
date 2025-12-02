package config

import "os"

type Config struct {
	HTTPPort            string
	AuthServiceAddr     string
	ProductServiceAddr  string
	OrderServiceAddr    string
	PaymentServiceAddr  string
}

func Load() Config {
	return Config{
		HTTPPort:           getEnv("HTTP_PORT", ":8080"),
		AuthServiceAddr:    getEnv("AUTH_SERVICE_ADDR", "auth-service:50051"),
		ProductServiceAddr: getEnv("PRODUCT_SERVICE_ADDR", "product-service:50053"),
		OrderServiceAddr:   getEnv("ORDER_SERVICE_ADDR", "order-service:50055"),
		PaymentServiceAddr: getEnv("PAYMENT_SERVICE_ADDR", "payment-service:50054"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
