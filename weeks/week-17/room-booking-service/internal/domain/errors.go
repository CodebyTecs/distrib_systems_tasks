package domain

import "errors"

var (
	ErrInvalidRequest        = errors.New("invalid request")
	ErrUnauthorized          = errors.New("unauthorized")
	ErrForbidden             = errors.New("forbidden")
	ErrNotFound              = errors.New("not found")
	ErrRoomNotFound          = errors.New("room not found")
	ErrSlotNotFound          = errors.New("slot not found")
	ErrScheduleExists        = errors.New("schedule already exists")
	ErrSlotBooked            = errors.New("slot already booked")
	ErrBookingNotFound       = errors.New("booking not found")
	ErrUserExists            = errors.New("user already exists")
	ErrConferenceUnavailable = errors.New("conference service unavailable")
)
