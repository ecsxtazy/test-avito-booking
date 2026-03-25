package service

import (
	"context"
	"errors"
	"testing"

	"booking/internal/appErrors"
	"booking/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

var (
	testUserID   = uuid.Must(uuid.Parse("00000000-0000-0000-0000-000000000001"))
	testPassword = "password123"
)

func hashPassword(password string) string {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash)
}

func TestAuthService_Register(t *testing.T) {
	tests := []struct {
		name        string
		req         models.RegisterRequest
		mockSetup   func(*MockUserRepository)
		expectedErr error
		expectUser  bool
	}{
		{
			name: "successful registration",
			req: models.RegisterRequest{
				Email:    "test@example.com",
				Password: testPassword,
				Role:     "user",
			},
			mockSetup: func(m *MockUserRepository) {
				m.On("GetByEmail", mock.Anything, "test@example.com").Return(nil, nil)
				m.On("Create", mock.Anything, mock.AnythingOfType("*models.User")).Return(nil)
			},
			expectedErr: nil,
			expectUser:  true,
		},
		{
			name: "user already exists",
			req: models.RegisterRequest{
				Email:    "existing@example.com",
				Password: testPassword,
				Role:     "user",
			},
			mockSetup: func(m *MockUserRepository) {
				existingUser := &models.User{
					Id:    testUserID,
					Email: "existing@example.com",
					Role:  models.RoleUser,
				}
				m.On("GetByEmail", mock.Anything, "existing@example.com").Return(existingUser, nil)
			},
			expectedErr: appErrors.NewInvalidRequest("email already exists"),
			expectUser:  false,
		},
		{
			name: "create fails with duplicate",
			req: models.RegisterRequest{
				Email:    "duplicate@example.com",
				Password: testPassword,
				Role:     "user",
			},
			mockSetup: func(m *MockUserRepository) {
				m.On("GetByEmail", mock.Anything, "duplicate@example.com").Return(nil, nil)
				m.On("Create", mock.Anything, mock.AnythingOfType("*models.User")).Return(appErrors.ErrUserAlreadyExists)
			},
			expectedErr: appErrors.NewInvalidRequest("email already exists"),
			expectUser:  false,
		},
		{
			name: "internal error on create",
			req: models.RegisterRequest{
				Email:    "error@example.com",
				Password: testPassword,
				Role:     "user",
			},
			mockSetup: func(m *MockUserRepository) {
				m.On("GetByEmail", mock.Anything, "error@example.com").Return(nil, nil)
				m.On("Create", mock.Anything, mock.AnythingOfType("*models.User")).Return(errors.New("db error"))
			},
			expectedErr: appErrors.NewInternalError(errors.New("db error")),
			expectUser:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			tt.mockSetup(mockRepo)

			service := NewAuthService(mockRepo, "test-secret")

			user, err := service.Register(context.Background(), tt.req)

			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr.Error(), err.Error())
			} else {
				assert.NoError(t, err)
			}

			if tt.expectUser {
				assert.NotNil(t, user)
				assert.Equal(t, tt.req.Email, user.Email)
				assert.Equal(t, models.Role(tt.req.Role), user.Role)
				assert.NotNil(t, user.CreatedAt)
			} else {
				assert.Nil(t, user)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestAuthService_Login(t *testing.T) {
	hashedPw := hashPassword(testPassword)

	tests := []struct {
		name        string
		req         models.LoginRequest
		mockSetup   func(*MockUserRepository)
		expectedErr error
		expectToken bool
	}{
		{
			name: "successful login",
			req: models.LoginRequest{
				Email:    "test@example.com",
				Password: testPassword,
			},
			mockSetup: func(m *MockUserRepository) {
				user := &models.User{
					Id:           testUserID,
					Email:        "test@example.com",
					HashPassword: hashedPw,
					Role:         models.RoleUser,
				}
				m.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)
			},
			expectedErr: nil,
			expectToken: true,
		},
		{
			name: "user not found",
			req: models.LoginRequest{
				Email:    "notfound@example.com",
				Password: testPassword,
			},
			mockSetup: func(m *MockUserRepository) {
				m.On("GetByEmail", mock.Anything, "notfound@example.com").Return(nil, nil)
			},
			expectedErr: appErrors.NewUnauthorized("invalid email or password"),
			expectToken: false,
		},
		{
			name: "wrong password",
			req: models.LoginRequest{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			mockSetup: func(m *MockUserRepository) {
				user := &models.User{
					Id:           testUserID,
					Email:        "test@example.com",
					HashPassword: hashedPw,
					Role:         models.RoleUser,
				}
				m.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)
			},
			expectedErr: appErrors.NewUnauthorized("invalid email or password"),
			expectToken: false,
		},
		{
			name: "database error",
			req: models.LoginRequest{
				Email:    "test@example.com",
				Password: testPassword,
			},
			mockSetup: func(m *MockUserRepository) {
				m.On("GetByEmail", mock.Anything, "test@example.com").Return(nil, errors.New("db error"))
			},
			expectedErr: appErrors.NewInternalError(errors.New("db error")),
			expectToken: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			tt.mockSetup(mockRepo)

			service := NewAuthService(mockRepo, "test-secret")

			token, err := service.Login(context.Background(), tt.req)

			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr.Error(), err.Error())
			} else {
				assert.NoError(t, err)
			}

			if tt.expectToken {
				assert.NotEmpty(t, token)
			} else {
				assert.Empty(t, token)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestAuthService_DummyLogin(t *testing.T) {
	tests := []struct {
		name        string
		role        string
		mockSetup   func(*MockUserRepository)
		expectedErr error
	}{
		{
			name: "admin dummy login - user not exists",
			role: "admin",
			mockSetup: func(m *MockUserRepository) {
				m.On("GetByID", mock.Anything, uuid.Must(uuid.Parse("00000000-0000-0000-0000-000000000001"))).Return(nil, nil)
				m.On("Create", mock.Anything, mock.AnythingOfType("*models.User")).Return(nil)
			},
			expectedErr: nil,
		},
		{
			name: "user dummy login - user not exists",
			role: "user",
			mockSetup: func(m *MockUserRepository) {
				m.On("GetByID", mock.Anything, uuid.Must(uuid.Parse("00000000-0000-0000-0000-000000000002"))).Return(nil, nil)
				m.On("Create", mock.Anything, mock.AnythingOfType("*models.User")).Return(nil)
			},
			expectedErr: nil,
		},
		{
			name: "admin already exists - should not create",
			role: "admin",
			mockSetup: func(m *MockUserRepository) {
				existingUser := &models.User{
					Id:   uuid.Must(uuid.Parse("00000000-0000-0000-0000-000000000001")),
					Role: models.RoleAdmin,
				}
				m.On("GetByID", mock.Anything, uuid.Must(uuid.Parse("00000000-0000-0000-0000-000000000001"))).Return(existingUser, nil)
			},
			expectedErr: nil,
		},
		{
			name:        "invalid role",
			role:        "invalid",
			mockSetup:   func(m *MockUserRepository) {},
			expectedErr: appErrors.NewInvalidRequest("role must be admin or user"),
		},
		{
			name: "database error on get by id",
			role: "admin",
			mockSetup: func(m *MockUserRepository) {
				m.On("GetByID", mock.Anything, uuid.Must(uuid.Parse("00000000-0000-0000-0000-000000000001"))).Return(nil, errors.New("db error"))
			},
			expectedErr: appErrors.NewInternalError(errors.New("db error")),
		},
		{
			name: "create user fails",
			role: "admin",
			mockSetup: func(m *MockUserRepository) {
				m.On("GetByID", mock.Anything, uuid.Must(uuid.Parse("00000000-0000-0000-0000-000000000001"))).Return(nil, nil)
				m.On("Create", mock.Anything, mock.AnythingOfType("*models.User")).Return(errors.New("db error"))
			},
			expectedErr: appErrors.NewInternalError(errors.New("db error")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			tt.mockSetup(mockRepo)

			service := NewAuthService(mockRepo, "test-secret")

			token, err := service.DummyLogin(context.Background(), tt.role)

			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr.Error(), err.Error())
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestAuthService_GenerateToken(t *testing.T) {
	service := NewAuthService(nil, "test-secret")

	token, err := service.GenerateToken(testUserID, models.RoleAdmin)

	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestAuthService_ValidateToken(t *testing.T) {
	service := NewAuthService(nil, "test-secret")

	token, err := service.GenerateToken(testUserID, models.RoleAdmin)
	assert.NoError(t, err)

	claims, err := service.ValidateToken(token)
	assert.NoError(t, err)
	assert.Equal(t, testUserID, claims.UserID)
	assert.Equal(t, models.RoleAdmin, claims.Role)

	_, err = service.ValidateToken("invalid.token.string")
	assert.Error(t, err)

	_, err = service.ValidateToken("")
	assert.Error(t, err)
}
