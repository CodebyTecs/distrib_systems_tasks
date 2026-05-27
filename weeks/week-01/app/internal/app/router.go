package app

import (
	"net/http"

	"github.com/CodebyTecs/distrib_systems_tasks/app/internal/api/handlers"
	"github.com/go-chi/chi/v5"
)

type Router struct {
	r chi.Router
}

func NewRouter(h *handlers.Handler) *Router {
	r := chi.NewRouter()

	r.Route("/products", func(r chi.Router) {
		r.Get("/", h.GetProducts)
		r.Post("/", h.AddProduct)
		r.Get("/{id}", h.GetProductByID)
	})

	return &Router{r: r}
}

func (rt *Router) Handler() http.Handler { return rt.r }
