package service

import (
	"booking/internal/appErrors"
	"booking/internal/models"
	"booking/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
)

type BookingService interface {
	CreateBooking(ctx context.Context, userID uuid.UUID, slot uuid.UUID) (*models.Booking, error)
	CancelBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) (*models.Booking, error)
	GetUserBookings(ctx context.Context, userID uuid.UUID) ([]models.Booking, error)
	GetAll(ctx context.Context, page, pageSize int) ([]models.Booking, int, error)
}

type bookingService struct {
	bookingRepo repository.BookingRepository
	slotRepo    repository.SlotRepository
}

func NewBookingService(
	bookingRepo repository.BookingRepository,
	slotRepo repository.SlotRepository) BookingService {
	return &bookingService{
		bookingRepo: bookingRepo,
		slotRepo:    slotRepo,
	}
}

func (s *bookingService) CancelBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) (*models.Booking, error) {
	booking, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, appErrors.NewInternalError(err)
	}
	if booking == nil {
		return nil, appErrors.NewNotFound("NOT_FOUND", "booking_not_found")
	}
	if booking.UserId != userID {
		return nil, appErrors.NewForbidden("cannnot cancel another user's booking")
	}
	if booking.Status == models.StatusCancelled {
		return booking, nil
	}
	if err := s.bookingRepo.UpdateStatus(ctx, bookingID, models.StatusCancelled); err != nil {
		return nil, appErrors.NewInternalError(err)
	}
	booking.Status = models.StatusCancelled
	return booking, nil
}

func (s *bookingService) CreateBooking(ctx context.Context, userID uuid.UUID, slotID uuid.UUID) (*models.Booking, error) {
	slot, err := s.slotRepo.GetByID(ctx, slotID)
	if err != nil {
		return nil, appErrors.NewInternalError(err)
	}
	if slot == nil {
		return nil, appErrors.NewNotFound("NOT_FOUND", "slot not found")
	}
	if slot.Start.Before(time.Now()) {
		return nil, appErrors.NewInvalidRequest("cannot book a slot in the past")
	}
	booked, err := s.bookingRepo.IsSlotBooked(ctx, slotID)
	if err != nil {
		return nil, err
	}
	if booked {
		return nil, appErrors.NewAlreadyExists("slot already booked")
	}
	now := time.Now()
	booking := &models.Booking{
		Id:        uuid.New(),
		SlotId:    slotID,
		UserId:    userID,
		Status:    models.StatusActive,
		CreatedAt: &now,
	}

	if err := s.bookingRepo.Create(ctx, booking); err != nil {
		return nil, err
	}
	return booking, nil
}

func (s *bookingService) GetAll(ctx context.Context, page int, pageSize int) ([]models.Booking, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 1
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return s.bookingRepo.GetAll(ctx, page, pageSize)
}

func (s *bookingService) GetUserBookings(ctx context.Context, userID uuid.UUID) ([]models.Booking, error) {
	return s.bookingRepo.GetByUserID(ctx, userID)
}
