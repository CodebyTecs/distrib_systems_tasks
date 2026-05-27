package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

type BookingRepository struct {
	store *Store
}

func NewBookingRepository(store *Store) *BookingRepository {
	return &BookingRepository{store: store}
}

func (r *BookingRepository) Create(ctx context.Context, booking domain.Booking) (domain.Booking, error) {
	now := time.Now().UTC()
	if booking.CreatedAt != nil {
		now = *booking.CreatedAt
	}

	created, err := r.insertBooking(ctx, booking, now)
	if err != nil {
		if isUniqueViolation(err) && pgConstraintName(err) == "uq_bookings_slot_active" {
			return domain.Booking{}, domain.ErrSlotBooked
		}
		return domain.Booking{}, err
	}

	return created, nil
}

func (r *BookingRepository) Cancel(ctx context.Context, bookingID string, userID string) (domain.Booking, error) {
	booking, err := r.getByID(ctx, bookingID)
	if err != nil {
		if err == domain.ErrBookingNotFound {
			return domain.Booking{}, domain.ErrBookingNotFound
		}
		return domain.Booking{}, err
	}

	if booking.UserID != userID {
		return domain.Booking{}, domain.ErrForbidden
	}

	if booking.Status == domain.BookingStatusCancelled {
		return booking, nil
	}

	updated, err := r.updateStatus(ctx, bookingID, domain.BookingStatusCancelled)
	if err != nil {
		return domain.Booking{}, err
	}

	return updated, nil
}

func (r *BookingRepository) ListAll(ctx context.Context, page int, pageSize int) ([]domain.Booking, int, error) {
	var total int
	if err := r.store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM bookings`).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	rows, err := r.store.DB.QueryContext(ctx,
		`SELECT id, slot_id, user_id, status, conference_link, created_at
		 FROM bookings
		 ORDER BY created_at DESC, id DESC
		 LIMIT $1 OFFSET $2`,
		pageSize,
		offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]domain.Booking, 0)
	for rows.Next() {
		booking, err := scanBooking(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (r *BookingRepository) ListMyFuture(ctx context.Context, userID string, now time.Time) ([]domain.Booking, error) {
	rows, err := r.store.DB.QueryContext(ctx,
		`SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		 FROM bookings b
		 JOIN slots s ON s.id = b.slot_id
		 WHERE b.user_id = $1 AND s.start_at >= $2
		 ORDER BY b.created_at DESC, b.id DESC`,
		userID,
		now,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.Booking, 0)
	for rows.Next() {
		booking, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

func (r *BookingRepository) insertBooking(ctx context.Context, booking domain.Booking, createdAt time.Time) (domain.Booking, error) {
	row := r.store.DB.QueryRowContext(ctx,
		`INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, slot_id, user_id, status, conference_link, created_at`,
		booking.ID,
		booking.SlotID,
		booking.UserID,
		string(booking.Status),
		booking.ConferenceLink,
		createdAt,
	)

	return scanBooking(row)
}

func (r *BookingRepository) getByID(ctx context.Context, bookingID string) (domain.Booking, error) {
	row := r.store.DB.QueryRowContext(ctx,
		`SELECT id, slot_id, user_id, status, conference_link, created_at
		 FROM bookings
		 WHERE id = $1`,
		bookingID,
	)

	booking, err := scanBooking(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Booking{}, domain.ErrBookingNotFound
		}
		return domain.Booking{}, err
	}

	return booking, nil
}

func (r *BookingRepository) updateStatus(ctx context.Context, bookingID string, status domain.BookingStatus) (domain.Booking, error) {
	row := r.store.DB.QueryRowContext(ctx,
		`UPDATE bookings
		 SET status = $2
		 WHERE id = $1
		 RETURNING id, slot_id, user_id, status, conference_link, created_at`,
		bookingID,
		string(status),
	)

	return scanBooking(row)
}

type bookingScanner interface {
	Scan(dest ...any) error
}

func scanBooking(scanner bookingScanner) (domain.Booking, error) {
	var booking domain.Booking
	var status string
	var createdAt time.Time
	if err := scanner.Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&status,
		&booking.ConferenceLink,
		&createdAt,
	); err != nil {
		return domain.Booking{}, err
	}

	booking.Status = domain.BookingStatus(status)
	booking.CreatedAt = &createdAt

	return booking, nil
}
