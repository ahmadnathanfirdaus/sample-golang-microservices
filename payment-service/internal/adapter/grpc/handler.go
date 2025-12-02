package grpcadapter

import (
	"context"

	"github.com/example/golang-microservices/payment-service/internal/domain"
	"github.com/example/golang-microservices/payment-service/internal/usecase"
	pb "github.com/example/golang-microservices/payment-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PaymentHandler struct {
	pb.UnimplementedPaymentServiceServer
	uc *usecase.PaymentUsecase
}

func NewPaymentHandler(uc *usecase.PaymentUsecase) *PaymentHandler {
	return &PaymentHandler{uc: uc}
}

func (h *PaymentHandler) InitPayment(ctx context.Context, req *pb.InitPaymentRequest) (*pb.InitPaymentResponse, error) {
	p, err := h.uc.InitPayment(ctx, req.OrderId, req.Amount)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "init failed: %v", err)
	}
	return &pb.InitPaymentResponse{Payment: toProto(p)}, nil
}

func (h *PaymentHandler) GetPaymentStatus(ctx context.Context, req *pb.GetPaymentStatusRequest) (*pb.GetPaymentStatusResponse, error) {
	p, err := h.uc.GetPaymentStatus(ctx, req.PaymentId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "not found: %v", err)
	}
	return &pb.GetPaymentStatusResponse{Payment: toProto(p)}, nil
}

func (h *PaymentHandler) UpdatePaymentStatus(ctx context.Context, req *pb.UpdatePaymentStatusRequest) (*pb.UpdatePaymentStatusResponse, error) {
	p, err := h.uc.UpdatePaymentStatus(ctx, req.PaymentId, domain.PaymentStatus(req.Status))
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "update failed: %v", err)
	}
	return &pb.UpdatePaymentStatusResponse{Payment: toProto(p)}, nil
}

func toProto(p *domain.Payment) *pb.Payment {
	if p == nil {
		return nil
	}
	return &pb.Payment{Id: p.ID, OrderId: p.OrderID, Status: string(p.Status), Amount: p.Amount}
}
