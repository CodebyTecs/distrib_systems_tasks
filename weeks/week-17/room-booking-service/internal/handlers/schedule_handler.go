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

type ScheduleHandler struct {
	schedules *service.ScheduleService
}

func NewScheduleHandler(schedules *service.ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{schedules: schedules}
}

// Create godoc
// @Summary Create room schedule
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "Room ID"
// @Param request body dto.CreateScheduleRequest true "Schedule payload"
// @Success 201 {object} dto.ScheduleResponse
// @Failure 400 {object} dto.ErrorEnvelope
// @Failure 401 {object} dto.ErrorEnvelope
// @Failure 403 {object} dto.ErrorEnvelope
// @Failure 404 {object} dto.ErrorEnvelope
// @Failure 409 {object} dto.ErrorEnvelope
// @Failure 500 {object} dto.ErrorEnvelope
// @Router /rooms/{roomId}/schedule/create [post]
func (h *ScheduleHandler) Create(w http.ResponseWriter, r *http.Request) {
	roomID := r.PathValue("roomId")
	if roomID == "" {
		response.InvalidRequest(w, "invalid request")
		return
	}

	var req dto.CreateScheduleRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		response.InvalidRequest(w, "invalid request")
		return
	}

	if req.RoomID == "" || req.RoomID != roomID {
		response.InvalidRequest(w, "invalid request")
		return
	}

	schedule, err := h.schedules.Create(r.Context(), domain.Schedule{
		RoomID:     roomID,
		DaysOfWeek: req.DaysOfWeek,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidRequest):
			response.InvalidRequest(w, "invalid request")
		case errors.Is(err, domain.ErrRoomNotFound):
			response.RoomNotFound(w)
		case errors.Is(err, domain.ErrScheduleExists):
			response.ScheduleExists(w)
		default:
			response.Internal(w)
		}
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"schedule": schedule})
}
