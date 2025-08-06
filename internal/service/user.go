package service

import (
	"context"
	"fmt"
	"log"

	"github.com/farahnazkhan/go-grpc-microservice/internal/repository"
	"github.com/farahnazkhan/go-grpc-microservice/pkg/database"
	"github.com/farahnazkhan/go-grpc-microservice/pkg/metrics"
	"github.com/prometheus/client_golang/prometheus"
)

// UserService provides user business logic
type UserService struct {
	userRepo *repository.UserRepository
}

// NewUserService creates a new user service
func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(ctx context.Context, name, email string) (*database.User, error) {
	timer := prometheus.NewTimer(metrics.RequestDuration.WithLabelValues("CreateUser"))
	defer timer.ObserveDuration()

	// Validate input
	if name == "" {
		metrics.RequestsTotal.WithLabelValues("CreateUser", "error").Inc()
		return nil, fmt.Errorf("name is required")
	}
	if email == "" {
		metrics.RequestsTotal.WithLabelValues("CreateUser", "error").Inc()
		return nil, fmt.Errorf("email is required")
	}

	user, err := s.userRepo.Create(name, email)
	if err != nil {
		log.Printf("Error creating user: %v", err)
		metrics.RequestsTotal.WithLabelValues("CreateUser", "error").Inc()
		return nil, err
	}

	metrics.RequestsTotal.WithLabelValues("CreateUser", "success").Inc()
	return user, nil
}

// GetUser retrieves a user by ID
func (s *UserService) GetUser(ctx context.Context, id int64) (*database.User, error) {
	timer := prometheus.NewTimer(metrics.RequestDuration.WithLabelValues("GetUser"))
	defer timer.ObserveDuration()

	if id <= 0 {
		metrics.RequestsTotal.WithLabelValues("GetUser", "error").Inc()
		return nil, fmt.Errorf("invalid user ID")
	}

	user, err := s.userRepo.GetByID(id)
	if err != nil {
		log.Printf("Error getting user %d: %v", id, err)
		metrics.RequestsTotal.WithLabelValues("GetUser", "error").Inc()
		return nil, err
	}

	metrics.RequestsTotal.WithLabelValues("GetUser", "success").Inc()
	return user, nil
}

// ListUsers retrieves users with pagination
func (s *UserService) ListUsers(ctx context.Context, page, pageSize int32) ([]*database.User, int32, error) {
	timer := prometheus.NewTimer(metrics.RequestDuration.WithLabelValues("ListUsers"))
	defer timer.ObserveDuration()

	// Set default values
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100 // Limit page size
	}

	users, totalCount, err := s.userRepo.List(page, pageSize)
	if err != nil {
		log.Printf("Error listing users: %v", err)
		metrics.RequestsTotal.WithLabelValues("ListUsers", "error").Inc()
		return nil, 0, err
	}

	metrics.RequestsTotal.WithLabelValues("ListUsers", "success").Inc()
	return users, totalCount, nil
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(ctx context.Context, id int64, name, email string) (*database.User, error) {
	timer := prometheus.NewTimer(metrics.RequestDuration.WithLabelValues("UpdateUser"))
	defer timer.ObserveDuration()

	if id <= 0 {
		metrics.RequestsTotal.WithLabelValues("UpdateUser", "error").Inc()
		return nil, fmt.Errorf("invalid user ID")
	}
	if name == "" {
		metrics.RequestsTotal.WithLabelValues("UpdateUser", "error").Inc()
		return nil, fmt.Errorf("name is required")
	}
	if email == "" {
		metrics.RequestsTotal.WithLabelValues("UpdateUser", "error").Inc()
		return nil, fmt.Errorf("email is required")
	}

	user, err := s.userRepo.Update(id, name, email)
	if err != nil {
		log.Printf("Error updating user %d: %v", id, err)
		metrics.RequestsTotal.WithLabelValues("UpdateUser", "error").Inc()
		return nil, err
	}

	metrics.RequestsTotal.WithLabelValues("UpdateUser", "success").Inc()
	return user, nil
}

// DeleteUser deletes a user by ID
func (s *UserService) DeleteUser(ctx context.Context, id int64) error {
	timer := prometheus.NewTimer(metrics.RequestDuration.WithLabelValues("DeleteUser"))
	defer timer.ObserveDuration()

	if id <= 0 {
		metrics.RequestsTotal.WithLabelValues("DeleteUser", "error").Inc()
		return fmt.Errorf("invalid user ID")
	}

	err := s.userRepo.Delete(id)
	if err != nil {
		log.Printf("Error deleting user %d: %v", id, err)
		metrics.RequestsTotal.WithLabelValues("DeleteUser", "error").Inc()
		return err
	}

	metrics.RequestsTotal.WithLabelValues("DeleteUser", "success").Inc()
	return nil
}
