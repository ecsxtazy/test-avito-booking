package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"booking/internal/config"
	"booking/internal/handler"
	"booking/internal/middleware"
	"booking/internal/repository"
	"booking/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	testDB     *pgxpool.Pool
	testRouter *gin.Engine
)

func setupTestDB(t *testing.T) {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://booking:booking123@localhost:5432/booking_db?sslmode=disable"
	}

	db, err := pgxpool.New(context.Background(), dbURL)
	require.NoError(t, err)

	_, err = db.Exec(context.Background(), "TRUNCATE bookings, slots, schedules, rooms, users CASCADE")
	require.NoError(t, err)

	testDB = db
}

func setupTestRouter(t *testing.T) *gin.Engine {
	gin.SetMode(gin.TestMode)

	userRepo := repository.NewUserRepository(testDB)
	roomRepo := repository.NewRoomRepository(testDB)
	scheduleRepo := repository.NewScheduleRepository(testDB)
	slotRepo := repository.NewSlotRepository(testDB)
	bookingRepo := repository.NewBookingRepository(testDB)

	authService := service.NewAuthService(userRepo, config.JWT_SECRET)
	roomService := service.NewRoomService(roomRepo)
	scheduleService := service.NewScheduleService(scheduleRepo, slotRepo, roomRepo)
	slotService := service.NewSlotService(slotRepo, bookingRepo, scheduleRepo)
	bookingService := service.NewBookingService(bookingRepo, slotRepo)

	authHandler := handler.NewAuthHandler(authService)
	roomHandler := handler.NewRoomHandler(roomService)
	scheduleHandler := handler.NewScheduleHandler(scheduleService)
	slotHandler := handler.NewSlotHandler(slotService)
	bookingHandler := handler.NewBookingHandler(bookingService)

	authMiddleware := middleware.NewAuthMiddleware(authService)

	r := gin.Default()

	r.GET("/_info", handler.InfoHandler)
	r.POST("/dummyLogin", authHandler.DummyLogin)

	api := r.Group("/")
	api.Use(authMiddleware.RequireAuth())
	{
		api.POST("/rooms/create", middleware.RequireAdmin(), roomHandler.Create)
		api.POST("/rooms/:roomId/schedule/create", middleware.RequireAdmin(), scheduleHandler.CreateSchedule)
		api.GET("/rooms/:roomId/slots/list", slotHandler.GetAvailableSlots)
		api.POST("/bookings/create", middleware.RequireUser(), bookingHandler.CreateBooking)
		api.POST("/bookings/:bookingId/cancel", middleware.RequireUser(), bookingHandler.CancelBooking)
		api.GET("/bookings/my", middleware.RequireUser(), bookingHandler.GetMyBookings)
	}

	return r
}

func getAuthToken(t *testing.T, router *gin.Engine, role string) string {
	body := map[string]string{"role": role}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	token, ok := response["token"].(string)
	require.True(t, ok)
	require.NotEmpty(t, token)

	return token
}

func TestIntegration_CreateRoomScheduleBooking(t *testing.T) {
	setupTestDB(t)
	router := setupTestRouter(t)

	adminToken := getAuthToken(t, router, "admin")

	roomReq := map[string]interface{}{
		"name":        "Integration Test Room",
		"description": "Room for integration test",
		"capacity":    10,
	}
	roomJSON, _ := json.Marshal(roomReq)

	req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBuffer(roomJSON))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var roomResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &roomResponse)
	require.NoError(t, err)
	room, ok := roomResponse["room"].(map[string]interface{})
	require.True(t, ok, "room field not found in response")
	roomID, ok := room["id"].(string)
	require.True(t, ok, "room id not found")

	scheduleReq := map[string]interface{}{
		"daysOfWeek": []int{1, 2, 3, 4, 5},
		"startTime":  "09:00",
		"endTime":    "18:00",
	}
	scheduleJSON, _ := json.Marshal(scheduleReq)

	req = httptest.NewRequest(http.MethodPost, "/rooms/"+roomID+"/schedule/create", bytes.NewBuffer(scheduleJSON))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var scheduleResponse map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &scheduleResponse)
	require.NoError(t, err)
	schedule, ok := scheduleResponse["schedule"].(map[string]interface{})
	require.True(t, ok, "schedule field not found in response")
	assert.Equal(t, roomID, schedule["roomId"])

	userToken := getAuthToken(t, router, "user")

	time.Sleep(500 * time.Millisecond)

	date := time.Now().Format("2006-01-02")
	req = httptest.NewRequest(http.MethodGet, "/rooms/"+roomID+"/slots/list?date="+date, nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var slotsResponse map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &slotsResponse)
	require.NoError(t, err)

	slots, ok := slotsResponse["slots"].([]interface{})
	require.True(t, ok, "slots field not found or not an array")
	require.NotEmpty(t, slots, "No slots available for today")

	slot := slots[0].(map[string]interface{})
	slotID, ok := slot["id"].(string)
	require.True(t, ok, "slot id not found")

	bookingReq := map[string]interface{}{
		"slotId": slotID,
	}
	bookingJSON, _ := json.Marshal(bookingReq)

	req = httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewBuffer(bookingJSON))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var bookingResponse map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &bookingResponse)
	require.NoError(t, err)
	booking, ok := bookingResponse["booking"].(map[string]interface{})
	require.True(t, ok, "booking field not found in response")
	assert.Equal(t, slotID, booking["slotId"])
	assert.Equal(t, "active", booking["status"])

	req = httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var myBookingsResponse map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &myBookingsResponse)
	require.NoError(t, err)
	myBookings, ok := myBookingsResponse["bookings"].([]interface{})
	require.True(t, ok, "bookings field not found in response")
	assert.Len(t, myBookings, 1)

	bookingID, ok := booking["id"].(string)
	require.True(t, ok, "booking id not found")
	assert.Equal(t, bookingID, myBookings[0].(map[string]interface{})["id"])

	t.Log("Integration test passed: create room → create schedule → create booking")
}

func TestIntegration_CancelBooking(t *testing.T) {
	setupTestDB(t)
	router := setupTestRouter(t)

	adminToken := getAuthToken(t, router, "admin")

	roomReq := map[string]interface{}{
		"name":        "Cancel Test Room",
		"description": "Room for cancel test",
		"capacity":    5,
	}
	roomJSON, _ := json.Marshal(roomReq)

	req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBuffer(roomJSON))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var roomResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &roomResponse)
	require.NoError(t, err)
	room, ok := roomResponse["room"].(map[string]interface{})
	require.True(t, ok, "room field not found")
	roomID, ok := room["id"].(string)
	require.True(t, ok, "room id not found")

	scheduleReq := map[string]interface{}{
		"daysOfWeek": []int{1, 2, 3, 4, 5},
		"startTime":  "10:00",
		"endTime":    "12:00",
	}
	scheduleJSON, _ := json.Marshal(scheduleReq)

	req = httptest.NewRequest(http.MethodPost, "/rooms/"+roomID+"/schedule/create", bytes.NewBuffer(scheduleJSON))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	userToken := getAuthToken(t, router, "user")

	time.Sleep(500 * time.Millisecond)

	date := time.Now().Format("2006-01-02")
	req = httptest.NewRequest(http.MethodGet, "/rooms/"+roomID+"/slots/list?date="+date, nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var slotsResponse map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &slotsResponse)
	require.NoError(t, err)

	slots, ok := slotsResponse["slots"].([]interface{})
	require.True(t, ok, "slots field not found or not an array")
	require.NotEmpty(t, slots, "No slots available")

	slot := slots[0].(map[string]interface{})
	slotID, ok := slot["id"].(string)
	require.True(t, ok, "slot id not found")

	bookingReq := map[string]interface{}{
		"slotId": slotID,
	}
	bookingJSON, _ := json.Marshal(bookingReq)

	req = httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewBuffer(bookingJSON))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var bookingResponse map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &bookingResponse)
	require.NoError(t, err)
	booking, ok := bookingResponse["booking"].(map[string]interface{})
	require.True(t, ok, "booking field not found")
	bookingID, ok := booking["id"].(string)
	require.True(t, ok, "booking id not found")
	assert.Equal(t, "active", booking["status"])

	req = httptest.NewRequest(http.MethodPost, "/bookings/"+bookingID+"/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var cancelResponse map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &cancelResponse)
	require.NoError(t, err)
	canceledBooking, ok := cancelResponse["booking"].(map[string]interface{})
	require.True(t, ok, "booking field not found in cancel response")
	assert.Equal(t, "cancelled", canceledBooking["status"])

	req = httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var myBookingsResponse map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &myBookingsResponse)
	require.NoError(t, err)
	myBookings, ok := myBookingsResponse["bookings"].([]interface{})
	require.True(t, ok, "bookings field not found")

	for _, b := range myBookings {
		bMap := b.(map[string]interface{})
		assert.NotEqual(t, bookingID, bMap["id"], "Cancelled booking should not appear in my bookings")
	}

	req = httptest.NewRequest(http.MethodPost, "/bookings/"+bookingID+"/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	err = json.Unmarshal(w.Body.Bytes(), &cancelResponse)
	require.NoError(t, err)
	canceledBooking, ok = cancelResponse["booking"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "cancelled", canceledBooking["status"])

	t.Log("Integration test passed: cancel booking scenario")
}
