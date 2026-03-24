package service

import (
	"booking/internal/appErrors"
	"booking/internal/models"
	"booking/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
)

type ScheduleService interface {
	CreateSchedule(ctx context.Context, roomID uuid.UUID, request models.ScheduleRequest) (*models.Schedule, error)
}

type scheduleService struct {
	scheduleRepo repository.ScheduleRepository
	slotrepo     repository.SlotRepository
	roomRepo     repository.RoomRepository
}

func NewScheduleService(
	scheduleRepo repository.ScheduleRepository,
	slotRepo repository.SlotRepository,
	roomRepo repository.RoomRepository) ScheduleService {
	return &scheduleService{
		scheduleRepo: scheduleRepo,
		slotrepo:     slotRepo,
		roomRepo:     roomRepo,
	}
}
func (s *scheduleService) CreateSchedule(
	ctx context.Context,
	roomID uuid.UUID,
	request models.ScheduleRequest) (*models.Schedule, error) {
	room, err := s.roomRepo.GetById(ctx, roomID)
	if err != nil {
		return nil, nil
	}
	if room == nil {
		return nil, appErrors.ErrRoomNotFound
	}
	existing, err := s.scheduleRepo.Exists(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if existing != false {
		return nil, appErrors.ErrScheduleAlreadyExists
	}
	schedule := &models.Schedule{
		Id:         uuid.New(),
		RoomId:     roomID,
		DaysOfWeek: request.DaysOfWeek,
		StartTime:  request.StartTime,
		EndTime:    request.EndTime,
	}
	if err := s.scheduleRepo.Create(ctx, schedule); err != nil {
		return nil, err
	}
	slots := s.generateSlots(schedule, 30)
	if err := s.slotrepo.CreateBatch(ctx, slots); err != nil {
		return nil, err
	}
	return schedule, nil
}

func (s *scheduleService) generateSlots(schedule *models.Schedule, daysForward int) []models.Slot {
	var slots []models.Slot
	startDate := time.Now().UTC()
	endDate := startDate.AddDate(0, 0, daysForward)
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		if !contains(schedule.DaysOfWeek, int(d.Weekday())) {
			continue
		}
		dayStart := time.Date(d.Year(), d.Month(), d.Day(),
			schedule.EndTime.Hour(), schedule.StartTime.Minute(), 0, 0, time.UTC)
		dayEnd := time.Date(d.Year(), d.Month(), d.Day(),
			schedule.EndTime.Hour(), schedule.EndTime.Minute(), 0, 0, time.UTC)
		for t := dayStart; t.Before(dayEnd); t = t.Add(30 * time.Minute) {
			slot := models.Slot{
				Id:     uuid.New(),
				RoomId: schedule.RoomId,
				Start:  t,
				End:    t.Add(30 * time.Minute),
			}
			slots = append(slots, slot)
		}
	}
	return slots
}

func contains(slice []int, val int) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}
