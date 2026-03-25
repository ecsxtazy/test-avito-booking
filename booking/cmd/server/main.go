package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"booking/internal/config"
	"booking/internal/handler"
	"booking/internal/middleware"
	"booking/internal/migrate"
	"booking/internal/repository"
	"booking/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL is required")
	}

	db, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err := db.Ping(context.Background()); err != nil {
		log.Fatal("Failed to ping database:", err)
	}
	if err := migrate.RunMigrations(context.Background(), db); err != nil {
		log.Fatal("Migration failed:", err)
	}
	log.Println("Database connected")

	userRepo := repository.NewUserRepository(db)
	roomRepo := repository.NewRoomRepository(db)
	scheduleRepo := repository.NewScheduleRepository(db)
	slotRepo := repository.NewSlotRepository(db)
	bookingRepo := repository.NewBookingRepository(db)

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

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	r.GET("/_info", handler.InfoHandler)

	r.POST("/login", authHandler.Login)
	r.POST("/register", authHandler.Register)
	r.POST("/dummyLogin", authHandler.DummyLogin)

	api := r.Group("/")
	api.Use(authMiddleware.RequireAuth())
	{
		api.GET("/rooms/list", roomHandler.GetAll)
		api.POST("/rooms/create", middleware.RequireAdmin(), roomHandler.Create)

		api.POST("/rooms/:roomId/schedule/create", middleware.RequireAdmin(), scheduleHandler.CreateSchedule)

		api.GET("/rooms/:roomId/slots/list", slotHandler.GetAvailableSlots)

		api.POST("/bookings/create", middleware.RequireUser(), bookingHandler.CreateBooking)
		api.GET("/bookings/my", middleware.RequireUser(), bookingHandler.GetMyBookings)
		api.POST("/bookings/:bookingId/cancel", middleware.RequireUser(), bookingHandler.CancelBooking)
		api.GET("/bookings/list", middleware.RequireAdmin(), bookingHandler.GetAllBookings)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		log.Printf("Server starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	db.Close()
	log.Println("Server exited properly")
}
