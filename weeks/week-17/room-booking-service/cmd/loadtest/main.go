//go:build loadtest

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	conferenceadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/conference"
	httpadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/http"
	jwtadapter "github.com/CodebyTecs/room-booking-service/internal/adapters/jwt"
	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/handlers"
	"github.com/CodebyTecs/room-booking-service/internal/repository/memory"
	"github.com/CodebyTecs/room-booking-service/internal/service"
)

type loadConfig struct {
	Requests    int
	Concurrency int
	TargetRPS   int
}

type loadResult struct {
	Requests        int
	Concurrency     int
	SuccessRequests int64
	SuccessRate     float64
	Duration        time.Duration
	RPS             float64
	AvgLatency      time.Duration
	P50Latency      time.Duration
	P95Latency      time.Duration
	P99Latency      time.Duration
	StatusCounts    map[int]int
}

func main() {
	cfg := loadConfig{
		Requests:    envInt("LOADTEST_REQUESTS", 500),
		Concurrency: envInt("LOADTEST_CONCURRENCY", 20),
		TargetRPS:   envInt("LOADTEST_TARGET_RPS", 500),
	}
	if cfg.Requests > 500 {
		cfg.Requests = 500
	}
	if cfg.Concurrency > 100 {
		cfg.Concurrency = 100
	}
	if cfg.TargetRPS > 500 {
		cfg.TargetRPS = 500
	}

	router, err := buildRouter()
	if err != nil {
		fatalf("failed to build router: %v", err)
	}

	adminToken, err := issueToken(router, domain.RoleAdmin)
	if err != nil {
		fatalf("failed to issue admin token: %v", err)
	}

	userToken, err := issueToken(router, domain.RoleUser)
	if err != nil {
		fatalf("failed to issue user token: %v", err)
	}

	roomID, err := createRoom(router, adminToken, "Load Test Room")
	if err != nil {
		fatalf("failed to create room: %v", err)
	}

	targetDate := time.Now().UTC().AddDate(0, 0, 1)
	if err := createSchedule(router, adminToken, roomID, targetDate, "09:00", "19:00"); err != nil {
		fatalf("failed to create schedule: %v", err)
	}

	result := runLoad(router, userToken, roomID, targetDate, cfg)
	printResult(result)
}

func buildRouter() (http.Handler, error) {
	tokens := jwtadapter.NewTokenService("loadtest-secret")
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

	return httpadapter.NewRouter(
		tokens,
		handlers.NewInfoHandler(),
		handlers.NewAuthHandler(authService),
		handlers.NewRoomHandler(roomService),
		handlers.NewScheduleHandler(scheduleService),
		handlers.NewSlotHandler(slotService),
		handlers.NewBookingHandler(bookingService),
	), nil
}

func issueToken(router http.Handler, role domain.Role) (string, error) {
	body := map[string]any{"role": string(role)}
	status, payload, err := doJSONRequest(router, http.MethodPost, "/dummyLogin", "", body)
	if err != nil {
		return "", err
	}
	if status != http.StatusOK {
		return "", fmt.Errorf("unexpected status: %d", status)
	}
	token, ok := payload["token"].(string)
	if !ok || token == "" {
		return "", fmt.Errorf("token not found in response")
	}
	return token, nil
}

func createRoom(router http.Handler, adminToken string, name string) (string, error) {
	status, payload, err := doJSONRequest(router, http.MethodPost, "/rooms/create", adminToken, map[string]any{"name": name})
	if err != nil {
		return "", err
	}
	if status != http.StatusCreated {
		return "", fmt.Errorf("unexpected status: %d", status)
	}

	room, ok := payload["room"].(map[string]any)
	if !ok {
		return "", fmt.Errorf("invalid room payload")
	}
	roomID, ok := room["id"].(string)
	if !ok || roomID == "" {
		return "", fmt.Errorf("empty room id")
	}
	return roomID, nil
}

func createSchedule(router http.Handler, adminToken, roomID string, date time.Time, start, end string) error {
	body := map[string]any{
		"roomId":     roomID,
		"daysOfWeek": []int{weekdayNumber(date.Weekday())},
		"startTime":  start,
		"endTime":    end,
	}
	status, _, err := doJSONRequest(router, http.MethodPost, "/rooms/"+roomID+"/schedule/create", adminToken, body)
	if err != nil {
		return err
	}
	if status != http.StatusCreated {
		return fmt.Errorf("unexpected status: %d", status)
	}
	return nil
}

func runLoad(router http.Handler, token, roomID string, date time.Time, cfg loadConfig) loadResult {
	path := fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, date.Format("2006-01-02"))
	durations := make([]time.Duration, 0, cfg.Requests)
	statusCounts := make(map[int]int)

	var mu sync.Mutex
	var success int64
	jobs := make(chan struct{}, cfg.Requests)
	var wg sync.WaitGroup
	var limiter <-chan time.Time
	var ticker *time.Ticker
	if cfg.TargetRPS > 0 {
		interval := time.Second / time.Duration(cfg.TargetRPS)
		if interval <= 0 {
			interval = time.Nanosecond
		}
		ticker = time.NewTicker(interval)
		limiter = ticker.C
		defer ticker.Stop()
	}

	start := time.Now()
	for i := 0; i < cfg.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				if limiter != nil {
					<-limiter
				}

				req := httptest.NewRequest(http.MethodGet, path, nil)
				req.Header.Set("Authorization", "Bearer "+token)

				rec := httptest.NewRecorder()
				begin := time.Now()
				router.ServeHTTP(rec, req)
				latency := time.Since(begin)

				if rec.Code == http.StatusOK {
					atomic.AddInt64(&success, 1)
				}

				mu.Lock()
				durations = append(durations, latency)
				statusCounts[rec.Code]++
				mu.Unlock()
			}
		}()
	}

	for i := 0; i < cfg.Requests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)
	wg.Wait()

	totalDuration := time.Since(start)
	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })

	var sum time.Duration
	for _, value := range durations {
		sum += value
	}

	successRate := 0.0
	if cfg.Requests > 0 {
		successRate = float64(success) * 100 / float64(cfg.Requests)
	}

	rps := 0.0
	if totalDuration > 0 {
		rps = float64(cfg.Requests) / totalDuration.Seconds()
	}

	return loadResult{
		Requests:        cfg.Requests,
		Concurrency:     cfg.Concurrency,
		SuccessRequests: success,
		SuccessRate:     successRate,
		Duration:        totalDuration,
		RPS:             rps,
		AvgLatency:      average(sum, len(durations)),
		P50Latency:      percentile(durations, 50),
		P95Latency:      percentile(durations, 95),
		P99Latency:      percentile(durations, 99),
		StatusCounts:    statusCounts,
	}
}

func printResult(result loadResult) {
	fmt.Printf("requests=%d\n", result.Requests)
	fmt.Printf("concurrency=%d\n", result.Concurrency)
	fmt.Printf("duration=%s\n", result.Duration)
	fmt.Printf("success=%d\n", result.SuccessRequests)
	fmt.Printf("success_rate=%.2f%%\n", result.SuccessRate)
	fmt.Printf("rps=%.2f\n", result.RPS)
	fmt.Printf("latency_avg=%s\n", result.AvgLatency)
	fmt.Printf("latency_p50=%s\n", result.P50Latency)
	fmt.Printf("latency_p95=%s\n", result.P95Latency)
	fmt.Printf("latency_p99=%s\n", result.P99Latency)
	fmt.Printf("status_codes=%v\n", result.StatusCounts)
}

func doJSONRequest(router http.Handler, method, path, token string, body any) (int, map[string]any, error) {
	var reqBody []byte
	var err error
	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			return 0, nil, err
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
	router.ServeHTTP(rec, req)

	if strings.TrimSpace(rec.Body.String()) == "" {
		return rec.Code, map[string]any{}, nil
	}

	payload := make(map[string]any)
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		return rec.Code, nil, err
	}

	return rec.Code, payload, nil
}

func average(sum time.Duration, count int) time.Duration {
	if count == 0 {
		return 0
	}
	return time.Duration(int64(sum) / int64(count))
}

func percentile(values []time.Duration, p int) time.Duration {
	if len(values) == 0 {
		return 0
	}
	if p <= 0 {
		return values[0]
	}
	if p >= 100 {
		return values[len(values)-1]
	}
	index := (len(values)*p - 1) / 100
	if index < 0 {
		index = 0
	}
	if index >= len(values) {
		index = len(values) - 1
	}
	return values[index]
}

func envInt(name string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func weekdayNumber(weekday time.Weekday) int {
	if weekday == time.Sunday {
		return 7
	}
	return int(weekday)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
