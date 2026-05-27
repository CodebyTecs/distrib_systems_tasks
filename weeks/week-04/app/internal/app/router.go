package app

import (
	"net/http"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/internal/api/handlers"
	"github.com/go-chi/chi/v5"
)

type Router struct {
	r chi.Router
}

func NewRouter(h *handlers.Handler) *Router {
	r := chi.NewRouter()

	r.Route("/shipments", func(r chi.Router) {
		r.Get("/", h.GetShipments)
		r.Post("/", h.AddShipments)
		r.Get("/{id}", h.GetShipmentByID)
		r.Put("/{id}", h.UpdateShipmentByID)
		r.Delete("/{id}", h.DeleteShipmentByID)
		r.Post("/{id}/process", h.ProcessShipment)
	})

	return &Router{r: r}
}

func (rt *Router) Handler() http.Handler { return rt.r }
