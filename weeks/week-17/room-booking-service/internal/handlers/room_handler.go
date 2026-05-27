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

type RoomHandler struct {
	rooms *service.RoomService
}

func NewRoomHandler(rooms *service.RoomService) *RoomHandler {
	return &RoomHandler{rooms: rooms}
}

// List godoc
// @Summary List rooms
// @Tags Rooms
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.RoomListResponse
// @Failure 401 {object} dto.ErrorEnvelope
// @Failure 500 {object} dto.ErrorEnvelope
// @Router /rooms/list [get]
func (h *RoomHandler) List(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.rooms.List(r.Context())
	if err != nil {
		response.Internal(w)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"rooms": rooms})
}

// Create godoc
// @Summary Create room
// @Tags Rooms
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateRoomRequest true "Room payload"
// @Success 201 {object} dto.RoomResponse
// @Failure 400 {object} dto.ErrorEnvelope
// @Failure 401 {object} dto.ErrorEnvelope
// @Failure 403 {object} dto.ErrorEnvelope
// @Failure 500 {object} dto.ErrorEnvelope
// @Router /rooms/create [post]
func (h *RoomHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateRoomRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		response.InvalidRequest(w, "invalid request")
		return
	}

	room, err := h.rooms.Create(r.Context(), domain.Room{
		Name:        req.Name,
		Description: req.Description,
		Capacity:    req.Capacity,
	})
	if err != nil {
		if errors.Is(err, domain.ErrInvalidRequest) {
			response.InvalidRequest(w, "invalid request")
			return
		}
		response.Internal(w)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"room": room})
}
