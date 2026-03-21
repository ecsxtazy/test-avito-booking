package service

import (
	"booking/internal/config"
	"booking/internal/errors"
	"booking/internal/models"
	"booking/internal/repository"
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, request models.RegisterRequest) (*models.User, error)
	Login(ctx context.Context, request models.LoginRequest) (string, error)
	DummyLogin(request models.DummyLoginRequest) string
	GenerateToken(userID uuid.UUID) (string, error)
	ValidateToken(tokenString string) (*models.Claims, error)
}

type authService struct {
	repo repository.UserRepository
}

func NewAuthService(repo repository.UserRepository) *authService {
	return &authService{
		repo: repo,
	}
}

func (s *authService) Register(ctx context.Context, request models.RegisterRequest) (*models.User, error) {
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.ErrInternalError
	}
	now := time.Now()
	existing, err := s.repo.GetByEmail(ctx, request.Email)
	if existing != nil {
		return nil, errors.ErrInvalidRequest
	}
	user := models.User{
		Id:           uuid.New(),
		Email:        request.Email,
		HashPassword: string(hashPassword),
		Role:         models.Role(request.Role),
		CreatedAt:    &now,
	}
	if err = s.repo.Create(ctx, &user); err != nil {
		return nil, errors.ErrInternalError
	}
	return &user, nil
}

func (s *authService) Login(ctx context.Context, request models.LoginRequest) (string, error) {
	user, err := s.repo.GetByEmail(ctx, request.Email)
	if err != nil {
		return "", err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.HashPassword), []byte(request.Password)); err != nil {
		return "", errors.ErrInvalidRequest
	}
	return s.Generate(user.Id)
}

func (s *authService) Generate(userID uuid.UUID) (string, error) {
	claims := models.Claims{
		UserID: userID,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(config.JWT_SECRET))
	if err != nil {
		return "", errors.ErrInternalError
	}
	return signedToken, nil
}

func (s *authService) DummyLogin(request models.DummyLoginRequest) string {
	if request.Role == "Admin" {
		return config.DUMMY_JWT_ADMIN
	} else {
		return config.DUMMY_JWT_USER
	}
}

func (s *authService) ValidateToken(tokenString string) (*models.Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &models.Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.ErrUnauthorized
		}
		return []byte(config.JWT_SECRET), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*models.Claims)
	if !ok || !token.Valid {
		return nil, errors.ErrUnauthorized
	}
	return claims, nil
}
