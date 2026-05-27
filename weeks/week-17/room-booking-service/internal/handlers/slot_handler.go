package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/adapters/http/response"
	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/service"
	"github.com/CodebyTecs/room-booking-service/pkg/httpx"
)

type SlotHandler struct {
	slots *service.SlotService
}

func NewSlotHandler(slots *service.SlotService) *SlotHandler {
	return &SlotHandler{slots: slots}
}

// List godoc
// @Summary List available slots by room and date
// @Tags Slots
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "Room ID"
// @Param date query string true "Date in YYYY-MM-DD"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /rooms/{roomId}/slots/list [get]
func (h *SlotHandler) List(w http.ResponseWriter, r *http.Request) {
	roomID := r.PathValue("roomId")
	dateText := r.URL.Query().Get("date")
	if dateText == "" {
		response.InvalidRequest(w, "invalid request")
		return
	}

	date, err := time.Parse("2006-01-02", dateText)
	if err != nil {
		response.InvalidRequest(w, "invalid request")
		return
	}

	slots, err := h.slots.ListAvailable(r.Context(), roomID, date)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidRequest):
			response.InvalidRequest(w, "invalid request")
		case errors.Is(err, domain.ErrRoomNotFound):
			response.RoomNotFound(w)
		default:
			response.Internal(w)
		}
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"slots": slots})
}
