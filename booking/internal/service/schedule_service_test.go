package service

import (
	"booking/internal/appErrors"
	"booking/internal/models"
	"booking/internal/repository"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestScheduleService_CreateSchedule(t *testing.T) {
	roomID := uuid.New()

	tests := []struct {
		name        string
		roomID      uuid.UUID
		req         models.ScheduleRequest
		mockSetup   func(*repository.MockRoomRepository, *repository.MockScheduleRepository, *repository.MockSlotRepository)
		expectedErr error
	}{
		{
			name:   "successful creation",
			roomID: roomID,
			req: models.ScheduleRequest{
				DaysOfWeek: []int{1, 2, 3, 4, 5},
				StartTime:  "09:00",
				EndTime:    "18:00",
			},
			mockSetup: func(r *repository.MockRoomRepository, s *repository.MockScheduleRepository, sl *repository.MockSlotRepository) {
				r.On("GetByID", mock.Anything, roomID).Return(&models.Room{Id: roomID}, nil)
				s.On("Exists", mock.Anything, roomID).Return(false, nil)
				s.On("Create", mock.Anything, mock.AnythingOfType("*models.Schedule")).Return(nil)
				sl.On("CreateBatch", mock.Anything, mock.AnythingOfType("[]models.Slot")).Return(nil)
			},
			expectedErr: nil,
		},
		{
			name:   "room not found",
			roomID: roomID,
			req: models.ScheduleRequest{
				DaysOfWeek: []int{1, 2, 3},
				StartTime:  "09:00",
				EndTime:    "18:00",
			},
			mockSetup: func(r *repository.MockRoomRepository, s *repository.MockScheduleRepository, sl *repository.MockSlotRepository) {
				r.On("GetByID", mock.Anything, roomID).Return(nil, nil)
			},
			expectedErr: appErrors.NewNotFound("ROOM_NOT_FOUND", "room not found"),
		},
		{
			name:   "schedule already exists",
			roomID: roomID,
			req: models.ScheduleRequest{
				DaysOfWeek: []int{1, 2, 3},
				StartTime:  "09:00",
				EndTime:    "18:00",
			},
			mockSetup: func(r *repository.MockRoomRepository, s *repository.MockScheduleRepository, sl *repository.MockSlotRepository) {
				r.On("GetByID", mock.Anything, roomID).Return(&models.Room{Id: roomID}, nil)
				s.On("Exists", mock.Anything, roomID).Return(true, nil)
			},
			expectedErr: appErrors.NewAlreadyExists("schedule already exists"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRoomRepo := new(repository.MockRoomRepository)
			mockScheduleRepo := new(repository.MockScheduleRepository)
			mockSlotRepo := new(repository.MockSlotRepository)

			tt.mockSetup(mockRoomRepo, mockScheduleRepo, mockSlotRepo)

			service := NewScheduleService(mockScheduleRepo, mockSlotRepo, mockRoomRepo)

			schedule, err := service.CreateSchedule(context.Background(), tt.roomID, tt.req)

			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr.Error(), err.Error())
				assert.Nil(t, schedule)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, schedule)
				assert.Equal(t, tt.roomID, schedule.RoomId)
			}

			mockRoomRepo.AssertExpectations(t)
			mockScheduleRepo.AssertExpectations(t)
			mockSlotRepo.AssertExpectations(t)
		})
	}
}
