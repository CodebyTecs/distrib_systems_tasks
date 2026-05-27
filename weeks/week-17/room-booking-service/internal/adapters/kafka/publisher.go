package kafka

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/segmentio/kafka-go"
)

type Publisher struct {
	writer *kafka.Writer
}

func NewPublisher(brokersText string, topic string) *Publisher {
	brokers := splitBrokers(brokersText)
	if topic == "" {
		topic = "booking-events"
	}

	return &Publisher{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Topic:    topic,
			Balancer: &kafka.LeastBytes{},
		},
	}
}

func (p *Publisher) PublishBookingCreated(ctx context.Context, booking domain.Booking) error {
	event := map[string]any{
		"type":      "booking.created",
		"id":        booking.ID,
		"slotId":    booking.SlotID,
		"userId":    booking.UserID,
		"status":    booking.Status,
		"createdAt": booking.CreatedAt,
		"date":      eventDate(booking.CreatedAt),
	}

	if booking.ConferenceLink != nil {
		event["conferenceLink"] = *booking.ConferenceLink
	}

	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(booking.ID),
		Value: data,
	})
}

func (p *Publisher) Close() error {
	return p.writer.Close()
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

func eventDate(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format("2006-01-02")
}
