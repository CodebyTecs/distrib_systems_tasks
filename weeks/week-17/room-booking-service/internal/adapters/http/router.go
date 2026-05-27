package http

import (
	"net/http"

	"github.com/CodebyTecs/room-booking-service/internal/adapters/http/middleware"
	"github.com/CodebyTecs/room-booking-service/internal/adapters/logging"
	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/handlers"
	"github.com/CodebyTecs/room-booking-service/internal/ports"
)

func NewRouter(
	tokens ports.TokenService,
	info *handlers.InfoHandler,
	auth *handlers.AuthHandler,
	room *handlers.RoomHandler,
	schedule *handlers.ScheduleHandler,
	slot *handlers.SlotHandler,
	booking *handlers.BookingHandler,
) http.Handler {
	mux := http.NewServeMux()

	jwtAuth := middleware.JWT(tokens)
	onlyAdmin := middleware.RequireRole(domain.RoleAdmin)
	onlyUser := middleware.RequireRole(domain.RoleUser)

	mux.HandleFunc("GET /", info.Root)
	mux.HandleFunc("GET /_info", info.GetInfo)
	mux.HandleFunc("GET /health", info.Health)

	mux.HandleFunc("POST /dummyLogin", auth.DummyLogin)
	mux.HandleFunc("POST /register", auth.Register)
	mux.HandleFunc("POST /login", auth.Login)

	mux.Handle("GET /rooms/list", middleware.Chain(http.HandlerFunc(room.List), jwtAuth))
	mux.Handle("POST /rooms/create", middleware.Chain(http.HandlerFunc(room.Create), jwtAuth, onlyAdmin))
	mux.Handle("POST /rooms/{roomId}/schedule/create", middleware.Chain(http.HandlerFunc(schedule.Create), jwtAuth, onlyAdmin))
	mux.Handle("GET /rooms/{roomId}/slots/list", middleware.Chain(http.HandlerFunc(slot.List), jwtAuth))

	mux.Handle("POST /bookings/create", middleware.Chain(http.HandlerFunc(booking.Create), jwtAuth, onlyUser))
	mux.Handle("POST /bookings", middleware.Chain(http.HandlerFunc(booking.Create), jwtAuth, onlyUser))
	mux.Handle("GET /bookings/list", middleware.Chain(http.HandlerFunc(booking.ListAll), jwtAuth, onlyAdmin))
	mux.Handle("GET /bookings", middleware.Chain(http.HandlerFunc(booking.ListAll), jwtAuth, onlyAdmin))
	mux.Handle("GET /bookings/my", middleware.Chain(http.HandlerFunc(booking.ListMy), jwtAuth, onlyUser))
	mux.Handle("POST /bookings/{bookingId}/cancel", middleware.Chain(http.HandlerFunc(booking.Cancel), jwtAuth, onlyUser))

	return logging.HTTP(middleware.Recover(mux))
}
