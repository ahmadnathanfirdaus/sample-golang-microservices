package handler

import (
	"context"
	"encoding/json"
	"net/http"

	authpb "github.com/example/golang-microservices/auth-service/proto"
	orderpb "github.com/example/golang-microservices/order-service/proto"
	paymentpb "github.com/example/golang-microservices/payment-service/proto"
	productpb "github.com/example/golang-microservices/product-service/proto"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type Server struct {
	auth    authpb.AuthServiceClient
	product productpb.ProductServiceClient
	order   orderpb.OrderServiceClient
	payment paymentpb.PaymentServiceClient
}

type HTTPServer struct {
	mux *chi.Mux
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func NewServer(authAddr, productAddr, orderAddr, paymentAddr string) (*HTTPServer, error) {
	dial := func(addr string) (*grpc.ClientConn, error) {
		return grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}

	authConn, err := dial(authAddr)
	if err != nil {
		return nil, err
	}
	productConn, err := dial(productAddr)
	if err != nil {
		return nil, err
	}
	orderConn, err := dial(orderAddr)
	if err != nil {
		return nil, err
	}
	paymentConn, err := dial(paymentAddr)
	if err != nil {
		return nil, err
	}

	s := &Server{
		auth:    authpb.NewAuthServiceClient(authConn),
		product: productpb.NewProductServiceClient(productConn),
		order:   orderpb.NewOrderServiceClient(orderConn),
		payment: paymentpb.NewPaymentServiceClient(paymentConn),
	}

	mux := chi.NewRouter()
	mux.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	}))
	mux.Post("/auth/register", s.handleRegister)
	mux.Post("/auth/login", s.handleLogin)
	mux.Get("/auth/validate", s.handleValidate)

	mux.Post("/products", s.handleCreateProduct)
	mux.Get("/products", s.handleListProducts)

	mux.Post("/orders", s.handleCreateOrder)

	mux.Get("/payments/{id}", s.handleGetPayment)

	return &HTTPServer{mux: mux}, nil
}

func (h *HTTPServer) Handler() http.Handler { return h.mux }

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	resp, err := s.auth.Register(r.Context(), &authpb.RegisterRequest{Email: req.Email, Password: req.Password, Role: req.Role})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	resp, err := s.auth.Login(r.Context(), &authpb.LoginRequest{Email: req.Email, Password: req.Password})
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleValidate(w http.ResponseWriter, r *http.Request) {
	token := bearer(r.Header.Get("Authorization"))
	resp, err := s.auth.ValidateToken(r.Context(), &authpb.ValidateTokenRequest{AccessToken: token})
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleCreateProduct(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Category string `json:"category"`
		Price    int64  `json:"price"`
		Stock    int64  `json:"stock"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	ctx := attachAuth(r)
	resp, err := s.product.CreateProduct(ctx, &productpb.CreateProductRequest{Name: req.Name, Category: req.Category, Price: req.Price, Stock: req.Stock})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp.Product)
}

func (s *Server) handleListProducts(w http.ResponseWriter, r *http.Request) {
	ctx := attachAuth(r)
	resp, err := s.product.ListProducts(ctx, &productpb.ListProductsRequest{Page: 1, PageSize: 50})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp.Products)
}

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID string `json:"user_id"`
		Items []struct {
			ProductID string `json:"product_id"`
			Quantity  int32  `json:"quantity"`
		} `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	items := make([]*orderpb.OrderItem, len(req.Items))
	for i, it := range req.Items {
		items[i] = &orderpb.OrderItem{ProductId: it.ProductID, Quantity: it.Quantity}
	}
	ctx := attachAuth(r)
	resp, err := s.order.CreateOrder(ctx, &orderpb.CreateOrderRequest{UserId: req.UserID, Items: items})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleGetPayment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	ctx := attachAuth(r)
	resp, err := s.payment.GetPaymentStatus(ctx, &paymentpb.GetPaymentStatusRequest{PaymentId: id})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp.Payment)
}

func bearer(header string) string {
	if len(header) >= 7 && (header[:7] == "Bearer " || header[:7] == "bearer ") {
		return header[7:]
	}
	return header
}

func attachAuth(r *http.Request) context.Context {
	ctx := r.Context()
	header := r.Header.Get("Authorization")
	if header == "" {
		return ctx
	}
	return metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", header))
}
