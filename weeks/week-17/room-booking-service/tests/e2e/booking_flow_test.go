package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	conferenceadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/conference"
	httpadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/http"
	jwtadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/jwt"
	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/handlers"
	"github.com/CodebyTecs/room-booking-service/internal/repository/postgres"
	"github.com/CodebyTecs/room-booking-service/internal/service"
)

type testEnv struct {
	router http.Handler
}

func TestCreateBookingFlow(t *testing.T) {
	env := newTestEnv(t)

	adminToken := loginToken(t, env, "admin")
	userToken := loginToken(t, env, "user")

	roomID := createRoom(t, env, adminToken, "E2E Room")
	targetDate := time.Now().UTC().AddDate(0, 0, 1)
	createSchedule(t, env, adminToken, roomID, targetDate, "09:00", "10:00")
	slots := listSlots(t, env, userToken, roomID, targetDate)
	if len(slots) == 0 {
		t.Fatalf("expected available slots")
	}

	booking := createBooking(t, env, userToken, slots[0].ID)
	if booking.Status != domain.BookingStatusActive {
		t.Fatalf("expected active booking")
	}
}

func TestCancelBookingFlow(t *testing.T) {
	env := newTestEnv(t)

	adminToken := loginToken(t, env, "admin")
	userToken := loginToken(t, env, "user")

	roomID := createRoom(t, env, adminToken, "E2E Cancel")
	targetDate := time.Now().UTC().AddDate(0, 0, 1)
	createSchedule(t, env, adminToken, roomID, targetDate, "09:00", "10:00")
	slots := listSlots(t, env, userToken, roomID, targetDate)
	booking := createBooking(t, env, userToken, slots[0].ID)

	cancelled := cancelBooking(t, env, userToken, booking.ID)
	if cancelled.Status != domain.BookingStatusCancelled {
		t.Fatalf("expected cancelled booking")
	}

	cancelledAgain := cancelBooking(t, env, userToken, booking.ID)
	if cancelledAgain.Status != domain.BookingStatusCancelled {
		t.Fatalf("expected idempotent cancel result")
	}
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	dbURL := os.Getenv("E2E_DB_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/room_booking?sslmode=disable"
	}

	store, err := postgres.NewStore(ctx, dbURL)
	if err != nil {
		t.Skipf("postgres is unavailable for e2e tests: %v", err)
	}
	t.Cleanup(store.Close)

	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	if _, err := store.DB.ExecContext(ctx, `TRUNCATE TABLE bookings, slots, schedules, rooms, users RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("failed to cleanup test database: %v", err)
	}

	userRepository := postgres.NewUserRepository(store)
	now := time.Now().UTC()
	if _, err := userRepository.Create(ctx, domain.User{
		ID:        service.AdminUserID,
		Email:     "admin@dummy.local",
		Role:      domain.RoleAdmin,
		CreatedAt: now,
	}); err != nil {
		t.Fatalf("failed to seed admin user: %v", err)
	}
	if _, err := userRepository.Create(ctx, domain.User{
		ID:        service.RegularUserID,
		Email:     "user@dummy.local",
		Role:      domain.RoleUser,
		CreatedAt: now,
	}); err != nil {
		t.Fatalf("failed to seed regular user: %v", err)
	}

	tokens := jwtadapter.NewTokenService("test-secret")
	authService := service.NewAuthService(tokens, userRepository)
	roomRepository := postgres.NewRoomRepository(store)
	scheduleRepository := postgres.NewScheduleRepository(store)
	slotRepository := postgres.NewSlotRepository(store)
	bookingRepository := postgres.NewBookingRepository(store)

	roomService := service.NewRoomService(roomRepository)
	scheduleService := service.NewScheduleService(scheduleRepository, roomRepository)
	slotService := service.NewSlotService(slotRepository, roomRepository)
	bookingService := service.NewBookingService(bookingRepository, slotRepository, service.NewSystemClock(), conferenceadapter.NewMockService("ok"))

	router := httpadapter.NewRouter(
		tokens,
		handlers.NewInfoHandler(),
		handlers.NewAuthHandler(authService),
		handlers.NewRoomHandler(roomService),
		handlers.NewScheduleHandler(scheduleService),
		handlers.NewSlotHandler(slotService),
		handlers.NewBookingHandler(bookingService),
	)

	return &testEnv{router: router}
}

func loginToken(t *testing.T, env *testEnv, role string) string {
	t.Helper()

	status, body := doJSONRequest(t, env, http.MethodPost, "/dummyLogin", "", map[string]any{"role": role})
	if status != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, status)
	}

	var payload map[string]string
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("failed to unmarshal token response: %v", err)
	}
	if payload["token"] == "" {
		t.Fatalf("expected token")
	}
	return payload["token"]
}

func createRoom(t *testing.T, env *testEnv, adminToken, name string) string {
	t.Helper()

	status, body := doJSONRequest(t, env, http.MethodPost, "/rooms/create", adminToken, map[string]any{"name": name})
	if status != http.StatusCreated {
		t.Fatalf("expected %d, got %d", http.StatusCreated, status)
	}

	var payload struct {
		Room domain.Room `json:"room"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("failed to unmarshal room response: %v", err)
	}
	if payload.Room.ID == "" {
		t.Fatalf("expected room id")
	}

	return payload.Room.ID
}

func createSchedule(t *testing.T, env *testEnv, adminToken, roomID string, date time.Time, start, end string) {
	t.Helper()

	body := map[string]any{
		"roomId":     roomID,
		"daysOfWeek": []int{weekdayNumber(date.Weekday())},
		"startTime":  start,
		"endTime":    end,
	}
	status, _ := doJSONRequest(t, env, http.MethodPost, "/rooms/"+roomID+"/schedule/create", adminToken, body)
	if status != http.StatusCreated {
		t.Fatalf("expected %d, got %d", http.StatusCreated, status)
	}
}

func listSlots(t *testing.T, env *testEnv, token, roomID string, date time.Time) []domain.Slot {
	t.Helper()

	path := fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, date.Format("2006-01-02"))
	status, body := doJSONRequest(t, env, http.MethodGet, path, token, nil)
	if status != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, status)
	}

	var payload struct {
		Slots []domain.Slot `json:"slots"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("failed to unmarshal slots response: %v", err)
	}
	return payload.Slots
}

func createBooking(t *testing.T, env *testEnv, userToken, slotID string) domain.Booking {
	t.Helper()

	status, body := doJSONRequest(t, env, http.MethodPost, "/bookings/create", userToken, map[string]any{"slotId": slotID})
	if status != http.StatusCreated {
		t.Fatalf("expected %d, got %d", http.StatusCreated, status)
	}

	var payload struct {
		Booking domain.Booking `json:"booking"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("failed to unmarshal booking response: %v", err)
	}
	return payload.Booking
}

func cancelBooking(t *testing.T, env *testEnv, userToken, bookingID string) domain.Booking {
	t.Helper()

	status, body := doJSONRequest(t, env, http.MethodPost, "/bookings/"+bookingID+"/cancel", userToken, nil)
	if status != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, status)
	}

	var payload struct {
		Booking domain.Booking `json:"booking"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("failed to unmarshal cancel response: %v", err)
	}
	return payload.Booking
}

func doJSONRequest(t *testing.T, env *testEnv, method, path, token string, body any) (int, []byte) {
	t.Helper()

	var reqBody []byte
	var err error
	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("failed to marshal request: %v", err)
		}
	}

	req := httptest.NewRequest(method, path, bytes.NewBuffer(reqBody))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	env.router.ServeHTTP(rec, req)

	return rec.Code, rec.Body.Bytes()
}

func weekdayNumber(weekday time.Weekday) int {
	if weekday == time.Sunday {
		return 7
	}
	return int(weekday)
}
