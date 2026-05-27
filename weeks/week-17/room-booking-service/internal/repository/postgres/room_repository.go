package postgres

import (
	"context"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

type RoomRepository struct {
	store *Store
}

func NewRoomRepository(store *Store) *RoomRepository {
	return &RoomRepository{store: store}
}

func (r *RoomRepository) Create(ctx context.Context, room domain.Room) (domain.Room, error) {
	createdAt := time.Now().UTC()
	if room.CreatedAt != nil {
		createdAt = *room.CreatedAt
	}

	var saved domain.Room
	var savedCreatedAt time.Time
	if err := r.store.DB.QueryRowContext(ctx,
		`INSERT INTO rooms (id, name, description, capacity, created_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, name, description, capacity, created_at`,
		room.ID,
		room.Name,
		room.Description,
		room.Capacity,
		createdAt,
	).Scan(
		&saved.ID,
		&saved.Name,
		&saved.Description,
		&saved.Capacity,
		&savedCreatedAt,
	); err != nil {
		return domain.Room{}, err
	}
	saved.CreatedAt = &savedCreatedAt

	return saved, nil
}

func (r *RoomRepository) List(ctx context.Context) ([]domain.Room, error) {
	rows, err := r.store.DB.QueryContext(ctx,
		`SELECT id, name, description, capacity, created_at
		 FROM rooms
		 ORDER BY created_at ASC, id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rooms := make([]domain.Room, 0)
	for rows.Next() {
		var room domain.Room
		var createdAt time.Time
		if err := rows.Scan(&room.ID, &room.Name, &room.Description, &room.Capacity, &createdAt); err != nil {
			return nil, err
		}
		room.CreatedAt = &createdAt
		rooms = append(rooms, room)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rooms, nil
}

func (r *RoomRepository) Exists(ctx context.Context, roomID string) (bool, error) {
	var exists bool
	if err := r.store.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM rooms WHERE id = $1)`,
		roomID,
	).Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}
