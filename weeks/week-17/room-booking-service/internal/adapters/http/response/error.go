package response

import (
	"net/http"

	"github.com/CodebyTecs/room-booking-service/internal/adapters/http/dto"
	"github.com/CodebyTecs/room-booking-service/pkg/httpx"
)

const (
	CodeInvalidRequest  = "INVALID_REQUEST"
	CodeUnauthorized    = "UNAUTHORIZED"
	CodeNotFound        = "NOT_FOUND"
	CodeRoomNotFound    = "ROOM_NOT_FOUND"
	CodeSlotNotFound    = "SLOT_NOT_FOUND"
	CodeSlotBooked      = "SLOT_ALREADY_BOOKED"
	CodeBookingNotFound = "BOOKING_NOT_FOUND"
	CodeForbidden       = "FORBIDDEN"
	CodeScheduleExists  = "SCHEDULE_EXISTS"
	CodeInternalError   = "INTERNAL_ERROR"
)

func WriteError(w http.ResponseWriter, status int, code, message string) {
	httpx.WriteJSON(w, status, dto.ErrorEnvelope{
		Error: dto.ErrorBody{
			Code:    code,
			Message: message,
		},
	})
}

func InvalidRequest(w http.ResponseWriter, message string) {
	if message == "" {
		message = "invalid request"
	}
	WriteError(w, http.StatusBadRequest, CodeInvalidRequest, message)
}

func Unauthorized(w http.ResponseWriter) {
	WriteError(w, http.StatusUnauthorized, CodeUnauthorized, "unauthorized")
}

func InvalidCredentials(w http.ResponseWriter) {
	WriteError(w, http.StatusUnauthorized, CodeUnauthorized, "invalid credentials")
}

func Forbidden(w http.ResponseWriter, message string) {
	if message == "" {
		message = "forbidden"
	}
	WriteError(w, http.StatusForbidden, CodeForbidden, message)
}

func RoomNotFound(w http.ResponseWriter) {
	WriteError(w, http.StatusNotFound, CodeRoomNotFound, "room not found")
}

func ScheduleExists(w http.ResponseWriter) {
	WriteError(w, http.StatusConflict, CodeScheduleExists, "schedule for this room already exists and cannot be changed")
}

func SlotNotFound(w http.ResponseWriter) {
	WriteError(w, http.StatusNotFound, CodeSlotNotFound, "slot not found")
}

func SlotAlreadyBooked(w http.ResponseWriter) {
	WriteError(w, http.StatusConflict, CodeSlotBooked, "slot is already booked")
}

func BookingNotFound(w http.ResponseWriter) {
	WriteError(w, http.StatusNotFound, CodeBookingNotFound, "booking not found")
}

func Internal(w http.ResponseWriter) {
	WriteError(w, http.StatusInternalServerError, CodeInternalError, "internal server error")
}
