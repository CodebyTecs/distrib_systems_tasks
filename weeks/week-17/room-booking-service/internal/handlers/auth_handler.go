package handlers

import (
	"errors"
	"net/http"

	"github.com/CodebyTecs/room-booking-service/internal/adapters/http/dto"
	"github.com/CodebyTecs/room-booking-service/internal/adapters/http/response"
	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/service"
	"github.com/CodebyTecs/room-booking-service/pkg/httpx"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// DummyLogin godoc
// @Summary Quick login by role
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.DummyLoginRequest true "Role payload"
// @Success 200 {object} dto.TokenResponse
// @Failure 400 {object} dto.ErrorEnvelope
// @Failure 500 {object} dto.ErrorEnvelope
// @Router /dummyLogin [post]
func (h *AuthHandler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var req dto.DummyLoginRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		response.InvalidRequest(w, "invalid request")
		return
	}

	token, err := h.auth.DummyLogin(r.Context(), domain.Role(req.Role))
	if err != nil {
		if errors.Is(err, domain.ErrInvalidRequest) {
			response.InvalidRequest(w, "invalid request")
			return
		}
		response.Internal(w)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, dto.TokenResponse{Token: token})
}

// Register godoc
// @Summary Register user
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Register payload"
// @Success 201 {object} dto.UserResponse
// @Failure 400 {object} dto.ErrorEnvelope
// @Failure 500 {object} dto.ErrorEnvelope
// @Router /register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		response.InvalidRequest(w, "invalid request")
		return
	}

	user, err := h.auth.Register(r.Context(), req.Email, req.Password, domain.Role(req.Role))
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidRequest):
			response.InvalidRequest(w, "invalid request")
		case errors.Is(err, domain.ErrUserExists):
			response.InvalidRequest(w, "email is already taken")
		default:
			response.Internal(w)
		}
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"user": user})
}

// Login godoc
// @Summary Login by email and password
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login payload"
// @Success 200 {object} dto.TokenResponse
// @Failure 400 {object} dto.ErrorEnvelope
// @Failure 401 {object} dto.ErrorEnvelope
// @Failure 500 {object} dto.ErrorEnvelope
// @Router /login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		response.InvalidRequest(w, "invalid request")
		return
	}

	token, err := h.auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidRequest):
			response.InvalidRequest(w, "invalid request")
		case errors.Is(err, domain.ErrUnauthorized):
			response.InvalidCredentials(w)
		default:
			response.Internal(w)
		}
		return
	}

	httpx.WriteJSON(w, http.StatusOK, dto.TokenResponse{Token: token})
}
