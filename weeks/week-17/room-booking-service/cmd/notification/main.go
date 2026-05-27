package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/adapters/logging"
	"github.com/segmentio/kafka-go"
)

func main() {
	logging.Init()

	port := envOrDefault("NOTIFICATION_HTTP_PORT", "8160")
	brokers := splitBrokers(envOrDefault("KAFKA_BROKERS", "kafka:9092"))
	topic := envOrDefault("KAFKA_TOPIC", "booking-events")
	groupID := envOrDefault("KAFKA_GROUP_ID", "notification-service")

	go runHealthServer(port)

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 1,
		MaxBytes: 10e6,
	})
	defer reader.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	slog.Info("notification service started", "topic", topic)
	for {
		message, err := reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("failed to read kafka message", "error", err)
			time.Sleep(time.Second)
			continue
		}

		slog.Info("booking notification", "message", string(message.Value))
	}
}

func runHealthServer(port string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		slog.Error("notification health server stopped", "error", err)
	}
}

func envOrDefault(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func splitBrokers(text string) []string {
	parts := strings.Split(text, ",")
	brokers := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			brokers = append(brokers, part)
		}
	}
	if len(brokers) == 0 {
		brokers = append(brokers, "kafka:9092")
	}
	return brokers
}
