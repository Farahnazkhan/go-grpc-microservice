package handler

import (
	"context"
	"log"

	"github.com/farahnazkhan/go-grpc-microservice/internal/service"
	pb "github.com/farahnazkhan/go-grpc-microservice/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	ErrInvalidUserID  = "invalid user ID"
	ErrUserNotFound   = "user not found"
	ErrNameRequired   = "name is required"
	ErrEmailRequired  = "email is required"
	ErrInternalServer = "internal server error"
)

// UserHandler implements the gRPC UserService interface
type UserHandler struct {
	pb.UnimplementedUserServiceServer
	userService *service.UserService
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// CreateUser creates a new user
func (h *UserHandler) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	log.Printf("CreateUser request: name=%s, email=%s", req.Name, req.Email)

	// Validate request
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, ErrNameRequired)
	}
	if req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, ErrEmailRequired)
	}

	// Create user
	user, err := h.userService.CreateUser(ctx, req.Name, req.Email)
	if err != nil {
		log.Printf("Failed to create user: %v", err)
		return nil, status.Error(codes.Internal, "failed to create user")
	}

	// Convert to protobuf
	pbUser := &pb.User{
		Id:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Unix(),
		UpdatedAt: user.UpdatedAt.Unix(),
	}

	return &pb.CreateUserResponse{User: pbUser}, nil
}

// GetUser retrieves a user by ID
func (h *UserHandler) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	log.Printf("GetUser request: id=%d", req.Id)

	if req.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, ErrInvalidUserID)
	}

	user, err := h.userService.GetUser(ctx, req.Id)
	if err != nil {
		log.Printf("Failed to get user: %v", err)
		if err.Error() == ErrUserNotFound {
			return nil, status.Error(codes.NotFound, ErrUserNotFound)
		}
		return nil, status.Error(codes.Internal, "failed to get user")
	}

	pbUser := &pb.User{
		Id:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Unix(),
		UpdatedAt: user.UpdatedAt.Unix(),
	}

	return &pb.GetUserResponse{User: pbUser}, nil
}

// ListUsers retrieves users with pagination
func (h *UserHandler) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	log.Printf("ListUsers request: page=%d, page_size=%d", req.Page, req.PageSize)

	users, totalCount, err := h.userService.ListUsers(ctx, req.Page, req.PageSize)
	if err != nil {
		log.Printf("Failed to list users: %v", err)
		return nil, status.Error(codes.Internal, "failed to list users")
	}

	// Convert to protobuf
	var pbUsers []*pb.User
	for _, user := range users {
		pbUser := &pb.User{
			Id:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Unix(),
			UpdatedAt: user.UpdatedAt.Unix(),
		}
		pbUsers = append(pbUsers, pbUser)
	}

	return &pb.ListUsersResponse{
		Users:      pbUsers,
		TotalCount: totalCount,
		Page:       req.Page,
		PageSize:   req.PageSize,
	}, nil
}

// UpdateUser updates an existing user
func (h *UserHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	log.Printf("UpdateUser request: id=%d, name=%s, email=%s", req.Id, req.Name, req.Email)

	if req.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, ErrInvalidUserID)
	}
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, ErrNameRequired)
	}
	if req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, ErrEmailRequired)
	}

	user, err := h.userService.UpdateUser(ctx, req.Id, req.Name, req.Email)
	if err != nil {
		log.Printf("Failed to update user: %v", err)
		if err.Error() == ErrUserNotFound {
			return nil, status.Error(codes.NotFound, ErrUserNotFound)
		}
		return nil, status.Error(codes.Internal, "failed to update user")
	}

	pbUser := &pb.User{
		Id:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Unix(),
		UpdatedAt: user.UpdatedAt.Unix(),
	}

	return &pb.UpdateUserResponse{User: pbUser}, nil
}

// DeleteUser deletes a user by ID
func (h *UserHandler) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	log.Printf("DeleteUser request: id=%d", req.Id)

	if req.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, ErrInvalidUserID)
	}

	err := h.userService.DeleteUser(ctx, req.Id)
	if err != nil {
		log.Printf("Failed to delete user: %v", err)
		if err.Error() == ErrUserNotFound {
			return nil, status.Error(codes.NotFound, ErrUserNotFound)
		}
		return nil, status.Error(codes.Internal, "failed to delete user")
	}

	return &pb.DeleteUserResponse{Success: true}, nil
}

// HealthCheck implements health check
func (h *UserHandler) HealthCheck(ctx context.Context, req *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
	return &pb.HealthCheckResponse{
		Status:  "healthy",
		Version: "1.0.0",
	}, nil
}
