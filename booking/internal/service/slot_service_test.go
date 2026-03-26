package service

import (
	"context"
	"testing"
	"time"

	"booking/internal/appErrors"
	"booking/internal/models"
	"booking/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestSlotService_GetAvailableSlots(t *testing.T) {
	roomID := uuid.New()
	date := time.Date(2024, 3, 25, 0, 0, 0, 0, time.UTC)

	allSlots := []models.Slot{
		{Id: uuid.New(), RoomId: roomID, Start: date.Add(9 * time.Hour), End: date.Add(9*time.Hour + 30*time.Minute)},
		{Id: uuid.New(), RoomId: roomID, Start: date.Add(9*time.Hour + 30*time.Minute), End: date.Add(10 * time.Hour)},
		{Id: uuid.New(), RoomId: roomID, Start: date.Add(10 * time.Hour), End: date.Add(10*time.Hour + 30*time.Minute)},
	}

	tests := []struct {
		name        string
		mockSetup   func(*repository.MockSlotRepository, *repository.MockBookingRepository, *repository.MockScheduleRepository)
		expectedLen int
		expectedErr error
	}{
		{
			name: "successful get available slots",
			mockSetup: func(slot *repository.MockSlotRepository, booking *repository.MockBookingRepository, schedule *repository.MockScheduleRepository) {
				schedule.On("GetByRoomID", mock.Anything, roomID).Return(&models.Schedule{}, nil)
				slot.On("GetByRoomAndDate", mock.Anything, roomID, date).Return(allSlots, nil)
				booking.On("IsSlotBooked", mock.Anything, allSlots[0].Id).Return(true, nil)
				booking.On("IsSlotBooked", mock.Anything, allSlots[1].Id).Return(true, nil)
				booking.On("IsSlotBooked", mock.Anything, allSlots[2].Id).Return(false, nil)
			},
			expectedLen: 1,
			expectedErr: nil,
		},
		{
			name: "no schedule - empty slots",
			mockSetup: func(slot *repository.MockSlotRepository, booking *repository.MockBookingRepository, schedule *repository.MockScheduleRepository) {
				schedule.On("GetByRoomID", mock.Anything, roomID).Return(nil, nil)
			},
			expectedLen: 0,
			expectedErr: nil,
		},
		{
			name: "repository error",
			mockSetup: func(slot *repository.MockSlotRepository, booking *repository.MockBookingRepository, schedule *repository.MockScheduleRepository) {
				schedule.On("GetByRoomID", mock.Anything, roomID).Return(nil, assert.AnError)
			},
			expectedLen: 0,
			expectedErr: assert.AnError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSlotRepo := new(repository.MockSlotRepository)
			mockBookingRepo := new(repository.MockBookingRepository)
			mockScheduleRepo := new(repository.MockScheduleRepository)

			tt.mockSetup(mockSlotRepo, mockBookingRepo, mockScheduleRepo)

			service := NewSlotService(mockSlotRepo, mockBookingRepo, mockScheduleRepo)

			slots, err := service.GetAvailableSlots(context.Background(), roomID, date)

			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Nil(t, slots)
			} else {
				assert.NoError(t, err)
				assert.Len(t, slots, tt.expectedLen)
			}

			mockSlotRepo.AssertExpectations(t)
			mockBookingRepo.AssertExpectations(t)
			mockScheduleRepo.AssertExpectations(t)
		})
	}
}

func TestSlotService_GetByID(t *testing.T) {
	slotID := uuid.New()
	slot := &models.Slot{Id: slotID, RoomId: uuid.New()}

	tests := []struct {
		name        string
		mockSetup   func(*repository.MockSlotRepository)
		expectedErr error
	}{
		{
			name: "successful get",
			mockSetup: func(m *repository.MockSlotRepository) {
				m.On("GetByID", mock.Anything, slotID).Return(slot, nil)
			},
			expectedErr: nil,
		},
		{
			name: "slot not found",
			mockSetup: func(m *repository.MockSlotRepository) {
				m.On("GetByID", mock.Anything, slotID).Return(nil, nil)
			},
			expectedErr: appErrors.NewNotFound("NOT_FOUND", "slot not found"),
		},
		{
			name: "repository error",
			mockSetup: func(m *repository.MockSlotRepository) {
				m.On("GetByID", mock.Anything, slotID).Return(nil, assert.AnError)
			},
			expectedErr: assert.AnError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSlotRepo := new(repository.MockSlotRepository)
			mockBookingRepo := new(repository.MockBookingRepository)
			mockScheduleRepo := new(repository.MockScheduleRepository)

			tt.mockSetup(mockSlotRepo)

			service := NewSlotService(mockSlotRepo, mockBookingRepo, mockScheduleRepo)

			result, err := service.GetByID(context.Background(), slotID)

			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr.Error(), err.Error())
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, slotID, result.Id)
			}

			mockSlotRepo.AssertExpectations(t)
		})
	}
}
