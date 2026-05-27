package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/CodebyTecs/room-booking-service/internal/adapters/http/dto"
	"github.com/CodebyTecs/room-booking-service/internal/adapters/http/middleware"
	"github.com/CodebyTecs/room-booking-service/internal/adapters/http/response"
	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/service"
	"github.com/CodebyTecs/room-booking-service/pkg/httpx"
)

type BookingHandler struct {
	bookings *service.BookingService
}

func NewBookingHandler(bookings *service.BookingService) *BookingHandler {
	return &BookingHandler{bookings: bookings}
}

// Create godoc
// @Summary Create booking
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateBookingRequest true "Booking payload"
// @Success 201 {object} dto.BookingResponse
// @Failure 400 {object} dto.ErrorEnvelope
// @Failure 401 {object} dto.ErrorEnvelope
// @Failure 403 {object} dto.ErrorEnvelope
// @Failure 404 {object} dto.ErrorEnvelope
// @Failure 409 {object} dto.ErrorEnvelope
// @Failure 500 {object} dto.ErrorEnvelope
// @Router /bookings/create [post]
func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r)
	if !ok {
		response.Unauthorized(w)
		return
	}

	var req dto.CreateBookingRequest
	if err := httpx.DecodeJSON(r, &req); err != nil || req.SlotID == "" {
		response.InvalidRequest(w, "invalid request")
		return
	}

	booking, err := h.bookings.Create(r.Context(), claims.UserID, req.SlotID, req.CreateConferenceLink)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidRequest):
			response.InvalidRequest(w, "invalid request")
		case errors.Is(err, domain.ErrSlotNotFound):
			response.SlotNotFound(w)
		case errors.Is(err, domain.ErrSlotBooked):
			response.SlotAlreadyBooked(w)
		case errors.Is(err, domain.ErrConferenceUnavailable):
			response.Internal(w)
		default:
			response.Internal(w)
		}
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"booking": booking})
}

// ListAll godoc
// @Summary List all bookings
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param pageSize query int false "Page size"
// @Success 200 {object} dto.BookingListResponse
// @Failure 400 {object} dto.ErrorEnvelope
// @Failure 401 {object} dto.ErrorEnvelope
// @Failure 403 {object} dto.ErrorEnvelope
// @Failure 500 {object} dto.ErrorEnvelope
// @Router /bookings/list [get]
func (h *BookingHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	page := 1
	pageSize := 20

	if value := r.URL.Query().Get("page"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			response.InvalidRequest(w, "invalid request")
			return
		}
		page = parsed
	}

	if value := r.URL.Query().Get("pageSize"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			response.InvalidRequest(w, "invalid request")
			return
		}
		pageSize = parsed
	}

	bookings, total, err := h.bookings.ListAll(r.Context(), page, pageSize)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidRequest) {
			response.InvalidRequest(w, "invalid request")
			return
		}
		response.Internal(w)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"bookings": bookings,
		"pagination": map[string]any{
			"page":     page,
			"pageSize": pageSize,
			"total":    total,
		},
	})
}

// ListMy godoc
// @Summary List my future bookings
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.BookingMyListResponse
// @Failure 400 {object} dto.ErrorEnvelope
// @Failure 401 {object} dto.ErrorEnvelope
// @Failure 403 {object} dto.ErrorEnvelope
// @Failure 500 {object} dto.ErrorEnvelope
// @Router /bookings/my [get]
func (h *BookingHandler) ListMy(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r)
	if !ok {
		response.Unauthorized(w)
		return
	}

	bookings, err := h.bookings.ListMyFuture(r.Context(), claims.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidRequest) {
			response.InvalidRequest(w, "invalid request")
			return
		}
		response.Internal(w)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"bookings": bookings})
}

// Cancel godoc
// @Summary Cancel booking
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Param bookingId path string true "Booking ID"
// @Success 200 {object} dto.BookingResponse
// @Failure 400 {object} dto.ErrorEnvelope
// @Failure 401 {object} dto.ErrorEnvelope
// @Failure 403 {object} dto.ErrorEnvelope
// @Failure 404 {object} dto.ErrorEnvelope
// @Failure 500 {object} dto.ErrorEnvelope
// @Router /bookings/{bookingId}/cancel [post]
func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r)
	if !ok {
		response.Unauthorized(w)
		return
	}

	bookingID := r.PathValue("bookingId")
	if bookingID == "" {
		response.InvalidRequest(w, "invalid request")
		return
	}

	booking, err := h.bookings.Cancel(r.Context(), bookingID, claims.UserID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidRequest):
			response.InvalidRequest(w, "invalid request")
		case errors.Is(err, domain.ErrBookingNotFound):
			response.BookingNotFound(w)
		case errors.Is(err, domain.ErrForbidden):
			response.Forbidden(w, "cannot cancel another user's booking")
		default:
			response.Internal(w)
		}
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"booking": booking})
}
