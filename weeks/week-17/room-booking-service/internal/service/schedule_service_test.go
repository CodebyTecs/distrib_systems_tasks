package service

import (
	"context"
	"testing"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

type fakeScheduleRepository struct {
	schedules map[string]domain.Schedule
}

func (f *fakeScheduleRepository) Create(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error) {
	if f.schedules == nil {
		f.schedules = make(map[string]domain.Schedule)
	}
	if _, ok := f.schedules[schedule.RoomID]; ok {
		return domain.Schedule{}, domain.ErrScheduleExists
	}
	f.schedules[schedule.RoomID] = schedule
	return schedule, nil
}

func (f *fakeScheduleRepository) GetByRoomID(ctx context.Context, roomID string) (domain.Schedule, error) {
	s, ok := f.schedules[roomID]
	if !ok {
		return domain.Schedule{}, domain.ErrNotFound
	}
	return s, nil
}

func TestScheduleServiceCreateValidation(t *testing.T) {
	repo := &fakeScheduleRepository{}
	rooms := &fakeRoomRepository{exists: true}
	svc := NewScheduleService(repo, rooms)

	_, err := svc.Create(context.Background(), domain.Schedule{RoomID: "bad", DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "10:00"})
	if err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid room id")
	}

	_, err = svc.Create(context.Background(), domain.Schedule{RoomID: "11111111-1111-4111-8111-111111111111", DaysOfWeek: []int{8}, StartTime: "09:00", EndTime: "10:00"})
	if err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid days")
	}

	_, err = svc.Create(context.Background(), domain.Schedule{RoomID: "11111111-1111-4111-8111-111111111111", DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "09:10"})
	if err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid time")
	}
}

func TestScheduleServiceCreateRoomNotFound(t *testing.T) {
	repo := &fakeScheduleRepository{}
	rooms := &fakeRoomRepository{exists: false}
	svc := NewScheduleService(repo, rooms)

	_, err := svc.Create(context.Background(), domain.Schedule{RoomID: "11111111-1111-4111-8111-111111111111", DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "10:00"})
	if err != domain.ErrRoomNotFound {
		t.Fatalf("expected room not found")
	}
}

func TestScheduleServiceCreateSuccessAndDuplicate(t *testing.T) {
	repo := &fakeScheduleRepository{}
	rooms := &fakeRoomRepository{exists: true}
	svc := NewScheduleService(repo, rooms)

	s, err := svc.Create(context.Background(), domain.Schedule{RoomID: "11111111-1111-4111-8111-111111111111", DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "10:00"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.ID == "" {
		t.Fatalf("expected generated schedule id")
	}

	_, err = svc.Create(context.Background(), domain.Schedule{RoomID: "11111111-1111-4111-8111-111111111111", DaysOfWeek: []int{2}, StartTime: "09:00", EndTime: "10:00"})
	if err != domain.ErrScheduleExists {
		t.Fatalf("expected duplicate error")
	}
}
