package repository

import (
	"context"
	"errors"

	"booking/internal/appErrors"
	"booking/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ScheduleRepository interface {
	Create(ctx context.Context, schedule *models.Schedule) error
	GetByRoomID(ctx context.Context, roomID uuid.UUID) (*models.Schedule, error)
	Exists(ctx context.Context, roomID uuid.UUID) (bool, error)
}

type scheduleRepository struct {
	db *pgxpool.Pool
}

func NewScheduleRepository(db *pgxpool.Pool) ScheduleRepository {
	return &scheduleRepository{db: db}
}

func (r *scheduleRepository) Create(ctx context.Context, schedule *models.Schedule) error {
	query := `INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.Exec(ctx, query, schedule.Id, schedule.RoomId, schedule.DaysOfWeek, schedule.StartTime, schedule.EndTime)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return appErrors.ErrScheduleAlreadyExists
		}
		return err
	}
	return nil
}

func (r *scheduleRepository) GetByRoomID(ctx context.Context, roomID uuid.UUID) (*models.Schedule, error) {
	var schedule models.Schedule
	query := `SELECT id, room_id, days_of_week, start_time, end_time FROM schedules WHERE room_id = $1`
	err := r.db.QueryRow(ctx, query, roomID).Scan(
		&schedule.Id,
		&schedule.RoomId,
		&schedule.DaysOfWeek,
		&schedule.StartTime,
		&schedule.EndTime,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &schedule, nil
}

func (r *scheduleRepository) Exists(ctx context.Context, roomID uuid.UUID) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM schedules WHERE room_id = $1)`
	err := r.db.QueryRow(ctx, query, roomID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}
