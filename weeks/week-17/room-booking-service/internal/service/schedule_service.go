package service

import (
	"context"
	"strings"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/ports"
	"github.com/CodebyTecs/room-booking-service/pkg/uid"
)

type ScheduleService struct {
	schedules ports.ScheduleRepository
	rooms     ports.RoomRepository
}

func NewScheduleService(schedules ports.ScheduleRepository, rooms ports.RoomRepository) *ScheduleService {
	return &ScheduleService{schedules: schedules, rooms: rooms}
}

func (s *ScheduleService) Create(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error) {
	if !uid.IsValidUUID(schedule.RoomID) {
		return domain.Schedule{}, domain.ErrInvalidRequest
	}

	if !validDays(schedule.DaysOfWeek) {
		return domain.Schedule{}, domain.ErrInvalidRequest
	}

	if !validTimeRange(schedule.StartTime, schedule.EndTime) {
		return domain.Schedule{}, domain.ErrInvalidRequest
	}

	exists, err := s.rooms.Exists(ctx, schedule.RoomID)
	if err != nil {
		return domain.Schedule{}, err
	}
	if !exists {
		return domain.Schedule{}, domain.ErrRoomNotFound
	}

	id, err := uid.NewUUID()
	if err != nil {
		return domain.Schedule{}, err
	}
	schedule.ID = id

	return s.schedules.Create(ctx, schedule)
}

func validDays(days []int) bool {
	if len(days) == 0 {
		return false
	}

	seen := make(map[int]struct{}, len(days))
	for _, day := range days {
		if day < 1 || day > 7 {
			return false
		}
		if _, ok := seen[day]; ok {
			return false
		}
		seen[day] = struct{}{}
	}

	return true
}

func validTimeRange(start, end string) bool {
	start = strings.TrimSpace(start)
	end = strings.TrimSpace(end)
	if start == "" || end == "" {
		return false
	}

	startTime, err := time.Parse("15:04", start)
	if err != nil {
		return false
	}
	endTime, err := time.Parse("15:04", end)
	if err != nil {
		return false
	}

	delta := endTime.Sub(startTime)
	if delta <= 0 {
		return false
	}
	if delta < 30*time.Minute {
		return false
	}
	if delta%(30*time.Minute) != 0 {
		return false
	}

	return true
}
