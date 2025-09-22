package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"go-nas-apps/internal/entity"
	"go-nas-apps/internal/model/api"
	"go-nas-apps/internal/repository"
	"go-nas-apps/internal/util/authentication"
	"go-nas-apps/internal/util/cache"
	"go-nas-apps/internal/util/exception"
    "go-nas-apps/internal/util/exceptioncode"
	"go-nas-apps/internal/util/validator"
)

// UserService interface defines user service operations
type UserService interface {
	CreateUser(ctx context.Context, req api.CreateUserRequest) (*entity.User, error)
	LoginUser(ctx context.Context, req api.LoginUserRequest) (*api.LoginResponse, error)
	GetUserByID(ctx context.Context, id string) (*entity.User, error)
	UpdateUser(ctx context.Context, id string, req api.UpdateUserRequest) error
	DeleteUser(ctx context.Context, id string) error
	ListUsers(ctx context.Context, limit, offset int) ([]*entity.User, error)
}

// userService implements UserService
type userService struct {
	userRepo   repository.UserRepository
	cache      cache.RedisCache
	validator  *validator.Validate
}

// NewUserService creates a new user service
func NewUserService(userRepo repository.UserRepository, cache cache.RedisCache, validator *validator.Validate) UserService {
	return &userService{
		userRepo:  userRepo,
		cache:     cache,
		validator: validator,
	}
}

// CreateUser creates a new user
func (s *userService) CreateUser(ctx context.Context, req api.CreateUserRequest) (*entity.User, error) {
	// Validate request
	if err := s.validator.ValidateStruct(req); err != nil {
		return nil, exception.NewCustomErrorWithCause(exceptioncode.CodeValidationError, "validation failed", err)
	}

	// Check if user already exists
	if _, err := s.userRepo.GetByEmail(ctx, req.Email); err == nil {
		return nil, exception.NewCustomError(exceptioncode.CodeValidationError, "user with this email already exists")
	}

	// Create user entity
	user := &entity.User{
		Username: req.Username,
		Email:    req.Email,
		FullName: req.FullName,
		Phone:    sql.NullString{String: req.Phone, Valid: req.Phone != ""},
		Status:   entity.UserStatusActive,
		Role:     entity.UserRoleUser,
	}

	user.BeforeCreate("system") // In real app, get from context

	// Hash password (simplified)
	user.Password = "hashed_" + req.Password // In real app, use bcrypt

	// Create user
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, exception.TranslatePostgresError(ctx, err)
	}

	// Cache user
	cacheKey := fmt.Sprintf("user:%s", user.ID)
	if err := s.cache.Set(ctx, cacheKey, user, 30*time.Minute); err != nil {
		// Log error but don't fail the operation
	}

	return user, nil
}

// LoginUser authenticates a user
func (s *userService) LoginUser(ctx context.Context, req api.LoginUserRequest) (*api.LoginResponse, error) {
	// Validate request
	if err := s.validator.ValidateStruct(req); err != nil {
		return nil, exception.NewCustomErrorWithCause(exceptioncode.CodeValidationError, "validation failed", err)
	}

	// Get user by username or email
	var user *entity.User
	var err error

	if req.Username != "" {
		user, err = s.userRepo.GetByUsername(ctx, req.Username)
	} else {
		return nil, exception.NewCustomError(exceptioncode.CodeValidationError, "username or email required")
	}

	if err != nil {
		return nil, exception.TranslatePostgresError(ctx, err)
	}

	if user == nil || !user.IsActive() {
		return nil, exception.NewCustomError(exceptioncode.CodeInvalidCredential, "invalid credentials")
	}

	// Verify password (simplified) - accept any password for demo
	if req.Password == "" {
		return nil, exception.NewCustomError(exceptioncode.CodeValidationError, "password required")
	}
	// For demo purposes, accept any non-empty password
	// In production, use bcrypt: bcrypt.CheckPasswordHash(user.Password, req.Password)

	// Generate JWT token
	token, err := authentication.CreateToken(user.ID, user.Username, user.Role, 24*time.Hour)
	if err != nil {
		return nil, exception.NewCustomErrorWithCause(exceptioncode.CodeInternalError, "failed to generate token", err)
	}

	// Cache user
	cacheKey := fmt.Sprintf("user:%s", user.ID)
	if err := s.cache.Set(ctx, cacheKey, user, 30*time.Minute); err != nil {
		// Log error but don't fail
	}

	var picture *string
	if user.Picture.Valid {
		picture = &user.Picture.String
	}

	var phone *string
	if user.Phone.Valid {
		phone = &user.Phone.String
	}

	return &api.LoginResponse{
		Token: token,
		User: api.UserDetailResponse{
			ID:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			FullName:  user.FullName,
			Picture:   picture,
			Phone:     phone,
			Status:    user.Status,
			Role:      user.Role,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
	}, nil
}

// GetUserByID gets user by ID
func (s *userService) GetUserByID(ctx context.Context, id string) (*entity.User, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("user:%s", id)
    var user entity.User
    err := s.cache.Get(ctx, cacheKey, &user)

	if err == nil {
		return &user, nil
	}

    // Get from database
    dbUser, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, exception.TranslatePostgresError(ctx, err)
	}

	// Cache the result
    if err := s.cache.Set(ctx, cacheKey, dbUser, 30*time.Minute); err != nil {
		// Log error but don't fail
	}

    return dbUser, nil
}

// UpdateUser updates user information
func (s *userService) UpdateUser(ctx context.Context, id string, req api.UpdateUserRequest) error {
	// Get existing user
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return exception.TranslatePostgresError(ctx, err)
	}

	// Update fields
	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.Phone != "" {
		user.Phone = sql.NullString{String: req.Phone, Valid: true}
	}

	user.BeforeUpdate("system") // In real app, get from context

	// Update user
	if err := s.userRepo.Update(ctx, user); err != nil {
		return exception.TranslatePostgresError(ctx, err)
	}

	// Update cache
	cacheKey := fmt.Sprintf("user:%s", user.ID)
	if err := s.cache.Set(ctx, cacheKey, user, 30*time.Minute); err != nil {
		// Log error but don't fail
	}

	// Clear user list cache
	if err := s.cache.DeletePattern(ctx, "users:*"); err != nil {
		// Log error but don't fail
	}

	return nil
}

// DeleteUser deletes a user
func (s *userService) DeleteUser(ctx context.Context, id string) error {
	// Delete user
	if err := s.userRepo.Delete(ctx, id); err != nil {
		return exception.TranslatePostgresError(ctx, err)
	}

	// Clear cache
	cacheKey := fmt.Sprintf("user:%s", id)
	if err := s.cache.Delete(ctx, cacheKey); err != nil {
		// Log error but don't fail
	}

	// Clear user list cache
	if err := s.cache.DeletePattern(ctx, "users:*"); err != nil {
		// Log error but don't fail
	}

	return nil
}

// ListUsers lists users with pagination
func (s *userService) ListUsers(ctx context.Context, limit, offset int) ([]*entity.User, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("users:list:%d:%d", limit, offset)
	var users []*entity.User
	err := s.cache.Get(ctx, cacheKey, &users)

	if err == nil {
		return users, nil
	}

	// Get from database
	users, err = s.userRepo.List(ctx, limit, offset)
	if err != nil {
		return nil, exception.TranslatePostgresError(ctx, err)
	}

	// Cache the result
	if err := s.cache.Set(ctx, cacheKey, users, 10*time.Minute); err != nil {
		// Log error but don't fail
	}

	return users, nil
}
