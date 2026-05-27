package config

import "os"

type Config struct {
	HTTPPort           string
	DBURL              string
	JWTSecret          string
	ConferenceMockMode string
	KafkaBrokers       string
	KafkaTopic         string
}

func Load() Config {
	return Config{
		HTTPPort:           envOrDefault("HTTP_PORT", "8152"),
		DBURL:              envOrDefault("DB_URL", "postgres://postgres:postgres@db:5432/room_booking?sslmode=disable"),
		JWTSecret:          envOrDefault("JWT_SECRET", "test-secret"),
		ConferenceMockMode: envOrDefault("CONFERENCE_MOCK_MODE", "ok"),
		KafkaBrokers:       envOrDefault("KAFKA_BROKERS", "kafka:9092"),
		KafkaTopic:         envOrDefault("KAFKA_TOPIC", "booking-events"),
	}
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
