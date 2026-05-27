package postgres

import (
	"context"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/lib/pq"
)

type ScheduleRepository struct {
	store *Store
}

func NewScheduleRepository(store *Store) *ScheduleRepository {
	return &ScheduleRepository{store: store}
}

func (r *ScheduleRepository) Create(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error) {
	days := make([]int64, 0, len(schedule.DaysOfWeek))
	for _, day := range schedule.DaysOfWeek {
		days = append(days, int64(day))
	}

	var saved domain.Schedule
	var daysRaw pq.Int64Array
	err := r.store.DB.QueryRowContext(ctx,
		`INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, room_id, days_of_week, start_time, end_time`,
		schedule.ID,
		schedule.RoomID,
		pq.Array(days),
		schedule.StartTime,
		schedule.EndTime,
	).Scan(&saved.ID, &saved.RoomID, &daysRaw, &saved.StartTime, &saved.EndTime)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Schedule{}, domain.ErrScheduleExists
		}
		return domain.Schedule{}, err
	}

	saved.DaysOfWeek = make([]int, 0, len(daysRaw))
	for _, day := range daysRaw {
		saved.DaysOfWeek = append(saved.DaysOfWeek, int(day))
	}

	return saved, nil
}

func (r *ScheduleRepository) GetByRoomID(ctx context.Context, roomID string) (domain.Schedule, error) {
	var schedule domain.Schedule
	var daysRaw pq.Int64Array
	err := r.store.DB.QueryRowContext(ctx,
		`SELECT id, room_id, days_of_week, start_time, end_time
		 FROM schedules
		 WHERE room_id = $1`,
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
