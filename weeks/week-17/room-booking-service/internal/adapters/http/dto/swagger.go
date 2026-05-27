package dto

import "github.com/CodebyTecs/room-booking-service/internal/domain"

type UserResponse struct {
	User domain.User `json:"user"`
}

type RoomResponse struct {
	Room domain.Room `json:"room"`
}

type RoomListResponse struct {
	Rooms []domain.Room `json:"rooms"`
}

type ScheduleResponse struct {
	Schedule domain.Schedule `json:"schedule"`
}

type SlotListResponse struct {
	Slots []domain.Slot `json:"slots"`
}

type BookingResponse struct {
	Booking domain.Booking `json:"booking"`
}

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

type BookingListResponse struct {
	Bookings   []domain.Booking `json:"bookings"`
	Pagination Pagination       `json:"pagination"`
}

type BookingMyListResponse struct {
	Bookings []domain.Booking `json:"bookings"`
}
