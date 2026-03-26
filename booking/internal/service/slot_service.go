package service

import (
	"booking/internal/appErrors"
	"booking/internal/models"
	"booking/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
)

type SlotService interface {
	GetAvailableSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]models.Slot, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Slot, error)
}

type slotService struct {
	slotRepo     repository.SlotRepository
	bookingRepo  repository.BookingRepository
	scheduleRepo repository.ScheduleRepository
}

func NewSlotService(slotRepo repository.SlotRepository, bookingRepo repository.BookingRepository, scheduleRepo repository.ScheduleRepository) SlotService {
	return &slotService{
		slotRepo:     slotRepo,
		bookingRepo:  bookingRepo,
		scheduleRepo: scheduleRepo,
	}
}
func (s *slotService) GetAvailableSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]models.Slot, error) {
	schedule, err := s.scheduleRepo.GetByRoomID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if schedule == nil {
		return []models.Slot{}, nil
	}
	slots, err := s.slotRepo.GetByRoomAndDate(ctx, roomID, date)
	if err != nil {
		return nil, err
	}
	var available []models.Slot
	for _, slot := range slots {
		booked, err := s.bookingRepo.IsSlotBooked(ctx, slot.Id)
		if err != nil {
			return nil, err
		}
		if !booked {
			available = append(available, slot)
		}
	}
	return available, nil
}

func (s *slotService) GetByID(ctx context.Context, id uuid.UUID) (*models.Slot, error) {
	slot, err := s.slotRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if slot == nil {
		return nil, appErrors.NewNotFound("NOT_FOUND", "slot not found")
	}
	return slot, nil
}
