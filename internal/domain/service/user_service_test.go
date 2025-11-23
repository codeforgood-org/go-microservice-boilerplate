package service

import (
	"context"
	"testing"
	"time"

	"github.com/codeforgood-org/go-microservice-boilerplate/internal/domain/models"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// MockUserRepository is a mock implementation of UserRepository for testing
type MockUserRepository struct {
	users map[uuid.UUID]*models.User
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[uuid.UUID]*models.User),
	}
}

func (m *MockUserRepository) Create(ctx context.Context, user *models.User) error {
	m.users[user.ID] = user
	return nil
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, nil
	}
	return user, nil
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, nil
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	for _, user := range m.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, nil
}

func (m *MockUserRepository) List(ctx context.Context, limit, offset int) ([]*models.User, error) {
	var users []*models.User
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

func (m *MockUserRepository) Update(ctx context.Context, user *models.User) error {
	m.users[user.ID] = user
	return nil
}

func (m *MockUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	delete(m.users, id)
	return nil
}

func TestCreateUser(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	repo := NewMockUserRepository()
	service := NewUserService(repo, logger)

	ctx := context.Background()
	req := &models.CreateUserRequest{
		Email:    "test@example.com",
		Username: "testuser",
		FullName: "Test User",
	}

	user, err := service.CreateUser(ctx, req)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	if user.Email != req.Email {
		t.Errorf("Expected email %s, got %s", req.Email, user.Email)
	}

	if user.Username != req.Username {
		t.Errorf("Expected username %s, got %s", req.Username, user.Username)
	}

	if user.FullName != req.FullName {
		t.Errorf("Expected full name %s, got %s", req.FullName, user.FullName)
	}
}

func TestGetUserByID(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	repo := NewMockUserRepository()
	service := NewUserService(repo, logger)

	ctx := context.Background()
	testUser := &models.User{
		ID:        uuid.New(),
		Email:     "test@example.com",
		Username:  "testuser",
		FullName:  "Test User",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	repo.Create(ctx, testUser)

	user, err := service.GetUserByID(ctx, testUser.ID)
	if err != nil {
		t.Fatalf("GetUserByID failed: %v", err)
	}

	if user.ID != testUser.ID {
		t.Errorf("Expected user ID %s, got %s", testUser.ID, user.ID)
	}
}

func TestUpdateUser(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	repo := NewMockUserRepository()
	service := NewUserService(repo, logger)

	ctx := context.Background()
	testUser := &models.User{
		ID:        uuid.New(),
		Email:     "test@example.com",
		Username:  "testuser",
		FullName:  "Test User",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	repo.Create(ctx, testUser)

	updateReq := &models.UpdateUserRequest{
		Email:    "newemail@example.com",
		FullName: "Updated Name",
	}

	updatedUser, err := service.UpdateUser(ctx, testUser.ID, updateReq)
	if err != nil {
		t.Fatalf("UpdateUser failed: %v", err)
	}

	if updatedUser.Email != updateReq.Email {
		t.Errorf("Expected email %s, got %s", updateReq.Email, updatedUser.Email)
	}

	if updatedUser.FullName != updateReq.FullName {
		t.Errorf("Expected full name %s, got %s", updateReq.FullName, updatedUser.FullName)
	}
}

func TestDeleteUser(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	repo := NewMockUserRepository()
	service := NewUserService(repo, logger)

	ctx := context.Background()
	testUser := &models.User{
		ID:        uuid.New(),
		Email:     "test@example.com",
		Username:  "testuser",
		FullName:  "Test User",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	repo.Create(ctx, testUser)

	err := service.DeleteUser(ctx, testUser.ID)
	if err != nil {
		t.Fatalf("DeleteUser failed: %v", err)
	}

	// Verify user is deleted
	user, _ := repo.GetByID(ctx, testUser.ID)
	if user != nil {
		t.Error("User should be deleted")
	}
}
