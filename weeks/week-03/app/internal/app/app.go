package app

import (
	"fmt"
	"net/http"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-03/app/config"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-03/app/internal/api/handlers"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-03/app/internal/repository"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-03/app/internal/service"
	"github.com/joho/godotenv"
)

type Env struct {
	Config *config.Config
}

func New() (*Env, error) {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	return &Env{
		Config: cfg,
	}, nil
}

func (e *Env) Run() error {
	shipmentRepo := repository.NewShipmentRepository()

	shipmentSvc := service.NewShipmentService(shipmentRepo)

	shipmentHandler := handlers.NewHandler(shipmentSvc)

	router := NewRouter(shipmentHandler)

	addr := fmt.Sprintf("%s:%s", e.Config.HTTPServer.Address, e.Config.HTTPServer.Port)

	fmt.Println("Server listening on", addr)
	return http.ListenAndServe(addr, router.Handler())
}
