package ports

import (
	"context"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

type TokenService interface {
	Generate(userID string, role domain.Role) (string, error)
	Parse(token string) (userID string, role domain.Role, err error)
}

type Clock interface {
	NowUTC() time.Time
}

type ConferenceService interface {
	CreateLink(ctx context.Context, bookingID string) (string, error)
}

type BookingEventPublisher interface {
	PublishBookingCreated(ctx context.Context, booking domain.Booking) error
}
