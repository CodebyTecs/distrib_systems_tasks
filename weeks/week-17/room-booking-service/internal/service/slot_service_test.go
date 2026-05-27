package service

import (
	"context"
	"testing"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

type fakeSlotRepository struct {
	date  time.Time
	slots []domain.Slot
	err   error
}

func (f *fakeSlotRepository) ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]domain.Slot, error) {
	f.date = date
	if f.err != nil {
		return nil, f.err
	}
	return f.slots, nil
}

func (f *fakeSlotRepository) GetByID(ctx context.Context, slotID string) (domain.Slot, error) {
	return domain.Slot{}, domain.ErrSlotNotFound
}

func TestSlotServiceListAvailable(t *testing.T) {
	repo := &fakeSlotRepository{slots: []domain.Slot{{ID: "1"}}}
	rooms := &fakeRoomRepository{exists: true}
	svc := NewSlotService(repo, rooms)

	date := time.Now().UTC()
	slots, err := svc.ListAvailable(context.Background(), "11111111-1111-4111-8111-111111111111", date)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(slots) != 1 {
		t.Fatalf("expected slots")
	}
	if repo.date.Hour() != 0 || repo.date.Minute() != 0 {
		t.Fatalf("expected normalized date")
	}
}

func TestSlotServiceValidation(t *testing.T) {
	repo := &fakeSlotRepository{}
	rooms := &fakeRoomRepository{exists: true}
	svc := NewSlotService(repo, rooms)

	_, err := svc.ListAvailable(context.Background(), "bad", time.Now())
	if err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid request")
	}

	rooms.exists = false
	_, err = svc.ListAvailable(context.Background(), "11111111-1111-4111-8111-111111111111", time.Now())
	if err != domain.ErrRoomNotFound {
		t.Fatalf("expected room not found")
	}
}
