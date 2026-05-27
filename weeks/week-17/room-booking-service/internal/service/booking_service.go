package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/ports"
	"github.com/CodebyTecs/room-booking-service/pkg/uid"
)

type BookingService struct {
	bookings   ports.BookingRepository
	slots      ports.SlotRepository
	clock      ports.Clock
	conference ports.ConferenceService
	events     ports.BookingEventPublisher
}

func NewBookingService(bookings ports.BookingRepository, slots ports.SlotRepository, clock ports.Clock, conference ...ports.ConferenceService) *BookingService {
	var conferenceService ports.ConferenceService
	if len(conference) > 0 {
		conferenceService = conference[0]
	}

	return &BookingService{
		bookings:   bookings,
		slots:      slots,
		clock:      clock,
		conference: conferenceService,
	}
}

func (s *BookingService) SetEventPublisher(events ports.BookingEventPublisher) {
	s.events = events
}

func (s *BookingService) Create(ctx context.Context, userID string, slotID string, createConferenceLink bool) (domain.Booking, error) {
	if !uid.IsValidUUID(userID) || !uid.IsValidUUID(slotID) {
		return domain.Booking{}, domain.ErrInvalidRequest
	}

	slot, err := s.slots.GetByID(ctx, slotID)
	if err != nil {
		if err == domain.ErrSlotNotFound || err == domain.ErrNotFound {
			return domain.Booking{}, domain.ErrSlotNotFound
		}
		return domain.Booking{}, err
	}

	now := s.clock.NowUTC()
	if slot.Start.Before(now) {
		return domain.Booking{}, domain.ErrInvalidRequest
	}

	bookingID, err := uid.NewUUID()
	if err != nil {
		return domain.Booking{}, err
	}

	createdAt := now
	booking := domain.Booking{
		ID:        bookingID,
		SlotID:    slotID,
		UserID:    userID,
		Status:    domain.BookingStatusActive,
		CreatedAt: &createdAt,
	}

	if createConferenceLink {
		if s.conference == nil {
			return domain.Booking{}, domain.ErrConferenceUnavailable
		}

		link, err := s.conference.CreateLink(ctx, bookingID)
		if err != nil || link == "" {
			return domain.Booking{}, domain.ErrConferenceUnavailable
		}

		booking.ConferenceLink = &link
	}

	created, err := s.bookings.Create(ctx, booking)
	if err != nil {
		return domain.Booking{}, err
	}

	s.publishCreatedEvent(created)
	return created, nil
}

func (s *BookingService) publishCreatedEvent(booking domain.Booking) {
	if s.events == nil {
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		if err := s.events.PublishBookingCreated(ctx, booking); err != nil {
			slog.Warn("failed to publish booking event", "bookingID", booking.ID, "error", err)
		}
	}()
}

func (s *BookingService) Cancel(ctx context.Context, bookingID string, userID string) (domain.Booking, error) {
	if !uid.IsValidUUID(bookingID) || !uid.IsValidUUID(userID) {
		return domain.Booking{}, domain.ErrInvalidRequest
	}
	return s.bookings.Cancel(ctx, bookingID, userID)
}

func (s *BookingService) ListAll(ctx context.Context, page int, pageSize int) ([]domain.Booking, int, error) {
	if page < 1 || pageSize < 1 || pageSize > 100 {
		return nil, 0, domain.ErrInvalidRequest
	}
	return s.bookings.ListAll(ctx, page, pageSize)
}

func (s *BookingService) ListMyFuture(ctx context.Context, userID string) ([]domain.Booking, error) {
	if !uid.IsValidUUID(userID) {
		return nil, domain.ErrInvalidRequest
	}
	return s.bookings.ListMyFuture(ctx, userID, s.clock.NowUTC())
}
