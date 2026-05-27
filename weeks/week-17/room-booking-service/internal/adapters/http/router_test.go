package http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	conferenceadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/conference"
	jwtadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/jwt"
	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/handlers"
	"github.com/CodebyTecs/room-booking-service/internal/repository/memory"
	"github.com/CodebyTecs/room-booking-service/internal/service"
)

type paginationDTO struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

func TestInfoEndpointReturns200(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/_info", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.Code)
	}
}

func TestDummyLoginAdminReturnsToken(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewBufferString(`{"role":"admin"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.Code)
	}

	var payload map[string]string
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if payload["token"] == "" {
		t.Fatalf("expected non-empty token")
	}
}

func TestDummyLoginInvalidRoleReturns400(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewBufferString(`{"role":"manager"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.Code)
	}

	assertErrorCode(t, resp.Body.Bytes(), "INVALID_REQUEST")
}

func TestRegisterAndLoginFlow(t *testing.T) {
	router := newTestRouter()

	registerReq := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"email":"user@example.com","password":"secret123","role":"user"}`))
	registerReq.Header.Set("Content-Type", "application/json")
	registerResp := httptest.NewRecorder()
	router.ServeHTTP(registerResp, registerReq)

	if registerResp.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, registerResp.Code)
	}

	loginReq := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"user@example.com","password":"secret123"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	loginResp := httptest.NewRecorder()
	router.ServeHTTP(loginResp, loginReq)

	if loginResp.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, loginResp.Code)
	}

	var payload map[string]string
	if err := json.Unmarshal(loginResp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to unmarshal login response: %v", err)
	}
	if payload["token"] == "" {
		t.Fatalf("expected token")
	}
}

func TestLoginInvalidCredentialsReturns401(t *testing.T) {
	router := newTestRouter()

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"missing@example.com","password":"bad"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, resp.Code)
	}
	assertErrorCode(t, resp.Body.Bytes(), "UNAUTHORIZED")
}

func TestProtectedRouteWithoutTokenReturns401(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, resp.Code)
	}

	assertErrorCode(t, resp.Body.Bytes(), "UNAUTHORIZED")
}

func TestCreateRoomAsAdminReturns201(t *testing.T) {
	router := newTestRouter()
	adminToken := issueToken(t, router, "admin")

	req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString(`{"name":"Alpha","description":"First","capacity":8}`))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, resp.Code)
	}

	var payload struct {
		Room domain.Room `json:"room"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if payload.Room.ID == "" || payload.Room.Name != "Alpha" {
		t.Fatalf("unexpected room payload")
	}
}

func TestCreateRoomAsUserReturns403(t *testing.T) {
	router := newTestRouter()
	userToken := issueToken(t, router, "user")

	req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString(`{"name":"Alpha"}`))
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, resp.Code)
	}

	assertErrorCode(t, resp.Body.Bytes(), "FORBIDDEN")
}

func TestScheduleCreateFlowAndConflict(t *testing.T) {
	router := newTestRouter()
	adminToken := issueToken(t, router, "admin")
	roomID := createRoom(t, router, adminToken, "Omega")

	date := time.Now().UTC().AddDate(0, 0, 1)
	createSchedule(t, router, adminToken, roomID, date, "09:00", "12:00", http.StatusCreated)
	createSchedule(t, router, adminToken, roomID, date, "09:00", "12:00", http.StatusConflict)
}

func TestScheduleCreateReturns404ForMissingRoom(t *testing.T) {
	router := newTestRouter()
	adminToken := issueToken(t, router, "admin")
	date := time.Now().UTC().AddDate(0, 0, 1)

	roomID := "11111111-1111-4111-8111-111111111111"
	body := fmt.Sprintf(`{"roomId":"%s","daysOfWeek":[%d],"startTime":"09:00","endTime":"10:00"}`,
		roomID, dayNumber(date.Weekday()))
	req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID+"/schedule/create", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, resp.Code)
	}
	assertErrorCode(t, resp.Body.Bytes(), "ROOM_NOT_FOUND")
}

func TestSlotsListRequiresDate(t *testing.T) {
	router := newTestRouter()
	adminToken := issueToken(t, router, "admin")
	roomID := createRoom(t, router, adminToken, "R1")

	req := httptest.NewRequest(http.MethodGet, "/rooms/"+roomID+"/slots/list", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.Code)
	}
}

func TestSlotsListReturnsEmptyWithoutSchedule(t *testing.T) {
	router := newTestRouter()
	adminToken := issueToken(t, router, "admin")
	roomID := createRoom(t, router, adminToken, "R1")
	date := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")

	req := httptest.NewRequest(http.MethodGet, "/rooms/"+roomID+"/slots/list?date="+date, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.Code)
	}

	var payload struct {
		Slots []domain.Slot `json:"slots"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if len(payload.Slots) != 0 {
		t.Fatalf("expected empty slots")
	}
}

func TestSlotsListReturnsGeneratedSlots(t *testing.T) {
	router := newTestRouter()
	adminToken := issueToken(t, router, "admin")
	roomID := createRoom(t, router, adminToken, "R1")
	date := time.Now().UTC().AddDate(0, 0, 1)
	createSchedule(t, router, adminToken, roomID, date, "09:00", "10:00", http.StatusCreated)

	slots := listSlots(t, router, adminToken, roomID, date)
	if len(slots) != 2 {
		t.Fatalf("expected 2 slots, got %d", len(slots))
	}
	if slots[0].ID == "" || slots[1].ID == "" {
		t.Fatalf("expected slot ids")
	}
}

func TestCreateBookingAndConflict(t *testing.T) {
	router := newTestRouter()
	adminToken := issueToken(t, router, "admin")
	userToken := issueToken(t, router, "user")
	roomID := createRoom(t, router, adminToken, "R1")
	date := time.Now().UTC().AddDate(0, 0, 1)
	createSchedule(t, router, adminToken, roomID, date, "09:00", "10:00", http.StatusCreated)
	slotID := listSlots(t, router, adminToken, roomID, date)[0].ID

	createBooking(t, router, userToken, slotID, http.StatusCreated)
	createBooking(t, router, userToken, slotID, http.StatusConflict)
}

func TestCreateBookingInPastReturns400(t *testing.T) {
	router := newTestRouter()
	adminToken := issueToken(t, router, "admin")
	userToken := issueToken(t, router, "user")
	roomID := createRoom(t, router, adminToken, "R1")
	date := time.Now().UTC().AddDate(0, 0, -1)
	createSchedule(t, router, adminToken, roomID, date, "09:00", "10:00", http.StatusCreated)
	slots := listSlots(t, router, adminToken, roomID, date)
	if len(slots) == 0 {
		t.Fatalf("expected slots for past date")
	}

	createBooking(t, router, userToken, slots[0].ID, http.StatusBadRequest)
}

func TestBookingsMyReturnsFutureBookings(t *testing.T) {
	router := newTestRouter()
	adminToken := issueToken(t, router, "admin")
	userToken := issueToken(t, router, "user")
	roomID := createRoom(t, router, adminToken, "R1")
	date := time.Now().UTC().AddDate(0, 0, 1)
	createSchedule(t, router, adminToken, roomID, date, "09:00", "10:00", http.StatusCreated)
	slotID := listSlots(t, router, adminToken, roomID, date)[0].ID
	createBooking(t, router, userToken, slotID, http.StatusCreated)

	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.Code)
	}

	var payload struct {
		Bookings []domain.Booking `json:"bookings"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if len(payload.Bookings) != 1 {
		t.Fatalf("expected 1 booking, got %d", len(payload.Bookings))
	}
}

func TestBookingsListAdminPagination(t *testing.T) {
	router := newTestRouter()
	adminToken := issueToken(t, router, "admin")
	userToken := issueToken(t, router, "user")
	roomID := createRoom(t, router, adminToken, "R1")
	date := time.Now().UTC().AddDate(0, 0, 1)
	createSchedule(t, router, adminToken, roomID, date, "09:00", "10:00", http.StatusCreated)
	slots := listSlots(t, router, adminToken, roomID, date)
	createBooking(t, router, userToken, slots[0].ID, http.StatusCreated)
	createBooking(t, router, userToken, slots[1].ID, http.StatusCreated)

	req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=1&pageSize=1", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.Code)
	}

	var payload struct {
		Bookings   []domain.Booking `json:"bookings"`
		Pagination paginationDTO    `json:"pagination"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if len(payload.Bookings) != 1 {
		t.Fatalf("expected 1 booking on page, got %d", len(payload.Bookings))
	}
	if payload.Pagination.Total < 2 {
		t.Fatalf("expected total >= 2, got %d", payload.Pagination.Total)
	}
}

func TestCancelBookingIsIdempotent(t *testing.T) {
	router := newTestRouter()
	adminToken := issueToken(t, router, "admin")
	userToken := issueToken(t, router, "user")
	roomID := createRoom(t, router, adminToken, "R1")
	date := time.Now().UTC().AddDate(0, 0, 1)
	createSchedule(t, router, adminToken, roomID, date, "09:00", "10:00", http.StatusCreated)
	slotID := listSlots(t, router, adminToken, roomID, date)[0].ID
	booking := createBooking(t, router, userToken, slotID, http.StatusCreated)

	cancelBooking(t, router, userToken, booking.ID, http.StatusOK)
	cancelled := cancelBooking(t, router, userToken, booking.ID, http.StatusOK)
	if cancelled.Status != domain.BookingStatusCancelled {
		t.Fatalf("expected cancelled status")
	}
}

func TestAdminCannotCreateBooking(t *testing.T) {
	router := newTestRouter()
	adminToken := issueToken(t, router, "admin")

	req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewBufferString(`{"slotId":"11111111-1111-4111-8111-111111111111"}`))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, resp.Code)
	}
}

func newTestRouter() http.Handler {
	tokens := jwtadapter.NewTokenService("test-secret")
	userRepository := memory.NewUserRepository()
	authService := service.NewAuthService(tokens, userRepository)

	roomRepository := memory.NewRoomRepository()
	scheduleRepository := memory.NewScheduleRepository()
	slotRepository := memory.NewSlotRepository(scheduleRepository)
	bookingRepository := memory.NewBookingRepository()

	slotRepository.SetBookingRepository(bookingRepository)
	bookingRepository.SetSlotRepository(slotRepository)

	roomService := service.NewRoomService(roomRepository)
	scheduleService := service.NewScheduleService(scheduleRepository, roomRepository)
	slotService := service.NewSlotService(slotRepository, roomRepository)
	bookingService := service.NewBookingService(bookingRepository, slotRepository, service.NewSystemClock(), conferenceadapter.NewMockService("ok"))

	return NewRouter(
		tokens,
		handlers.NewInfoHandler(),
		handlers.NewAuthHandler(authService),
		handlers.NewRoomHandler(roomService),
		handlers.NewScheduleHandler(scheduleService),
		handlers.NewSlotHandler(slotService),
		handlers.NewBookingHandler(bookingService),
	)
}

func issueToken(t *testing.T, router http.Handler, role string) string {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewBufferString(`{"role":"`+role+`"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.Code)
	}

	var payload map[string]string
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to unmarshal token response: %v", err)
	}

	if payload["token"] == "" {
		t.Fatalf("token is empty")
	}

	return payload["token"]
}

func createRoom(t *testing.T, router http.Handler, adminToken string, name string) string {
	t.Helper()

	body := fmt.Sprintf(`{"name":"%s"}`, name)
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, resp.Code)
	}

	var payload struct {
		Room domain.Room `json:"room"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to unmarshal create room response: %v", err)
	}

	if payload.Room.ID == "" {
		t.Fatalf("expected room id")
	}
	return payload.Room.ID
}

func createSchedule(t *testing.T, router http.Handler, adminToken string, roomID string, date time.Time, start string, end string, expectedStatus int) {
	t.Helper()

	body := fmt.Sprintf(`{"roomId":"%s","daysOfWeek":[%d],"startTime":"%s","endTime":"%s"}`,
		roomID,
		dayNumber(date.Weekday()),
		start,
		end,
	)
	req := httptest.NewRequest(http.MethodPost, "/rooms/"+roomID+"/schedule/create", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != expectedStatus {
		t.Fatalf("expected status %d, got %d", expectedStatus, resp.Code)
	}
}

func listSlots(t *testing.T, router http.Handler, token string, roomID string, date time.Time) []domain.Slot {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/rooms/"+roomID+"/slots/list?date="+date.Format("2006-01-02"), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.Code)
	}

	var payload struct {
		Slots []domain.Slot `json:"slots"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to unmarshal slots response: %v", err)
	}
	return payload.Slots
}

func createBooking(t *testing.T, router http.Handler, userToken string, slotID string, expectedStatus int) domain.Booking {
	t.Helper()

	body := fmt.Sprintf(`{"slotId":"%s"}`, slotID)
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != expectedStatus {
		t.Fatalf("expected status %d, got %d", expectedStatus, resp.Code)
	}
	if expectedStatus != http.StatusCreated {
		return domain.Booking{}
	}

	var payload struct {
		Booking domain.Booking `json:"booking"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to unmarshal booking response: %v", err)
	}
	return payload.Booking
}

func cancelBooking(t *testing.T, router http.Handler, userToken string, bookingID string, expectedStatus int) domain.Booking {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/bookings/"+bookingID+"/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != expectedStatus {
		t.Fatalf("expected status %d, got %d", expectedStatus, resp.Code)
	}

	var payload struct {
		Booking domain.Booking `json:"booking"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to unmarshal cancel response: %v", err)
	}
	return payload.Booking
}

func dayNumber(weekday time.Weekday) int {
	if weekday == time.Sunday {
		return 7
	}
	return int(weekday)
}

func assertErrorCode(t *testing.T, body []byte, expectedCode string) {
	t.Helper()

	var payload map[string]map[string]string
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("failed to unmarshal error response: %v", err)
	}

	errorObject, ok := payload["error"]
	if !ok {
		t.Fatalf("expected error object")
	}

	if errorObject["code"] != expectedCode {
		t.Fatalf("expected error code %s, got %s", expectedCode, errorObject["code"])
	}
}
