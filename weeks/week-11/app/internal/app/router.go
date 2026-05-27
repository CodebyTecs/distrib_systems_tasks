package app

import (
	"net/http"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-11/app/internal/api/handlers"
	"github.com/go-chi/chi/v5"
)

type Router struct {
	r chi.Router
}

func NewRouter(h *handlers.Handler) *Router {
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/shipments", func(r chi.Router) {
		registerShipmentRoutes(r, h)
	})

	r.Route("/comments", func(r chi.Router) {
		registerShipmentRoutes(r, h)
	})

	return &Router{r: r}
}

func registerShipmentRoutes(r chi.Router, h *handlers.Handler) {
	r.Get("/", h.GetShipments)
	r.Post("/", h.AddShipments)
	r.Get("/{id}", h.GetShipmentByID)
	r.Put("/{id}", h.UpdateShipmentByID)
	r.Delete("/{id}", h.DeleteShipmentByID)
}

func (rt *Router) Handler() http.Handler { return rt.r }
