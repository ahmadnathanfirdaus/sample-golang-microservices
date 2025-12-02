package main

import (
	"log"
	"net/http"

	"github.com/example/golang-microservices/gateway/internal/config"
	"github.com/example/golang-microservices/gateway/internal/handler"
)

func main() {
	cfg := config.Load()
	server, err := handler.NewServer(cfg.AuthServiceAddr, cfg.ProductServiceAddr, cfg.OrderServiceAddr, cfg.PaymentServiceAddr)
	if err != nil {
		log.Fatalf("failed to init gateway: %v", err)
	}
	log.Printf("gateway listening on %s", cfg.HTTPPort)
	if err := http.ListenAndServe(cfg.HTTPPort, server.Handler()); err != nil {
		log.Fatalf("http server error: %v", err)
	}
}
