package memory

import (
	"context"
	"sync"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

type ScheduleRepository struct {
	mu              sync.RWMutex
	schedulesByRoom map[string]domain.Schedule
}

func NewScheduleRepository() *ScheduleRepository {
	return &ScheduleRepository{schedulesByRoom: make(map[string]domain.Schedule)}
}

func (r *ScheduleRepository) Create(_ context.Context, schedule domain.Schedule) (domain.Schedule, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.schedulesByRoom[schedule.RoomID]; exists {
		return domain.Schedule{}, domain.ErrScheduleExists
	}

	r.schedulesByRoom[schedule.RoomID] = schedule
	return schedule, nil
}

func (r *ScheduleRepository) GetByRoomID(_ context.Context, roomID string) (domain.Schedule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	schedule, ok := r.schedulesByRoom[roomID]
	if !ok {
		return domain.Schedule{}, domain.ErrNotFound
	}

	return schedule, nil
}
