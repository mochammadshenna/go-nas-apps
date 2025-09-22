package unit

import (
	"context"
	"testing"
	"time"

	"go-nas-apps/internal/entity"
	"go-nas-apps/internal/model/api"
	"go-nas-apps/internal/service"
	"go-nas-apps/internal/util/cache"
	"go-nas-apps/internal/util/validator"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository is a mock implementation of UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *entity.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id string) (*entity.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	args := m.Called(ctx, username)
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *entity.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) List(ctx context.Context, limit, offset int) ([]*entity.User, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]*entity.User), args.Error(1)
}

// MockCache is a mock implementation of RedisCache
type MockCache struct {
	mock.Mock
}

func (m *MockCache) Get(ctx context.Context, key string, dest interface{}) error {
	args := m.Called(ctx, key, dest)
	return args.Error(0)
}

func (m *MockCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	args := m.Called(ctx, key, value, ttl)
	return args.Error(0)
}

func (m *MockCache) Delete(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func (m *MockCache) DeletePattern(ctx context.Context, pattern string) error {
	args := m.Called(ctx, pattern)
	return args.Error(0)
}

func TestUserService_CreateUser(t *testing.T) {
	tests := []struct {
		name    string
		req     api.CreateUserRequest
		mockFn  func(*MockUserRepository, *MockCache)
		want    *entity.User
		wantErr bool
	}{
		{
			name: "successful creation",
			req: api.CreateUserRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "password123",
				FullName: "Test User",
				Phone:    "1234567890",
			},
			mockFn: func(repo *MockUserRepository, cache *MockCache) {
				repo.On("GetByEmail", mock.Anything, "test@example.com").Return((*entity.User)(nil), nil)
				repo.On("Create", mock.Anything, mock.MatchedBy(func(user *entity.User) bool {
					return user.Username == "testuser" && user.Email == "test@example.com"
				})).Return(nil)
				cache.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
			},
			want: &entity.User{
				Username: "testuser",
				Email:    "test@example.com",
				FullName: "Test User",
			},
			wantErr: false,
		},
		{
			name: "user already exists",
			req: api.CreateUserRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "password123",
			},
			mockFn: func(repo *MockUserRepository, cache *MockCache) {
				repo.On("GetByEmail", mock.Anything, "test@example.com").Return(&entity.User{
					ID: "existing-id",
				}, nil)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &MockUserRepository{}
			mockCache := &MockCache{}
			validator := validator.New()

			if tt.mockFn != nil {
				tt.mockFn(mockRepo, mockCache)
			}

			service := service.NewUserService(mockRepo, mockCache, validator)

			got, err := service.CreateUser(context.Background(), tt.req)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, got)
				assert.Equal(t, tt.req.Username, got.Username)
				assert.Equal(t, tt.req.Email, got.Email)
				assert.Equal(t, tt.req.FullName, got.FullName)
			}

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}

func TestUserService_GetUserByID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		mockFn  func(*MockUserRepository, *MockCache)
		want    *entity.User
		wantErr bool
	}{
		{
			name: "successful retrieval from cache",
			id:   "user123",
			mockFn: func(repo *MockUserRepository, cache *MockCache) {
				cache.On("Get", mock.Anything, "user:user123", mock.Anything).Return(nil)
			},
			want: &entity.User{
				ID:       "user123",
				Username: "testuser",
				Email:    "test@example.com",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &MockUserRepository{}
			mockCache := &MockCache{}

			if tt.mockFn != nil {
				tt.mockFn(mockRepo, mockCache)
			}

			service := service.NewUserService(mockRepo, mockCache, validator.New())

			got, err := service.GetUserByID(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, got)
				assert.Equal(t, tt.want.ID, got.ID)
			}

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}
