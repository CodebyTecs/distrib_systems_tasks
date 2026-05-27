package domain

import "time"

type BookingStatus string

const (
	BookingStatusActive    BookingStatus = "active"
	BookingStatusCancelled BookingStatus = "cancelled"
)

type Booking struct {
	ID             string        `json:"id"`
	SlotID         string        `json:"slotId"`
	UserID         string        `json:"userId"`
	Status         BookingStatus `json:"status"`
	ConferenceLink *string       `json:"conferenceLink"`
	CreatedAt      *time.Time    `json:"createdAt"`
}
