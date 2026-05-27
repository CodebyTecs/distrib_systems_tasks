package postgres

import (
	"context"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/pkg/uid"
	"github.com/lib/pq"
)

type SlotRepository struct {
	store *Store
}

func NewSlotRepository(store *Store) *SlotRepository {
	return &SlotRepository{store: store}
}

func (r *SlotRepository) ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]domain.Slot, error) {
	schedule, err := r.getSchedule(ctx, roomID)
	if err != nil {
		if err == domain.ErrNotFound {
			return []domain.Slot{}, nil
		}
		return nil, err
	}

	if !scheduleDayEnabled(schedule.DaysOfWeek, date.Weekday()) {
		return []domain.Slot{}, nil
	}

	if err := r.ensureSlots(ctx, roomID, date, schedule.StartTime, schedule.EndTime); err != nil {
		return nil, err
	}

	startDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endDay := startDay.Add(24 * time.Hour)

	rows, err := r.store.DB.QueryContext(ctx,
		`SELECT s.id, s.room_id, s.start_at, s.end_at
		 FROM slots s
		 LEFT JOIN bookings b ON b.slot_id = s.id AND b.status = 'active'
		 WHERE s.room_id = $1
		   AND s.start_at >= $2
		   AND s.start_at < $3
		   AND b.id IS NULL
		 ORDER BY s.start_at ASC`,
		roomID,
		startDay,
		endDay,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	slots := make([]domain.Slot, 0)
	for rows.Next() {
		var slot domain.Slot
		if err := rows.Scan(&slot.ID, &slot.RoomID, &slot.Start, &slot.End); err != nil {
			return nil, err
		}
		slots = append(slots, slot)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return slots, nil
}

func (r *SlotRepository) GetByID(ctx context.Context, slotID string) (domain.Slot, error) {
	var slot domain.Slot
	err := r.store.DB.QueryRowContext(ctx,
		`SELECT id, room_id, start_at, end_at FROM slots WHERE id = $1`,
		slotID,
	).Scan(&slot.ID, &slot.RoomID, &slot.Start, &slot.End)
	if err != nil {
		if isNoRows(err) {
			return domain.Slot{}, domain.ErrSlotNotFound
		}
		return domain.Slot{}, err
	}

	return slot, nil
}

func (r *SlotRepository) getSchedule(ctx context.Context, roomID string) (domain.Schedule, error) {
	var schedule domain.Schedule
	var daysRaw pq.Int64Array
	err := r.store.DB.QueryRowContext(ctx,
		`SELECT id, room_id, days_of_week, start_time, end_time FROM schedules WHERE room_id = $1`,
		roomID,
	).Scan(&schedule.ID, &schedule.RoomID, &daysRaw, &schedule.StartTime, &schedule.EndTime)
	if err != nil {
		if isNoRows(err) {
			return domain.Schedule{}, domain.ErrNotFound
		}
		return domain.Schedule{}, err
	}

	schedule.DaysOfWeek = make([]int, 0, len(daysRaw))
	for _, day := range daysRaw {
		schedule.DaysOfWeek = append(schedule.DaysOfWeek, int(day))
	}

	return schedule, nil
}

func (r *SlotRepository) ensureSlots(ctx context.Context, roomID string, date time.Time, startText string, endText string) error {
	startPart, err := time.Parse("15:04", startText)
	if err != nil {
		return err
	}
	endPart, err := time.Parse("15:04", endText)
	if err != nil {
		return err
	}

	start := time.Date(date.Year(), date.Month(), date.Day(), startPart.Hour(), startPart.Minute(), 0, 0, time.UTC)
	end := time.Date(date.Year(), date.Month(), date.Day(), endPart.Hour(), endPart.Minute(), 0, 0, time.UTC)

	for current := start; current.Before(end); current = current.Add(30 * time.Minute) {
		next := current.Add(30 * time.Minute)
		if next.After(end) {
			break
		}

		slotID := uid.DeterministicSlotUUID(roomID, current, next)
		if _, err := r.store.DB.ExecContext(ctx,
			`INSERT INTO slots (id, room_id, start_at, end_at)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (room_id, start_at, end_at) DO NOTHING`,
			slotID,
			roomID,
			current,
			next,
		); err != nil {
			return err
		}
	}

	return nil
}

func scheduleDayEnabled(days []int, weekday time.Weekday) bool {
	target := weekdayNumber(weekday)
	for _, day := range days {
		if day == target {
			return true
		}
	}
	return false
}

func weekdayNumber(weekday time.Weekday) int {
	if weekday == time.Sunday {
		return 7
	}
	return int(weekday)
}
