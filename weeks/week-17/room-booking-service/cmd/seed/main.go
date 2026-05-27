package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/config"
	"github.com/CodebyTecs/room-booking-service/internal/repository/postgres"
	"github.com/CodebyTecs/room-booking-service/internal/service"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

const (
	roomOneID     = "11111111-1111-4111-8111-111111111111"
	roomTwoID     = "22222222-2222-4222-8222-222222222222"
	scheduleOneID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	scheduleTwoID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	store, err := postgres.NewStore(ctx, cfg.DBURL)
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}
	defer store.Close()

	if err := store.Migrate(ctx); err != nil {
		log.Fatalf("failed to migrate db: %v", err)
	}

	if err := seedUsers(ctx, store.DB); err != nil {
		log.Fatalf("failed to seed users: %v", err)
	}

	if err := seedRoomsAndSchedules(ctx, store.DB); err != nil {
		log.Fatalf("failed to seed rooms and schedules: %v", err)
	}

	log.Println("seed completed")
}

func seedUsers(ctx context.Context, db *sql.DB) error {
	adminHash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	userHash, err := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	if _, err := db.ExecContext(ctx,
		`INSERT INTO users (id, email, role, password_hash, created_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (id) DO UPDATE
		 SET email = EXCLUDED.email, role = EXCLUDED.role, password_hash = EXCLUDED.password_hash`,
		service.AdminUserID,
		"admin@dummy.local",
		"admin",
		string(adminHash),
		now,
	); err != nil {
		return err
	}

	if _, err := db.ExecContext(ctx,
		`INSERT INTO users (id, email, role, password_hash, created_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (id) DO UPDATE
		 SET email = EXCLUDED.email, role = EXCLUDED.role, password_hash = EXCLUDED.password_hash`,
		service.RegularUserID,
		"user@dummy.local",
		"user",
		string(userHash),
		now,
	); err != nil {
		return err
	}

	return nil
}

func seedRoomsAndSchedules(ctx context.Context, db *sql.DB) error {
	now := time.Now().UTC()

	if _, err := db.ExecContext(ctx,
		`INSERT INTO rooms (id, name, description, capacity, created_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (id) DO UPDATE
		 SET name = EXCLUDED.name, description = EXCLUDED.description, capacity = EXCLUDED.capacity`,
		roomOneID,
		"Blue Room",
		"Main meeting room",
		8,
		now,
	); err != nil {
		return err
	}

	if _, err := db.ExecContext(ctx,
		`INSERT INTO rooms (id, name, description, capacity, created_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (id) DO UPDATE
		 SET name = EXCLUDED.name, description = EXCLUDED.description, capacity = EXCLUDED.capacity`,
		roomTwoID,
		"Green Room",
		"Second meeting room",
		6,
		now,
	); err != nil {
		return err
	}

	if _, err := db.ExecContext(ctx,
		`INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (room_id) DO UPDATE
		 SET id = EXCLUDED.id, days_of_week = EXCLUDED.days_of_week, start_time = EXCLUDED.start_time, end_time = EXCLUDED.end_time`,
		scheduleOneID,
		roomOneID,
		pq.Array([]int64{1, 2, 3, 4, 5}),
		"09:00",
		"18:00",
	); err != nil {
		return err
	}

	if _, err := db.ExecContext(ctx,
		`INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (room_id) DO UPDATE
		 SET id = EXCLUDED.id, days_of_week = EXCLUDED.days_of_week, start_time = EXCLUDED.start_time, end_time = EXCLUDED.end_time`,
		scheduleTwoID,
		roomTwoID,
		pq.Array([]int64{1, 2, 3, 4, 5}),
		"10:00",
		"17:00",
	); err != nil {
		return err
	}

	return nil
}
