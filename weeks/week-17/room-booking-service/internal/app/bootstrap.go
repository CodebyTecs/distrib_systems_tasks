package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	conferenceadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/conference"
	httpadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/http"
	jwtadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/jwt"
	kafkaadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/kafka"
	"github.com/CodebyTecs/room-booking-service/internal/config"
	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/handlers"
	"github.com/CodebyTecs/room-booking-service/internal/repository/postgres"
	"github.com/CodebyTecs/room-booking-service/internal/service"
)

type App struct {
	cfg config.Config
}

func New(cfg config.Config) *App {
	return &App{cfg: cfg}
}

func (a *App) Run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	store, err := postgres.NewStore(ctx, a.cfg.DBURL)
	if err != nil {
		return err
	}
	defer store.Close()

	if err := store.Migrate(ctx); err != nil {
		return err
	}

	userRepository := postgres.NewUserRepository(store)
	_, err = userRepository.Create(ctx, domain.User{ID: service.AdminUserID, Email: "admin@dummy.local", Role: domain.RoleAdmin, CreatedAt: time.Now().UTC()})
	if err != nil && !errors.Is(err, domain.ErrUserExists) {
		return err
	}
	_, err = userRepository.Create(ctx, domain.User{ID: service.RegularUserID, Email: "user@dummy.local", Role: domain.RoleUser, CreatedAt: time.Now().UTC()})
	if err != nil && !errors.Is(err, domain.ErrUserExists) {
		return err
	}

	tokens := jwtadapter.NewTokenService(a.cfg.JWTSecret)
	authService := service.NewAuthService(tokens, userRepository)
	conferenceService := conferenceadapter.NewMockService(a.cfg.ConferenceMockMode)

	roomRepository := postgres.NewRoomRepository(store)
	scheduleRepository := postgres.NewScheduleRepository(store)
	slotRepository := postgres.NewSlotRepository(store)
	bookingRepository := postgres.NewBookingRepository(store)

	roomService := service.NewRoomService(roomRepository)
	scheduleService := service.NewScheduleService(scheduleRepository, roomRepository)
	slotService := service.NewSlotService(slotRepository, roomRepository)
	bookingService := service.NewBookingService(bookingRepository, slotRepository, service.NewSystemClock(), conferenceService)
	events := kafkaadapter.NewPublisher(a.cfg.KafkaBrokers, a.cfg.KafkaTopic)
	defer events.Close()
	bookingService.SetEventPublisher(events)

	router := httpadapter.NewRouter(
		tokens,
		handlers.NewInfoHandler(),
		handlers.NewAuthHandler(authService),
		handlers.NewRoomHandler(roomService),
		handlers.NewScheduleHandler(scheduleService),
		handlers.NewSlotHandler(slotService),
		handlers.NewBookingHandler(bookingService),
	)

	addr := fmt.Sprintf(":%s", a.cfg.HTTPPort)
	return http.ListenAndServe(addr, router)
}
