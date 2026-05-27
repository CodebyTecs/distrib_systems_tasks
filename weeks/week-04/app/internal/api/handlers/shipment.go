package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/internal/domain"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/internal/service"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	shipmentService service.ShipmentsService
}

func NewHandler(productsService service.ShipmentsService) *Handler {
	return &Handler{
		shipmentService: productsService,
	}
}

func (h *Handler) GetShipments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	shipments, err := h.shipmentService.GetShipments(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return
	}

	writeJSON(w, http.StatusOK, shipments)
}

func (h *Handler) AddShipments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req domain.Shipment
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json")
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "name is required")
		return
	}

	input := &domain.Shipment{
		Name: req.Name,
	}

	shipment, err := h.shipmentService.AddShipment(ctx, input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return
	}

	resp := struct {
		Shipment *domain.Shipment `json:"shipment"`
	}{
		Shipment: shipment,
	}

	writeJSON(w, http.StatusCreated, resp)
}

func (h *Handler) GetShipmentByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id := chi.URLParam(r, "id")

	if id == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "id is required")
		return
	}

	shipment, err := h.shipmentService.GetShipmentByID(ctx, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return
	}

	writeJSON(w, http.StatusOK, shipment)
}

func (h *Handler) UpdateShipmentByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id := chi.URLParam(r, "id")

	if id == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "id is required")
		return
	}

	var req domain.Shipment
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json")
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "name is required")
		return
	}

	input := &domain.Shipment{
		Name: req.Name,
	}

	shipment, err := h.shipmentService.UpdateShipmentByID(ctx, id, input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return
	}

	resp := struct {
		Shipment *domain.Shipment `json:"shipment"`
	}{
		Shipment: shipment,
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) DeleteShipmentByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id := chi.URLParam(r, "id")

	if id == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "id is required")
		return
	}

	err := h.shipmentService.DeleteShipmentByID(ctx, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return
	}

	writeJSON(w, http.StatusNoContent, nil)
}

func (h *Handler) ProcessShipment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "id is required")
		return
	}

	shipment, err := h.shipmentService.ProcessShipment(ctx, id)
	if err != nil {
		switch err {
		case domain.ErrShipmentNotFound:
			writeError(w, http.StatusNotFound, "NOT_FOUND", "shipment not found")
			return
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "process failed")
			return
		}
	}

	resp := struct {
		Shipment *domain.Shipment `json:"shipment"`
	}{
		Shipment: shipment,
	}

	writeJSON(w, http.StatusOK, resp)
}
