package repository

import (
	"booking/internal/appErrors"
	"booking/internal/models"
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RoomRepository interface {
	Create(ctx context.Context, room *models.Room) error
	GetAll(ctx context.Context) ([]models.Room, error)
	GetById(ctx context.Context, roomID uuid.UUID) (*models.Room, error)
}

type roomRepository struct {
	db *pgxpool.Pool
}

func NewrRomRepository(db *pgxpool.Pool) *roomRepository {
	return &roomRepository{
		db: db,
	}
}

func (r *roomRepository) Create(ctx context.Context, room *models.Room) error {
	query := `INSERT INTO rooms (id, name, description, capacity, created_at) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.Exec(ctx, query, room.Id, room.Name, room.Description, room.Capacity, room.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return appErrors.ErrRoomAlreadyExists
		}
		return err
	}
	return nil
}

func (r *roomRepository) GetAll(ctx context.Context) ([]models.Room, error) {
	query := `SELECT id, name, description, capacity, created_at FROM rooms`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	rooms, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Room])
	if err != nil {
		return nil, err
	}
	return rooms, nil
}
func (r *roomRepository) GetById(ctx context.Context, roomID uuid.UUID) (*models.Room, error) {
	var room models.Room
	query := `SELECT * FROM room WHERE room_id = $1`
	err := r.db.QueryRow(ctx, query, roomID).Scan(&room.Id, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &room, nil
}
