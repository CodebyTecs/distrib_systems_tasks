package app

import (
	"fmt"
	"net/http"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/config"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/internal/api/handlers"
	payment "github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/internal/payments"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/internal/repository"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/internal/reservation"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/internal/service"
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

	reservationMgr := reservation.NewManager()
	paymentProc := payment.NewProcessor()
	shipmentSvc := service.NewShipmentService(shipmentRepo, reservationMgr, paymentProc)

	shipmentHandler := handlers.NewHandler(shipmentSvc)

	router := NewRouter(shipmentHandler)

	addr := fmt.Sprintf("%s:%s", e.Config.HTTPServer.Address, e.Config.HTTPServer.Port)

	fmt.Println("Server listening on", addr)
	return http.ListenAndServe(addr, router.Handler())
}
