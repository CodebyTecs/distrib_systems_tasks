package service

import (
	"context"
	"testing"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

type fakeRoomRepository struct {
	created []domain.Room
	rooms   []domain.Room
	exists  bool
}

func (f *fakeRoomRepository) Create(ctx context.Context, room domain.Room) (domain.Room, error) {
	f.created = append(f.created, room)
	return room, nil
}

func (f *fakeRoomRepository) List(ctx context.Context) ([]domain.Room, error) {
	return f.rooms, nil
}

func (f *fakeRoomRepository) Exists(ctx context.Context, roomID string) (bool, error) {
	return f.exists, nil
}

func TestRoomServiceCreateSuccess(t *testing.T) {
	repo := &fakeRoomRepository{}
	svc := NewRoomService(repo)

	capacity := 4
	room, err := svc.Create(context.Background(), domain.Room{Name: "Alpha", Capacity: &capacity})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if room.ID == "" {
		t.Fatalf("expected generated id")
	}
	if room.CreatedAt == nil {
		t.Fatalf("expected createdAt")
	}
}

func TestRoomServiceCreateInvalid(t *testing.T) {
	repo := &fakeRoomRepository{}
	svc := NewRoomService(repo)

	if _, err := svc.Create(context.Background(), domain.Room{Name: "   "}); err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid request for empty name")
	}

	zero := 0
	if _, err := svc.Create(context.Background(), domain.Room{Name: "A", Capacity: &zero}); err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid request for capacity")
	}
}

func TestRoomServiceList(t *testing.T) {
	repo := &fakeRoomRepository{rooms: []domain.Room{{ID: "1", Name: "A"}}}
	svc := NewRoomService(repo)

	rooms, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rooms) != 1 {
		t.Fatalf("expected 1 room")
	}
}
