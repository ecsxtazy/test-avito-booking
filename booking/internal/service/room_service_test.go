package service

import (
	"context"
	"testing"

	"booking/internal/models"
	"booking/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRoomService_CreateRoom(t *testing.T) {
	tests := []struct {
		name        string
		req         models.RoomRequest
		mockSetup   func(*repository.MockRoomRepository)
		expectedErr error
	}{
		{
			name: "successful creation",
			req: models.RoomRequest{
				Name:        "Conference Room",
				Description: stringPtr("Big room"),
				Capacity:    intPtr(10),
			},
			mockSetup: func(m *repository.MockRoomRepository) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*models.Room")).Return(nil)
			},
			expectedErr: nil,
		},
		{
			name: "creation fails",
			req: models.RoomRequest{
				Name: "Test Room",
			},
			mockSetup: func(m *repository.MockRoomRepository) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*models.Room")).Return(assert.AnError)
			},
			expectedErr: assert.AnError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRoomRepo := new(repository.MockRoomRepository)
			tt.mockSetup(mockRoomRepo)

			service := NewRoomService(mockRoomRepo)

			room, err := service.Create(context.Background(), tt.req)

			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Nil(t, room)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, room)
				assert.Equal(t, tt.req.Name, room.Name)
				assert.Equal(t, tt.req.Description, room.Description)
				assert.Equal(t, tt.req.Capacity, room.Capacity)
			}

			mockRoomRepo.AssertExpectations(t)
		})
	}
}

func TestRoomService_GetAllRooms(t *testing.T) {
	tests := []struct {
		name        string
		mockSetup   func(*repository.MockRoomRepository)
		expectedLen int
		expectedErr error
	}{
		{
			name: "successful get all",
			mockSetup: func(m *repository.MockRoomRepository) {
				rooms := []models.Room{
					{Id: uuid.New(), Name: "Room 1"},
					{Id: uuid.New(), Name: "Room 2"},
				}
				m.On("GetAll", mock.Anything).Return(rooms, nil)
			},
			expectedLen: 2,
			expectedErr: nil,
		},
		{
			name: "empty list",
			mockSetup: func(m *repository.MockRoomRepository) {
				m.On("GetAll", mock.Anything).Return([]models.Room{}, nil)
			},
			expectedLen: 0,
			expectedErr: nil,
		},
		{
			name: "repository error",
			mockSetup: func(m *repository.MockRoomRepository) {
				m.On("GetAll", mock.Anything).Return(nil, assert.AnError)
			},
			expectedLen: 0,
			expectedErr: assert.AnError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRoomRepo := new(repository.MockRoomRepository)
			tt.mockSetup(mockRoomRepo)

			service := NewRoomService(mockRoomRepo)

			rooms, err := service.GetAll(context.Background())

			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Nil(t, rooms)
			} else {
				assert.NoError(t, err)
				assert.Len(t, rooms, tt.expectedLen)
			}

			mockRoomRepo.AssertExpectations(t)
		})
	}
}
func stringPtr(s string) *string {
	return &s
}

func intPtr(i int) *int {
	return &i
}
