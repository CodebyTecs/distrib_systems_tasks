package memory

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/ports"
)

type BookingRepository struct {
	mu             sync.RWMutex
	slots          ports.SlotRepository
	bookingsByID   map[string]domain.Booking
	activeBySlotID map[string]string
}

func NewBookingRepository() *BookingRepository {
	return &BookingRepository{
		bookingsByID:   make(map[string]domain.Booking),
		activeBySlotID: make(map[string]string),
	}
}

func (r *BookingRepository) SetSlotRepository(slots ports.SlotRepository) {
	r.slots = slots
}

func (r *BookingRepository) Create(_ context.Context, booking domain.Booking) (domain.Booking, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.activeBySlotID[booking.SlotID]; exists {
		return domain.Booking{}, domain.ErrSlotBooked
	}

	r.bookingsByID[booking.ID] = booking
	r.activeBySlotID[booking.SlotID] = booking.ID
	return booking, nil
}

func (r *BookingRepository) Cancel(_ context.Context, bookingID, userID string) (domain.Booking, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	booking, ok := r.bookingsByID[bookingID]
	if !ok {
		return domain.Booking{}, domain.ErrBookingNotFound
	}
	if booking.UserID != userID {
		return domain.Booking{}, domain.ErrForbidden
	}
	if booking.Status == domain.BookingStatusCancelled {
		return booking, nil
	}

	booking.Status = domain.BookingStatusCancelled
	r.bookingsByID[bookingID] = booking
	if activeBookingID, exists := r.activeBySlotID[booking.SlotID]; exists && activeBookingID == bookingID {
		delete(r.activeBySlotID, booking.SlotID)
	}

	return booking, nil
}

func (r *BookingRepository) ListAll(_ context.Context, page, pageSize int) ([]domain.Booking, int, error) {
	r.mu.RLock()
	list := make([]domain.Booking, 0, len(r.bookingsByID))
	for _, booking := range r.bookingsByID {
		list = append(list, booking)
	}
	r.mu.RUnlock()

	sortBookings(list)
	total := len(list)
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.Booking{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}

	return list[start:end], total, nil
}

func (r *BookingRepository) ListMyFuture(_ context.Context, userID string, now time.Time) ([]domain.Booking, error) {
	r.mu.RLock()
	list := make([]domain.Booking, 0)
	for _, booking := range r.bookingsByID {
		if booking.UserID == userID {
			list = append(list, booking)
		}
	}
	r.mu.RUnlock()

	result := make([]domain.Booking, 0, len(list))
	for _, booking := range list {
		slot, err := r.slots.GetByID(context.Background(), booking.SlotID)
		if err != nil {
			continue
		}
		if slot.Start.Before(now) {
			continue
		}
		result = append(result, booking)
	}

	sortBookings(result)
	return result, nil
}

func (r *BookingRepository) IsSlotBooked(slotID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.activeBySlotID[slotID]
	return exists
}

func sortBookings(bookings []domain.Booking) {
	sort.Slice(bookings, func(i, j int) bool {
		left := bookings[i]
		right := bookings[j]
		if left.CreatedAt == nil && right.CreatedAt == nil {
			return left.ID > right.ID
		}
		if left.CreatedAt == nil {
			return false
		}
		if right.CreatedAt == nil {
			return true
		}
		if left.CreatedAt.Equal(*right.CreatedAt) {
			return left.ID > right.ID
		}
		return left.CreatedAt.After(*right.CreatedAt)
	})
}
