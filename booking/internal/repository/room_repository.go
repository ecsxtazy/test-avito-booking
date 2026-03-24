package repository

import (
	errorsmsg "booking/internal/errorsMsg"
	"booking/internal/models"
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RoomRepository interface {
	Create(ctx context.Context, room *models.Room) error
	GetAll(ctx context.Context) ([]models.Room, error)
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
			return errorsmsg.ErrRoomAlreadyExists
		}
		return err
	}
	return nil
}

func (r *roomRepository) GetAll(ctx context.Context) ([]models.Room, error) {
	query := `SELECT * FROM rooms`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, errorsmsg.ErrInternalError
	}
	var rooms []models.Room
	for rows.Next() {
		var room models.Room
		if err = rows.Scan(&room.Id, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt); err != nil {
			return nil, errorsmsg.ErrInternalError
		}
		rooms = append(rooms, room)
	}
	return rooms, nil
}
