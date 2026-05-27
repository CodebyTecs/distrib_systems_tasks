package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	jwtadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/jwt"
	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

func TestJWTMiddlewareUnauthorized(t *testing.T) {
	tokens := jwtadapter.NewTokenService("secret")
	handler := JWT(tokens)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, resp.Code)
	}
}

func TestJWTMiddlewareAndRequireRole(t *testing.T) {
	tokens := jwtadapter.NewTokenService("secret")
	token, _ := tokens.Generate("00000000-0000-4000-8000-000000000002", domain.RoleUser)

	handler := Chain(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
		JWT(tokens),
		RequireRole(domain.RoleUser),
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.Code)
	}
}

func TestRequireRoleForbidden(t *testing.T) {
	tokens := jwtadapter.NewTokenService("secret")
	token, _ := tokens.Generate("00000000-0000-4000-8000-000000000002", domain.RoleUser)

	handler := Chain(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
		JWT(tokens),
		RequireRole(domain.RoleAdmin),
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, resp.Code)
	}
}

func TestRecoverMiddleware(t *testing.T) {
	handler := Recover(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)

	if resp.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, resp.Code)
	}
}
