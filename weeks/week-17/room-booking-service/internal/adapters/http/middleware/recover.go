package middleware

import (
	"log/slog"
	"net/http"

	"github.com/CodebyTecs/room-booking-service/internal/adapters/http/response"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.ErrorContext(r.Context(), "panic recovered", "error", recovered)
				response.Internal(w)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
