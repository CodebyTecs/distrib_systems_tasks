package memory

import (
	"context"
	"sort"
	"sync"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

type RoomRepository struct {
	mu    sync.RWMutex
	rooms map[string]domain.Room
}

func NewRoomRepository() *RoomRepository {
	return &RoomRepository{rooms: make(map[string]domain.Room)}
}

func (r *RoomRepository) Create(_ context.Context, room domain.Room) (domain.Room, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.rooms[room.ID] = room
	return room, nil
}

func (r *RoomRepository) List(_ context.Context) ([]domain.Room, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Room, 0, len(r.rooms))
	for _, room := range r.rooms {
		result = append(result, room)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].CreatedAt == nil && result[j].CreatedAt == nil {
			return result[i].ID < result[j].ID
		}
		if result[i].CreatedAt == nil {
			return false
		}
		if result[j].CreatedAt == nil {
			return true
		}
		if result[i].CreatedAt.Equal(*result[j].CreatedAt) {
			return result[i].ID < result[j].ID
		}
		return result[i].CreatedAt.Before(*result[j].CreatedAt)
	})

	return result, nil
}

func (r *RoomRepository) Exists(_ context.Context, roomID string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, ok := r.rooms[roomID]
	return ok, nil
}
