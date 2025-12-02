package grpcadapter

import (
	"context"

	"github.com/example/golang-microservices/order-service/internal/domain"
	"github.com/example/golang-microservices/order-service/internal/usecase"
	pb "github.com/example/golang-microservices/order-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrderHandler struct {
	pb.UnimplementedOrderServiceServer
	uc *usecase.OrderUsecase
}

func NewOrderHandler(uc *usecase.OrderUsecase) *OrderHandler {
	return &OrderHandler{uc: uc}
}

func (h *OrderHandler) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	items := make([]domain.OrderItem, len(req.Items))
	for i, it := range req.Items {
		items[i] = domain.OrderItem{ProductID: it.ProductId, Quantity: it.Quantity}
	}

	order, paymentID, err := h.uc.CreateOrder(ctx, req.UserId, items)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create failed: %v", err)
	}

	return &pb.CreateOrderResponse{Order: toProto(order), PaymentId: paymentID}, nil
}

func (h *OrderHandler) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.GetOrderResponse, error) {
	order, err := h.uc.GetOrder(ctx, req.OrderId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "not found: %v", err)
	}
	return &pb.GetOrderResponse{Order: toProto(order)}, nil
}

func (h *OrderHandler) ListOrders(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	orders, err := h.uc.ListOrders(ctx, req.UserId, req.Page, req.PageSize)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list failed: %v", err)
	}
	resp := &pb.ListOrdersResponse{Orders: make([]*pb.Order, 0, len(orders))}
	for i := range orders {
		resp.Orders = append(resp.Orders, toProto(&orders[i]))
	}
	return resp, nil
}

func (h *OrderHandler) UpdateOrderStatus(ctx context.Context, req *pb.UpdateOrderStatusRequest) (*pb.UpdateOrderStatusResponse, error) {
	order, err := h.uc.UpdateOrderStatus(ctx, req.OrderId, domain.OrderStatus(req.Status))
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "update status failed: %v", err)
	}
	return &pb.UpdateOrderStatusResponse{Order: toProto(order)}, nil
}

func toProto(o *domain.Order) *pb.Order {
	if o == nil {
		return nil
	}
	items := make([]*pb.OrderItem, len(o.Items))
	for i := range o.Items {
		items[i] = &pb.OrderItem{ProductId: o.Items[i].ProductID, Quantity: o.Items[i].Quantity, Price: o.Items[i].Price}
	}
	return &pb.Order{Id: o.ID, UserId: o.UserID, Items: items, Subtotal: o.Subtotal, Status: string(o.Status)}
}
