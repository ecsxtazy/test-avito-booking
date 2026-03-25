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

type BookingRepository interface {
	Create(ctx context.Context, booking *models.Booking) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Booking, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]models.Booking, error)
	GetAll(ctx context.Context, page, pageSize int) ([]models.Booking, int, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status models.Status) error
	IsSlotBooked(ctx context.Context, slotID uuid.UUID) (bool, error)
}

type bookingRepository struct {
	db *pgxpool.Pool
}

func NewBookingRepository(db *pgxpool.Pool) BookingRepository {
	return &bookingRepository{
		db: db,
	}
}

func (r *bookingRepository) Create(ctx context.Context, booking *models.Booking) error {
	query := `INSERT INTO bookings (id, slot_id, user_id, status, created_at)
	VALUES ($1,$2,$3,$4,$5)`
	_, err := r.db.Exec(ctx, query,
		booking.Id, booking.SlotId, booking.UserId, booking.Status, booking.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return appErrors.ErrBookingAlredyExists
		}
		return err
	}
	return nil
}

func (r *bookingRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Booking, error) {
	query := `
		SELECT id, slot_id, user_id, status, created_at
		FROM bookings
		WHERE id = $1
	`
	var booking models.Booking
	err := r.db.QueryRow(ctx, query, id).Scan(
		&booking.Id,
		&booking.SlotId,
		&booking.UserId,
		&booking.Status,
		&booking.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &booking, nil
}

func (r *bookingRepository) GetAll(ctx context.Context, page int, pageSize int) ([]models.Booking, int, error) {
	offset := (page - 1) * pageSize
	query := `SELECT id, slot_id, user_id, status, created_at
	FROM bookings
	ORDER BY created_at DESC
	LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	bookings, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Booking])
	if err != nil {
		return nil, 0, err
	}
	var total int
	countQuery := `SELECT COUNT(*) FROM bookings`
	err = r.db.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	return bookings, total, nil
}

func (r *bookingRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]models.Booking, error) {
	query := `SELECT b.id, b.slot_id, b.user_id, b.status, b.created_at
	FROM bookings b
	JOIN slots s ON s.id = b.slot_id
	WHERE b.user_id = $1 AND s.start_time >= NOW()
	ORDER BY s.start_time ASC
	`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Booking])
}

func (r *bookingRepository) IsSlotBooked(ctx context.Context, slotID uuid.UUID) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM bookings WHERE slot_id = $1 AND STATUS = 'active')`
	err := r.db.QueryRow(ctx, query, slotID).Scan(&exists)
	return exists, err
}

func (r *bookingRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.Status) error {
	query := `UPDATE bookings SET status = $1 WHERE id = $2`
	_, err := r.db.Exec(ctx, query, status, id)
	return err
}
