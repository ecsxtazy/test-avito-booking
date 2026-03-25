package service

import (
	"context"
	"errors"
	"time"

	"booking/internal/appErrors"
	"booking/internal/models"
	"booking/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, req models.RegisterRequest) (*models.User, error)
	Login(ctx context.Context, req models.LoginRequest) (string, error)
	DummyLogin(ctx context.Context, role string) (string, error)
	GenerateToken(userID uuid.UUID, role models.Role) (string, error)
	ValidateToken(tokenString string) (*models.Claims, error)
}

type authService struct {
	userRepo  repository.UserRepository
	jwtSecret []byte
}

func NewAuthService(userRepo repository.UserRepository, jwtSecret string) AuthService {
	return &authService{
		userRepo:  userRepo,
		jwtSecret: []byte(jwtSecret),
	}
}

func (s *authService) Register(ctx context.Context, req models.RegisterRequest) (*models.User, error) {
	existing, _ := s.userRepo.GetByEmail(ctx, req.Email)
	if existing != nil {
		return nil, appErrors.NewInvalidRequest("email already exists")
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, appErrors.NewInternalError(err)
	}

	now := time.Now()
	user := &models.User{
		Id:           uuid.New(),
		Email:        req.Email,
		HashPassword: string(hashedPassword),
		Role:         models.Role(req.Role),
		CreatedAt:    &now,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		if errors.Is(err, appErrors.ErrUserAlreadyExists) {
			return nil, appErrors.NewInvalidRequest("email already exists")
		}
		return nil, appErrors.NewInternalError(err)
	}

	return user, nil
}

func (s *authService) Login(ctx context.Context, req models.LoginRequest) (string, error) {
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return "", appErrors.NewInternalError(err)
	}

	if user == nil {
		return "", appErrors.NewUnauthorized("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.HashPassword), []byte(req.Password)); err != nil {
		return "", appErrors.NewUnauthorized("invalid email or password")
	}

	return s.GenerateToken(user.Id, user.Role)
}

func (s *authService) DummyLogin(ctx context.Context, role string) (string, error) {
	var userID uuid.UUID
	var userRole models.Role

	switch role {
	case "admin":
		userID = uuid.Must(uuid.Parse("00000000-0000-0000-0000-000000000001"))
		userRole = models.RoleAdmin
	case "user":
		userID = uuid.Must(uuid.Parse("00000000-0000-0000-0000-000000000002"))
		userRole = models.RoleUser
	default:
		return "", appErrors.NewInvalidRequest("role must be admin or user")
	}
	existing, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return "", appErrors.NewInternalError(err)
	}
	if existing == nil {
		now := time.Now()
		user := &models.User{
			Id:           userID,
			Email:        role + "@dummy.com",
			HashPassword: "",
			Role:         userRole,
			CreatedAt:    &now,
		}
		if err := s.userRepo.Create(ctx, user); err != nil {
			return "", appErrors.NewInternalError(err)
		}
	}

	return s.GenerateToken(userID, userRole)
}

func (s *authService) GenerateToken(userID uuid.UUID, role models.Role) (string, error) {
	claims := &models.Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", appErrors.NewInternalError(err)
	}
	return signedToken, nil
}

func (s *authService) ValidateToken(tokenString string) (*models.Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &models.Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, appErrors.NewUnauthorized("invalid signing method")
		}
		return s.jwtSecret, nil
	})

	if err != nil {
		return nil, appErrors.NewUnauthorized("invalid token")
	}
	claims, ok := token.Claims.(*models.Claims)
	if !ok || !token.Valid {
		return nil, appErrors.NewUnauthorized("invalid token")
	}

	return claims, nil
}
