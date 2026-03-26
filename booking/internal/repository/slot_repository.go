package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"booking/internal/appErrors"
	"booking/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SlotRepository interface {
	Create(ctx context.Context, slot *models.Slot) error
	CreateBatch(ctx context.Context, slots []models.Slot) error
	GetByRoomAndDate(ctx context.Context, roomID uuid.UUID, date time.Time) ([]models.Slot, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Slot, error)
}

type slotRepository struct {
	db *pgxpool.Pool
}

func NewSlotRepository(db *pgxpool.Pool) SlotRepository {
	return &slotRepository{db: db}
}

func (r *slotRepository) Create(ctx context.Context, slot *models.Slot) error {
	query := `INSERT INTO slots (id, room_id, start_time, end_time) VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(ctx, query, slot.Id, slot.RoomId, slot.Start, slot.End)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return appErrors.ErrSlotAlreadyExists
		}
		return err
	}
	return nil
}

func (r *slotRepository) CreateBatch(ctx context.Context, slots []models.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	for _, slot := range slots {
		query := `INSERT INTO slots (id, room_id, start_time, end_time) VALUES ($1, $2, $3, $4) ON CONFLICT (room_id, start_time) DO NOTHING`
		batch.Queue(query, slot.Id, slot.RoomId, slot.Start, slot.End)
	}
	br := r.db.SendBatch(ctx, batch)
	defer br.Close()
	for i := 0; i < len(slots); i++ {
		_, err := br.Exec()
		if err != nil {
			return fmt.Errorf("batch insert failed at index %d: %w", i, err)
		}
	}
	return nil
}

func (r *slotRepository) GetByRoomAndDate(ctx context.Context, roomID uuid.UUID, date time.Time) ([]models.Slot, error) {
	query := `SELECT id, room_id, start_time, end_time FROM slots WHERE room_id = $1 AND start_time >= $2 AND start_time < $3 ORDER BY start_time ASC`
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.AddDate(0, 0, 1)
	rows, err := r.db.Query(ctx, query, roomID, startOfDay, endOfDay)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	slots, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Slot])
	if err != nil {
		return nil, err
	}
	return slots, nil
}

func (r *slotRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Slot, error) {
	query := `SELECT id, room_id, start_time, end_time FROM slots WHERE id = $1`
	var slot models.Slot
	err := r.db.QueryRow(ctx, query, id).Scan(
		&slot.Id,
		&slot.RoomId,
		&slot.Start,
		&slot.End,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &slot, nil
}
