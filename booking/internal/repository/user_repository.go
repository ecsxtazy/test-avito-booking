package repository

import (
	"booking/internal/errors"
	"booking/internal/models"
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
}

type userRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *userRepository {
	return &userRepository{
		db: db,
	}
}

func (repo *userRepository) Create(ctx context.Context, user *models.User) error {
	query := `INSERT INTO user(id, email, hash_password, role, created_at) VALUES ($1, $2, $3, $4, $5)`
	_, err := repo.db.Exec(ctx, query, user.Id, user.Email, user.HashPassword, user.Role, user.CreatedAt)
	return err
}

func (repo *userRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	query := `SELECT id, email, hash_password, role, created_at FROM user WHERE email = $1`
	if err := repo.db.QueryRow(ctx, query, email).Scan(&user.Id, &user.Email, &user.HashPassword, &user.Role, &user.CreatedAt); err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (repo *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User
	query := `SELECT id, email, hash_password, role, created_at FROM user WHERE id = $1`
	if err := repo.db.QueryRow(ctx, query, id).Scan(&user.Id, &user.Email, &user.HashPassword, &user.Role, &user.CreatedAt); err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (repo *userRepository) Close() {
	repo.db.Close()
}
