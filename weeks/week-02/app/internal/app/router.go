package app

import (
	"net/http"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-02/app/internal/api/handlers"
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
		r.Put("/{id}", h.UpdateProductByID)
		r.Delete("/{id}", h.DeleteProductByID)
	})

	return &Router{r: r}
}

func (rt *Router) Handler() http.Handler { return rt.r }
