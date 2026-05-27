package postgres

import (
	"context"
	"database/sql"

	_ "github.com/lib/pq"
)

type Store struct {
	DB *sql.DB
}

func NewStore(ctx context.Context, dbURL string) (*Store, error) {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{DB: db}, nil
}

func (s *Store) Close() {
	if s != nil && s.DB != nil {
		_ = s.DB.Close()
	}
}

func (s *Store) Migrate(ctx context.Context) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY,
			email TEXT,
			role TEXT NOT NULL,
			password_hash TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS rooms (
			id UUID PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			capacity INT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS schedules (
			id UUID PRIMARY KEY,
			room_id UUID NOT NULL UNIQUE REFERENCES rooms(id) ON DELETE CASCADE,
			days_of_week SMALLINT[] NOT NULL,
			start_time TEXT NOT NULL,
			end_time TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS slots (
			id UUID PRIMARY KEY,
			room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
			start_at TIMESTAMPTZ NOT NULL,
			end_at TIMESTAMPTZ NOT NULL,
			UNIQUE (room_id, start_at, end_at)
		)`,
		`CREATE TABLE IF NOT EXISTS bookings (
			id UUID PRIMARY KEY,
			slot_id UUID NOT NULL REFERENCES slots(id) ON DELETE CASCADE,
			user_id UUID NOT NULL REFERENCES users(id),
			status TEXT NOT NULL,
			conference_link TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_slots_room_start ON slots(room_id, start_at)`,
		`CREATE INDEX IF NOT EXISTS idx_bookings_user_created ON bookings(user_id, created_at DESC)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_users_email ON users(email)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_bookings_slot_active ON bookings(slot_id) WHERE status = 'active'`,
	}

	for _, query := range queries {
		if _, err := s.DB.ExecContext(ctx, query); err != nil {
			return err
		}
	}

	return nil
}
