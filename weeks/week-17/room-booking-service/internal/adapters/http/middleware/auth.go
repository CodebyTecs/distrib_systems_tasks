package middleware

import (
	"context"
	"net/http"

	"github.com/CodebyTecs/room-booking-service/internal/adapters/http/response"
	jwtadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/jwt"
	"github.com/CodebyTecs/room-booking-service/internal/adapters/logging"
	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/ports"
)

type authContextKey string

const contextKeyAuth authContextKey = "auth"

type AuthClaims struct {
	UserID string
	Role   domain.Role
}

func JWT(tokens ports.TokenService) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			token, err := jwtadapter.ParseBearerToken(authHeader)
			if err != nil {
				response.Unauthorized(w)
				return
			}

			userID, role, err := tokens.Parse(token)
			if err != nil {
				response.Unauthorized(w)
				return
			}

			claims := AuthClaims{UserID: userID, Role: role}
			ctx := context.WithValue(r.Context(), contextKeyAuth, claims)
			ctx = logging.WithUserID(ctx, userID)
			ctx = logging.WithRole(ctx, string(role))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(role domain.Role) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := GetClaims(r)
			if !ok {
				response.Unauthorized(w)
				return
			}
			if claims.Role != role {
				response.Forbidden(w, "forbidden")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func GetClaims(r *http.Request) (AuthClaims, bool) {
	claims, ok := r.Context().Value(contextKeyAuth).(AuthClaims)
	return claims, ok
}
