package grpcadapter

import (
	"context"

	"github.com/example/golang-microservices/user-service/internal/domain"
	"github.com/example/golang-microservices/user-service/internal/usecase"
	pb "github.com/example/golang-microservices/user-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserHandler struct {
	pb.UnimplementedUserServiceServer
	uc *usecase.UserUsecase
}

func NewUserHandler(uc *usecase.UserUsecase) *UserHandler {
	return &UserHandler{uc: uc}
}

func (h *UserHandler) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	u, err := h.uc.GetUser(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found: %v", err)
	}
	return &pb.GetUserResponse{User: toProto(u)}, nil
}

func (h *UserHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	u := &domain.User{ID: req.UserId, Name: req.Name, AvatarURL: req.AvatarUrl}
	updated, err := h.uc.UpdateUser(ctx, u)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "update failed: %v", err)
	}
	return &pb.UpdateUserResponse{User: toProto(updated)}, nil
}

func (h *UserHandler) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	users, err := h.uc.ListUsers(ctx, req.Page, req.PageSize)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list failed: %v", err)
	}
	resp := &pb.ListUsersResponse{Users: make([]*pb.User, 0, len(users))}
	for i := range users {
		resp.Users = append(resp.Users, toProto(&users[i]))
	}
	return resp, nil
}

func toProto(u *domain.User) *pb.User {
	if u == nil {
		return nil
	}
	return &pb.User{Id: u.ID, Email: u.Email, Name: u.Name, AvatarUrl: u.AvatarURL, Role: u.Role}
}
