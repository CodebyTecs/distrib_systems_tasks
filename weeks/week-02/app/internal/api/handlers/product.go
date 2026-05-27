package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-02/app/internal/domain"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-02/app/internal/service"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	productService service.ProductService
}

func NewHandler(productsService service.ProductService) *Handler {
	return &Handler{
		productService: productsService,
	}
}

func (h *Handler) GetProducts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	products, err := h.productService.GetProducts(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return
	}

	writeJSON(w, http.StatusOK, products)
}

func (h *Handler) AddProduct(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req domain.Product
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json")
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "name is required")
		return
	}

	input := &domain.Product{
		Name: req.Name,
	}

	product, err := h.productService.AddProduct(ctx, input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return
	}

	resp := struct {
		Product *domain.Product `json:"product"`
	}{
		Product: product,
	}

	writeJSON(w, http.StatusCreated, resp)
}

func (h *Handler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id := chi.URLParam(r, "id")

	if id == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "id is required")
		return
	}

	product, err := h.productService.GetProductByID(ctx, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return
	}

	writeJSON(w, http.StatusOK, product)
}

func (h *Handler) UpdateProductByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id := chi.URLParam(r, "id")

	if id == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "id is required")
		return
	}

	var req domain.Product
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json")
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "name is required")
		return
	}

	input := &domain.Product{
		Name: req.Name,
	}

	product, err := h.productService.UpdateProductByID(ctx, id, input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return
	}

	resp := struct {
		Product *domain.Product `json:"product"`
	}{
		Product: product,
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) DeleteProductByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id := chi.URLParam(r, "id")

	if id == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "id is required")
		return
	}

	err := h.productService.DeleteProductByID(ctx, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return
	}

	writeJSON(w, http.StatusNoContent, nil)
}
