package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"booking/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockRoomService struct {
	mock.Mock
}

func (m *MockRoomService) Create(ctx context.Context, req models.RoomRequest) (*models.Room, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Room), args.Error(1)
}

func (m *MockRoomService) GetAll(ctx context.Context) ([]models.Room, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Room), args.Error(1)
}

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.Default()
}

func stringPtr(s string) *string {
	return &s
}

func intPtr(i int) *int {
	return &i
}

func TestRoomHandler_Create(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockRoomService)
		expectedStatus int
	}{
		{
			name: "successful creation",
			requestBody: models.RoomRequest{
				Name:        "Conference Room",
				Description: stringPtr("Big room"),
				Capacity:    intPtr(10),
			},
			mockSetup: func(m *MockRoomService) {
				room := &models.Room{
					Id:          uuid.New(),
					Name:        "Conference Room",
					Description: stringPtr("Big room"),
					Capacity:    intPtr(10),
				}
				m.On("Create", mock.Anything, mock.AnythingOfType("models.RoomRequest")).Return(room, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "invalid request body",
			requestBody: map[string]interface{}{
				"name": 123,
			},
			mockSetup:      func(m *MockRoomService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "missing name",
			requestBody: models.RoomRequest{
				Description: stringPtr("No name"),
			},
			mockSetup:      func(m *MockRoomService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "service error",
			requestBody: models.RoomRequest{
				Name: "Test Room",
			},
			mockSetup: func(m *MockRoomService) {
				m.On("Create", mock.Anything, mock.AnythingOfType("models.RoomRequest")).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockRoomService)
			tt.mockSetup(mockService)

			handler := NewRoomHandler(mockService)

			router := setupTestRouter()
			router.POST("/rooms/create", handler.Create)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestRoomHandler_GetAll(t *testing.T) {
	tests := []struct {
		name           string
		mockSetup      func(*MockRoomService)
		expectedStatus int
		expectedLen    int
	}{
		{
			name: "successful get all",
			mockSetup: func(m *MockRoomService) {
				rooms := []models.Room{
					{Id: uuid.New(), Name: "Room 1"},
					{Id: uuid.New(), Name: "Room 2"},
				}
				m.On("GetAll", mock.Anything).Return(rooms, nil)
			},
			expectedStatus: http.StatusOK,
			expectedLen:    2,
		},
		{
			name: "empty list",
			mockSetup: func(m *MockRoomService) {
				m.On("GetAll", mock.Anything).Return([]models.Room{}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedLen:    0,
		},
		{
			name: "service error",
			mockSetup: func(m *MockRoomService) {
				m.On("GetAll", mock.Anything).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
			expectedLen:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockRoomService)
			tt.mockSetup(mockService)

			handler := NewRoomHandler(mockService)

			router := setupTestRouter()
			router.GET("/rooms/list", handler.GetAll)

			req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				rooms := response["rooms"].([]interface{})
				assert.Len(t, rooms, tt.expectedLen)
			}

			mockService.AssertExpectations(t)
		})
	}
}
