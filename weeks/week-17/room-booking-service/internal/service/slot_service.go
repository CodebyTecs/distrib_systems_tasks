package service

import (
	"context"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/ports"
	"github.com/CodebyTecs/room-booking-service/pkg/uid"
)

type SlotService struct {
	slots ports.SlotRepository
	rooms ports.RoomRepository
}

func NewSlotService(slots ports.SlotRepository, rooms ports.RoomRepository) *SlotService {
	return &SlotService{slots: slots, rooms: rooms}
}

func (s *SlotService) ListAvailable(ctx context.Context, roomID string, date time.Time) ([]domain.Slot, error) {
	if !uid.IsValidUUID(roomID) {
		return nil, domain.ErrInvalidRequest
	}

	exists, err := s.rooms.Exists(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.ErrRoomNotFound
	}

	targetDate := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	return s.slots.ListAvailableByRoomAndDate(ctx, roomID, targetDate)
}
