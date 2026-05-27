package memory

import (
	"context"
	"testing"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

func ptrTime(t time.Time) *time.Time {
	return &t
}

func TestRoomRepositoryCreateListExists(t *testing.T) {
	repo := NewRoomRepository()
	ctx := context.Background()

	t1 := time.Now().UTC().Add(-time.Hour)
	t2 := time.Now().UTC()

	room1 := domain.Room{ID: "11111111-1111-4111-8111-111111111111", Name: "A", CreatedAt: ptrTime(t1)}
	room2 := domain.Room{ID: "22222222-2222-4222-8222-222222222222", Name: "B", CreatedAt: ptrTime(t2)}

	_, _ = repo.Create(ctx, room2)
	_, _ = repo.Create(ctx, room1)

	rooms, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rooms) != 2 {
		t.Fatalf("expected 2 rooms")
	}
	if rooms[0].ID != room1.ID {
		t.Fatalf("expected sorted rooms by createdAt")
	}

	exists, err := repo.Exists(ctx, room1.ID)
	if err != nil || !exists {
		t.Fatalf("expected room to exist")
	}
}

func TestScheduleRepositoryCreateAndGet(t *testing.T) {
	repo := NewScheduleRepository()
	ctx := context.Background()

	schedule := domain.Schedule{ID: "s1", RoomID: "11111111-1111-4111-8111-111111111111", DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "10:00"}
	_, err := repo.Create(ctx, schedule)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = repo.Create(ctx, schedule)
	if err != domain.ErrScheduleExists {
		t.Fatalf("expected schedule exists error")
	}

	stored, err := repo.GetByRoomID(ctx, schedule.RoomID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stored.ID != schedule.ID {
		t.Fatalf("unexpected schedule")
	}
}

func TestSlotAndBookingRepositoriesFlow(t *testing.T) {
	ctx := context.Background()
	schedules := NewScheduleRepository()
	slots := NewSlotRepository(schedules)
	bookings := NewBookingRepository()
	slots.SetBookingRepository(bookings)
	bookings.SetSlotRepository(slots)

	roomID := "11111111-1111-4111-8111-111111111111"
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	yesterday := today.AddDate(0, 0, -1)
	tomorrow := today.AddDate(0, 0, 1)

	days := []int{1, 2, 3, 4, 5, 6, 7}
	_, err := schedules.Create(ctx, domain.Schedule{ID: "sch", RoomID: roomID, DaysOfWeek: days, StartTime: "09:00", EndTime: "10:00"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	emptySlots, err := slots.ListAvailableByRoomAndDate(ctx, "22222222-2222-4222-8222-222222222222", tomorrow)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(emptySlots) != 0 {
		t.Fatalf("expected empty slots for room without schedule")
	}

	tomorrowSlots, err := slots.ListAvailableByRoomAndDate(ctx, roomID, tomorrow)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tomorrowSlots) != 2 {
		t.Fatalf("expected 2 slots")
	}

	userID := "00000000-0000-4000-8000-000000000002"
	createdAt := now
	booking := domain.Booking{ID: "b1", SlotID: tomorrowSlots[0].ID, UserID: userID, Status: domain.BookingStatusActive, CreatedAt: &createdAt}
	_, err = bookings.Create(ctx, booking)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = bookings.Create(ctx, booking)
	if err != domain.ErrSlotBooked {
		t.Fatalf("expected slot booked error")
	}

	availableAfterBooking, err := slots.ListAvailableByRoomAndDate(ctx, roomID, tomorrow)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(availableAfterBooking) != 1 {
		t.Fatalf("expected 1 available slot")
	}

	cancelled, err := bookings.Cancel(ctx, booking.ID, userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cancelled.Status != domain.BookingStatusCancelled {
		t.Fatalf("expected cancelled status")
	}

	cancelledAgain, err := bookings.Cancel(ctx, booking.ID, userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cancelledAgain.Status != domain.BookingStatusCancelled {
		t.Fatalf("expected idempotent cancel")
	}

	_, err = bookings.Cancel(ctx, "missing", userID)
	if err != domain.ErrBookingNotFound {
		t.Fatalf("expected booking not found")
	}

	list, total, err := bookings.ListAll(ctx, 1, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total < 1 || len(list) < 1 {
		t.Fatalf("expected booking list")
	}

	pastSlots, err := slots.ListAvailableByRoomAndDate(ctx, roomID, yesterday)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pastSlots) == 0 {
		t.Fatalf("expected past slots")
	}

	pastCreatedAt := now.Add(-time.Minute)
	_, err = bookings.Create(ctx, domain.Booking{ID: "b2", SlotID: pastSlots[0].ID, UserID: userID, Status: domain.BookingStatusActive, CreatedAt: &pastCreatedAt})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	myFuture, err := bookings.ListMyFuture(ctx, userID, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(myFuture) != 1 {
		t.Fatalf("expected only future booking")
	}
}
