package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"booking/internal/appErrors"
	"booking/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockBookingService struct {
	mock.Mock
}

func (m *MockBookingService) CreateBooking(ctx context.Context, userID, slotID uuid.UUID) (*models.Booking, error) {
	args := m.Called(ctx, userID, slotID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Booking), args.Error(1)
}

func (m *MockBookingService) CancelBooking(ctx context.Context, bookingID, userID uuid.UUID) (*models.Booking, error) {
	args := m.Called(ctx, bookingID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Booking), args.Error(1)
}

func (m *MockBookingService) GetUserBookings(ctx context.Context, userID uuid.UUID) ([]models.Booking, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Booking), args.Error(1)
}

func (m *MockBookingService) GetAll(ctx context.Context, page, pageSize int) ([]models.Booking, int, error) {
	args := m.Called(ctx, page, pageSize)
	if args.Get(0) == nil {
		return nil, args.Int(1), args.Error(2)
	}
	return args.Get(0).([]models.Booking), args.Int(1), args.Error(2)
}

func TestBookingHandler_CreateBooking(t *testing.T) {
	userID := uuid.New()
	slotID := uuid.New()

	tests := []struct {
		name           string
		userID         interface{}
		requestBody    interface{}
		mockSetup      func(*MockBookingService)
		expectedStatus int
	}{
		{
			name:   "successful booking",
			userID: userID,
			requestBody: models.CreateBookingRequest{
				SlotId: slotID,
			},
			mockSetup: func(m *MockBookingService) {
				booking := &models.Booking{
					Id:     uuid.New(),
					SlotId: slotID,
					UserId: userID,
					Status: models.StatusActive,
				}
				m.On("CreateBooking", mock.Anything, userID, slotID).Return(booking, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:   "invalid slot id - wrong type",
			userID: userID,
			requestBody: map[string]interface{}{
				"slotId": 123,
			},
			mockSetup:      func(m *MockBookingService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "slot already booked",
			userID: userID,
			requestBody: models.CreateBookingRequest{
				SlotId: slotID,
			},
			mockSetup: func(m *MockBookingService) {
				m.On("CreateBooking", mock.Anything, userID, slotID).Return(nil, appErrors.NewAlreadyExists("slot already booked"))
			},
			expectedStatus: http.StatusConflict,
		},
		{
			name:   "slot not found",
			userID: userID,
			requestBody: models.CreateBookingRequest{
				SlotId: slotID,
			},
			mockSetup: func(m *MockBookingService) {
				m.On("CreateBooking", mock.Anything, userID, slotID).Return(nil, appErrors.NewNotFound("NOT_FOUND", "slot not found"))
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "no user in context",
			userID:         nil,
			requestBody:    models.CreateBookingRequest{SlotId: slotID},
			mockSetup:      func(m *MockBookingService) {},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockBookingService)
			tt.mockSetup(mockService)

			handler := NewBookingHandler(mockService)

			router := setupTestRouter()
			router.POST("/bookings/create", func(c *gin.Context) {
				if tt.userID != nil {
					c.Set("user_id", tt.userID)
				}
				handler.CreateBooking(c)
			})

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}
