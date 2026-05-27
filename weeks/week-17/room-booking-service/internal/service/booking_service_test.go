package service

import (
	"context"
	"testing"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

type fakeBookingRepository struct {
	created   []domain.Booking
	cancelErr error
	listErr   error
	myErr     error
}

func (f *fakeBookingRepository) Create(ctx context.Context, booking domain.Booking) (domain.Booking, error) {
	f.created = append(f.created, booking)
	return booking, nil
}

func (f *fakeBookingRepository) Cancel(ctx context.Context, bookingID, userID string) (domain.Booking, error) {
	if f.cancelErr != nil {
		return domain.Booking{}, f.cancelErr
	}
	return domain.Booking{ID: bookingID, UserID: userID, Status: domain.BookingStatusCancelled}, nil
}

func (f *fakeBookingRepository) ListAll(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
	if f.listErr != nil {
		return nil, 0, f.listErr
	}
	return []domain.Booking{{ID: "1"}}, 1, nil
}

func (f *fakeBookingRepository) ListMyFuture(ctx context.Context, userID string, now time.Time) ([]domain.Booking, error) {
	if f.myErr != nil {
		return nil, f.myErr
	}
	return []domain.Booking{{ID: "1", UserID: userID}}, nil
}

type fakeBookingSlotRepository struct {
	slot domain.Slot
	err  error
}

func (f *fakeBookingSlotRepository) ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]domain.Slot, error) {
	return nil, nil
}

func (f *fakeBookingSlotRepository) GetByID(ctx context.Context, slotID string) (domain.Slot, error) {
	if f.err != nil {
		return domain.Slot{}, f.err
	}
	return f.slot, nil
}

type fakeClock struct {
	now time.Time
}

func (f *fakeClock) NowUTC() time.Time {
	return f.now
}

type fakeConferenceService struct {
	link string
	err  error
}

func (f *fakeConferenceService) CreateLink(ctx context.Context, bookingID string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.link, nil
}

func TestBookingServiceCreateValidation(t *testing.T) {
	bookings := &fakeBookingRepository{}
	slots := &fakeBookingSlotRepository{}
	clock := &fakeClock{now: time.Now().UTC()}
	svc := NewBookingService(bookings, slots, clock)

	_, err := svc.Create(context.Background(), "bad", "bad", false)
	if err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid request")
	}
}

func TestBookingServiceCreateNotFoundAndPast(t *testing.T) {
	now := time.Now().UTC()
	bookings := &fakeBookingRepository{}
	slots := &fakeBookingSlotRepository{err: domain.ErrSlotNotFound}
	clock := &fakeClock{now: now}
	svc := NewBookingService(bookings, slots, clock)

	_, err := svc.Create(context.Background(), "00000000-0000-4000-8000-000000000002", "11111111-1111-4111-8111-111111111111", false)
	if err != domain.ErrSlotNotFound {
		t.Fatalf("expected slot not found")
	}

	slots.err = nil
	slots.slot = domain.Slot{ID: "11111111-1111-4111-8111-111111111111", Start: now.Add(-time.Hour)}
	_, err = svc.Create(context.Background(), "00000000-0000-4000-8000-000000000002", "11111111-1111-4111-8111-111111111111", false)
	if err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid request for past slot")
	}
}

func TestBookingServiceCreateSuccessAndHelpers(t *testing.T) {
	now := time.Now().UTC()
	bookings := &fakeBookingRepository{}
	slots := &fakeBookingSlotRepository{slot: domain.Slot{ID: "11111111-1111-4111-8111-111111111111", Start: now.Add(time.Hour)}}
	clock := &fakeClock{now: now}
	svc := NewBookingService(bookings, slots, clock)

	booking, err := svc.Create(context.Background(), "00000000-0000-4000-8000-000000000002", "11111111-1111-4111-8111-111111111111", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if booking.ID == "" {
		t.Fatalf("expected booking id")
	}
	if booking.Status != domain.BookingStatusActive {
		t.Fatalf("expected active booking")
	}

	if _, _, err := svc.ListAll(context.Background(), 0, 20); err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid pagination error")
	}
	if _, err := svc.ListMyFuture(context.Background(), "bad"); err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid user id")
	}
	if _, err := svc.Cancel(context.Background(), "bad", "bad"); err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid cancel ids")
	}
}

func TestBookingServiceCreateWithConferenceLink(t *testing.T) {
	now := time.Now().UTC()
	bookings := &fakeBookingRepository{}
	slots := &fakeBookingSlotRepository{slot: domain.Slot{ID: "11111111-1111-4111-8111-111111111111", Start: now.Add(time.Hour)}}
	clock := &fakeClock{now: now}
	conference := &fakeConferenceService{link: "https://conference.local/test"}
	svc := NewBookingService(bookings, slots, clock, conference)

	booking, err := svc.Create(context.Background(), "00000000-0000-4000-8000-000000000002", "11111111-1111-4111-8111-111111111111", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if booking.ConferenceLink == nil || *booking.ConferenceLink == "" {
		t.Fatalf("expected conference link")
	}
}

func TestBookingServiceCreateConferenceLinkErrors(t *testing.T) {
	now := time.Now().UTC()
	bookings := &fakeBookingRepository{}
	slots := &fakeBookingSlotRepository{slot: domain.Slot{ID: "11111111-1111-4111-8111-111111111111", Start: now.Add(time.Hour)}}
	clock := &fakeClock{now: now}

	svcWithoutConference := NewBookingService(bookings, slots, clock)
	if _, err := svcWithoutConference.Create(context.Background(), "00000000-0000-4000-8000-000000000002", "11111111-1111-4111-8111-111111111111", true); err != domain.ErrConferenceUnavailable {
		t.Fatalf("expected conference unavailable without service")
	}

	svcWithError := NewBookingService(bookings, slots, clock, &fakeConferenceService{err: domain.ErrNotFound})
	if _, err := svcWithError.Create(context.Background(), "00000000-0000-4000-8000-000000000002", "11111111-1111-4111-8111-111111111111", true); err != domain.ErrConferenceUnavailable {
		t.Fatalf("expected conference unavailable on service error")
	}
}
