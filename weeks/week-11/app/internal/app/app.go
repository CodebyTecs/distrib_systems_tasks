package app

import (
	"context"
	"fmt"
	"net/http"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-11/app/config"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-11/app/internal/api/handlers"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-11/app/internal/repository"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-11/app/internal/service"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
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
	rdb := redis.NewClient(&redis.Options{
		Addr:     e.Config.Redis.Addr,
		Password: e.Config.Redis.Password,
		DB:       e.Config.Redis.DB,
	})
	defer rdb.Close()

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return fmt.Errorf("failed to connect redis: %w", err)
	}

	shipmentRepo := repository.NewShipmentRepository(rdb)

	shipmentSvc := service.NewShipmentService(shipmentRepo)

	shipmentHandler := handlers.NewHandler(shipmentSvc)

	router := NewRouter(shipmentHandler)

	addr := fmt.Sprintf("%s:%s", e.Config.HTTPServer.Address, e.Config.HTTPServer.Port)

	fmt.Println("Server listening on", addr)
	return http.ListenAndServe(addr, router.Handler())
}
