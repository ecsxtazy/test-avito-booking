package server

import (
	"booking/internal/config"
	"booking/internal/handler"
	"booking/internal/middleware"
	"booking/internal/repository"
	"booking/internal/service"
	"context"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	db, err := pgxpool.New(context.Background(), os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, config.JWT_SECRET)

	AuthHandler := handler.NewAuthHandler(authService)
	AuthMiddleware := middleware.NewAuthMiddleware(authService)

	r := gin.Default()
	r.POST("/login", AuthHandler.Login)
	r.POST("/register", AuthHandler.Register)
	r.POST("/dummyLogin", AuthHandler.DummyLogin)
	protected := r.Group("/api")
	protected.Use(AuthMiddleware.RequireAuth())

	r.Run()
}
