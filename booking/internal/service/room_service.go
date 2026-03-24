package service

import (
	appErrors "booking/internal/errorsMsg"
	"booking/internal/models"
	"booking/internal/repository"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type RoomService interface {
	Create(ctx context.Context, request models.RoomRequest) (*models.Room, error)
	GetAll(ctx context.Context) ([]models.Room, error)
}

type roomService struct {
	roomRepo repository.RoomRepository
}

func NewRoomService(repo repository.RoomRepository) *roomService {
	return &roomService{
		roomRepo: repo,
	}
}

func (s *roomService) Create(ctx context.Context, request models.RoomRequest) (*models.Room, error) {
	if request.Name == "" {
		return nil, appErrors.ErrInvalidRequest
	}
	now := time.Now()
	room := &models.Room{
		Id:          uuid.New(),
		Name:        request.Name,
		Description: request.Description,
		Capacity:    request.Capacity,
		CreatedAt:   &now,
	}
	if err := s.roomRepo.Create(ctx, room); err != nil {
		if errors.Is(err, appErrors.ErrRoomAlreadyExists) {
			return nil, appErrors.ErrInvalidRequest
		}
		return nil, appErrors.ErrInternalError
	}
	return room, nil
}

func (s *roomService) GetAll(ctx context.Context) ([]models.Room, error) {
	rooms, err := s.roomRepo.GetAll(ctx)
	if err != nil {
		return nil, appErrors.ErrInternalError
	}
	return rooms, nil
}
