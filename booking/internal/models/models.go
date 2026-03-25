package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

type Status string

const (
	StatusActive    Status = "active"
	StatusCancelled Status = "cancelled"
)

type User struct {
	Id           uuid.UUID  `json:"id"`
	Email        string     `json:"email"`
	HashPassword string     `json:"-"`
	Role         Role       `json:"role"`
	CreatedAt    *time.Time `json:"createdAt"`
}

type Room struct {
	Id          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	Capacity    *int       `json:"capacity"`
	CreatedAt   *time.Time `json:"createdAt"`
}

type Schedule struct {
	Id         uuid.UUID `json:"id"`
	RoomId     uuid.UUID `json:"roomId"`
	DaysOfWeek []int     `json:"daysOfWeek"`
	StartTime  time.Time `json:"startTime"`
	EndTime    time.Time `json:"endTime"`
}

type Slot struct {
	Id     uuid.UUID `json:"id"`
	RoomId uuid.UUID `json:"roomId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

type Booking struct {
	Id        uuid.UUID  `json:"id"`
	SlotId    uuid.UUID  `json:"slotId"`
	UserId    uuid.UUID  `json:"userId"`
	Status    Status     `json:"status"`
	CreatedAt *time.Time `json:"createdAt"`
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required,oneof=admin user"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type DummyLoginRequest struct {
	Role string `json:"role" binding:"required,oneof=admin user"`
}

type Claims struct {
	UserID uuid.UUID `json:"user_id"`
	Role   Role      `json:"role"`
	jwt.RegisteredClaims
}

type RoomRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

type ScheduleRequest struct {
	Id         uuid.UUID `json:"id"`
	RoomId     uuid.UUID `json:"roomId"`
	DaysOfWeek []int     `json:"daysOfWeek" binding:"required,dive,min=1,max=7"`
	StartTime  string    `json:"startTime" binding:"required"`
	EndTime    string    `json:"endTime" binding:"required"`
}

type CreateBookingRequest struct {
	Id                   uuid.UUID  `json:"id"`
	SlotId               uuid.UUID  `json:"slotId" binding:"required"`
	UserId               uuid.UUID  `json:"userId"`
	Status               Status     `json:"status"`
	CreatedAt            *time.Time `json:"createdAt"`
	CreateConferenceLink bool       `json:"createConferenceLink"`
}
