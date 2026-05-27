package main

import (
	"log/slog"
	"os"

	"github.com/CodebyTecs/room-booking-service/internal/adapters/logging"
	"github.com/CodebyTecs/room-booking-service/internal/app"
	"github.com/CodebyTecs/room-booking-service/internal/config"
)

// @title Room Booking Service API
// @version 1.0
// @description Meeting room booking service API
// @host localhost:8152
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	logging.Init()

	cfg := config.Load()
	application := app.New(cfg)
	slog.Info("starting service", "port", cfg.HTTPPort)

	if err := application.Run(); err != nil {
		slog.Error("app stopped with error", "error", err)
		os.Exit(1)
	}
}
