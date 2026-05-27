package ports

import (
	"context"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

type RoomRepository interface {
	Create(ctx context.Context, room domain.Room) (domain.Room, error)
	List(ctx context.Context) ([]domain.Room, error)
	Exists(ctx context.Context, roomID string) (bool, error)
}

type ScheduleRepository interface {
	Create(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error)
	GetByRoomID(ctx context.Context, roomID string) (domain.Schedule, error)
}

type SlotRepository interface {
	ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]domain.Slot, error)
	GetByID(ctx context.Context, slotID string) (domain.Slot, error)
}

type BookingRepository interface {
	Create(ctx context.Context, booking domain.Booking) (domain.Booking, error)
	Cancel(ctx context.Context, bookingID, userID string) (domain.Booking, error)
	ListAll(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error)
	ListMyFuture(ctx context.Context, userID string, now time.Time) ([]domain.Booking, error)
}

type UserRepository interface {
	Create(ctx context.Context, user domain.User) (domain.User, error)
	GetByEmail(ctx context.Context, email string) (domain.User, error)
}
