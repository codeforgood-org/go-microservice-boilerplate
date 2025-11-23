package service

import (
	"context"
	"testing"

	"github.com/codeforgood-org/go-microservice-boilerplate/internal/domain/models"
	"go.uber.org/zap"
)

// BenchmarkCreateUser benchmarks user creation
func BenchmarkCreateUser(b *testing.B) {
	logger, _ := zap.NewDevelopment()
	repo := NewMockUserRepository()
	service := NewUserService(repo, logger)

	ctx := context.Background()
	req := &models.CreateUserRequest{
		Email:    "bench@example.com",
		Username: "benchuser",
		FullName: "Bench User",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.CreateUser(ctx, req)
	}
}

// BenchmarkGetUserByID benchmarks getting user by ID
func BenchmarkGetUserByID(b *testing.B) {
	logger, _ := zap.NewDevelopment()
	repo := NewMockUserRepository()
	service := NewUserService(repo, logger)

	ctx := context.Background()

	// Create a test user first
	req := &models.CreateUserRequest{
		Email:    "bench@example.com",
		Username: "benchuser",
		FullName: "Bench User",
	}
	user, _ := service.CreateUser(ctx, req)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.GetUserByID(ctx, user.ID)
	}
}

// BenchmarkListUsers benchmarks listing users
func BenchmarkListUsers(b *testing.B) {
	logger, _ := zap.NewDevelopment()
	repo := NewMockUserRepository()
	service := NewUserService(repo, logger)

	ctx := context.Background()

	// Create some test users
	for i := 0; i < 100; i++ {
		req := &models.CreateUserRequest{
			Email:    "bench@example.com",
			Username: "benchuser",
			FullName: "Bench User",
		}
		_, _ = service.CreateUser(ctx, req)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.ListUsers(ctx, 10, 0)
	}
}
