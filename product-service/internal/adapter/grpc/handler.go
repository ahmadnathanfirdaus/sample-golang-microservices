package grpcadapter

import (
	"context"

	"github.com/example/golang-microservices/product-service/internal/domain"
	"github.com/example/golang-microservices/product-service/internal/usecase"
	pb "github.com/example/golang-microservices/product-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ProductHandler struct {
	pb.UnimplementedProductServiceServer
	uc *usecase.ProductUsecase
}

func NewProductHandler(uc *usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{uc: uc}
}

func (h *ProductHandler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductResponse, error) {
	p := &domain.Product{Name: req.Name, Category: req.Category, Price: req.Price, Stock: req.Stock}
	prod, err := h.uc.CreateProduct(ctx, p)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "create failed: %v", err)
	}
	return &pb.CreateProductResponse{Product: toProto(prod)}, nil
}

func (h *ProductHandler) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductResponse, error) {
	prod, err := h.uc.GetProduct(ctx, req.ProductId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "not found: %v", err)
	}
	return &pb.GetProductResponse{Product: toProto(prod)}, nil
}

func (h *ProductHandler) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	products, err := h.uc.ListProducts(ctx, req.Page, req.PageSize)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list failed: %v", err)
	}
	resp := &pb.ListProductsResponse{Products: make([]*pb.Product, 0, len(products))}
	for i := range products {
		resp.Products = append(resp.Products, toProto(&products[i]))
	}
	return resp, nil
}

func (h *ProductHandler) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.UpdateProductResponse, error) {
	p := &domain.Product{ID: req.ProductId, Name: req.Name, Category: req.Category, Price: req.Price, Stock: req.Stock}
	prod, err := h.uc.UpdateProduct(ctx, p)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "update failed: %v", err)
	}
	return &pb.UpdateProductResponse{Product: toProto(prod)}, nil
}

func (h *ProductHandler) DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.DeleteProductResponse, error) {
	if err := h.uc.DeleteProduct(ctx, req.ProductId); err != nil {
		return nil, status.Errorf(codes.Internal, "delete failed: %v", err)
	}
	return &pb.DeleteProductResponse{Success: true}, nil
}

func toProto(p *domain.Product) *pb.Product {
	if p == nil {
		return nil
	}
	return &pb.Product{Id: p.ID, Name: p.Name, Category: p.Category, Price: p.Price, Stock: p.Stock}
}
