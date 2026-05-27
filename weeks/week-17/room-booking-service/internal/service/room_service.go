package service

import (
	"context"
	"strings"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/ports"
	"github.com/CodebyTecs/room-booking-service/pkg/uid"
)

type RoomService struct {
	rooms ports.RoomRepository
}

func NewRoomService(rooms ports.RoomRepository) *RoomService {
	return &RoomService{rooms: rooms}
}

func (s *RoomService) List(ctx context.Context) ([]domain.Room, error) {
	return s.rooms.List(ctx)
}

func (s *RoomService) Create(ctx context.Context, room domain.Room) (domain.Room, error) {
	room.Name = strings.TrimSpace(room.Name)
	if room.Name == "" {
		return domain.Room{}, domain.ErrInvalidRequest
	}
	if room.Capacity != nil && *room.Capacity <= 0 {
		return domain.Room{}, domain.ErrInvalidRequest
	}

	id, err := uid.NewUUID()
	if err != nil {
		return domain.Room{}, err
	}
	now := time.Now().UTC()
	room.ID = id
	room.CreatedAt = &now

	return s.rooms.Create(ctx, room)
}
