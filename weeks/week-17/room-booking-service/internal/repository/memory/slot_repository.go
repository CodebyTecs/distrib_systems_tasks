package memory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/ports"
	"github.com/CodebyTecs/room-booking-service/pkg/uid"
)

type SlotRepository struct {
	mu          sync.RWMutex
	schedules   ports.ScheduleRepository
	bookings    *BookingRepository
	slotsByID   map[string]domain.Slot
	slotIDByKey map[string]string
}

func NewSlotRepository(schedules ports.ScheduleRepository) *SlotRepository {
	return &SlotRepository{
		schedules:   schedules,
		slotsByID:   make(map[string]domain.Slot),
		slotIDByKey: make(map[string]string),
	}
}

func (r *SlotRepository) SetBookingRepository(bookings *BookingRepository) {
	r.bookings = bookings
}

func (r *SlotRepository) ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]domain.Slot, error) {
	schedule, err := r.schedules.GetByRoomID(ctx, roomID)
	if err != nil {
		if err == domain.ErrNotFound {
			return []domain.Slot{}, nil
		}
		return nil, err
	}

	if !isDayEnabled(schedule.DaysOfWeek, date.Weekday()) {
		return []domain.Slot{}, nil
	}

	slots, err := r.ensureDaySlots(roomID, date, schedule.StartTime, schedule.EndTime)
	if err != nil {
		return nil, err
	}

	if r.bookings == nil {
		return slots, nil
	}

	available := make([]domain.Slot, 0, len(slots))
	for _, slot := range slots {
		if r.bookings.IsSlotBooked(slot.ID) {
			continue
		}
		available = append(available, slot)
	}

	return available, nil
}

func (r *SlotRepository) GetByID(_ context.Context, slotID string) (domain.Slot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	slot, ok := r.slotsByID[slotID]
	if !ok {
		return domain.Slot{}, domain.ErrSlotNotFound
	}
	return slot, nil
}

func (r *SlotRepository) ensureDaySlots(roomID string, date time.Time, startText, endText string) ([]domain.Slot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)

	startPart, err := time.Parse("15:04", startText)
	if err != nil {
		return nil, err
	}
	endPart, err := time.Parse("15:04", endText)
	if err != nil {
		return nil, err
	}

	start := time.Date(startOfDay.Year(), startOfDay.Month(), startOfDay.Day(), startPart.Hour(), startPart.Minute(), 0, 0, time.UTC)
	end := time.Date(startOfDay.Year(), startOfDay.Month(), startOfDay.Day(), endPart.Hour(), endPart.Minute(), 0, 0, time.UTC)

	slots := make([]domain.Slot, 0)
	for current := start; current.Before(end); current = current.Add(30 * time.Minute) {
		next := current.Add(30 * time.Minute)
		if next.After(end) {
			break
		}

		key := slotKey(roomID, current, next)
		slotID, ok := r.slotIDByKey[key]
		if !ok {
			slotID, err = uid.NewUUID()
			if err != nil {
				return nil, err
			}
			r.slotIDByKey[key] = slotID
			r.slotsByID[slotID] = domain.Slot{
				ID:     slotID,
				RoomID: roomID,
				Start:  current,
				End:    next,
			}
		}

		slots = append(slots, r.slotsByID[slotID])
	}

	return slots, nil
}

func isDayEnabled(days []int, weekday time.Weekday) bool {
	target := dayNumber(weekday)
	for _, day := range days {
		if day == target {
			return true
		}
	}
	return false
}

func dayNumber(weekday time.Weekday) int {
	if weekday == time.Sunday {
		return 7
	}
	return int(weekday)
}

func slotKey(roomID string, start, end time.Time) string {
	return fmt.Sprintf("%s|%s|%s", roomID, start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339))
}
