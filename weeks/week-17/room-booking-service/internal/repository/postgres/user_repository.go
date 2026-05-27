package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

type UserRepository struct {
	store *Store
}

func NewUserRepository(store *Store) *UserRepository {
	return &UserRepository{store: store}
}

func (r *UserRepository) Create(ctx context.Context, user domain.User) (domain.User, error) {
	createdAt := time.Now().UTC()
	if !user.CreatedAt.IsZero() {
		createdAt = user.CreatedAt
	}
	email := strings.ToLower(strings.TrimSpace(user.Email))

	var saved domain.User
	var role string
	if err := r.store.DB.QueryRowContext(ctx,
		`INSERT INTO users (id, email, role, password_hash, created_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (id) DO UPDATE
		 SET email = EXCLUDED.email, role = EXCLUDED.role, password_hash = EXCLUDED.password_hash
		 RETURNING id, email, role, created_at, password_hash`,
		user.ID,
		email,
		string(user.Role),
		user.PasswordHash,
		createdAt,
	).Scan(&saved.ID, &saved.Email, &role, &saved.CreatedAt, &saved.PasswordHash); err != nil {
		if isUniqueViolation(err) && pgConstraintName(err) == "uq_users_email" {
			return domain.User{}, domain.ErrUserExists
		}
		return domain.User{}, err
	}
	saved.Role = domain.Role(role)

	return saved, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))

	var user domain.User
	var role string
	if err := r.store.DB.QueryRowContext(ctx,
		`SELECT id, email, role, created_at, password_hash
		 FROM users
		 WHERE LOWER(email) = LOWER($1)
		 LIMIT 1`,
		normalized,
	).Scan(&user.ID, &user.Email, &role, &user.CreatedAt, &user.PasswordHash); err != nil {
		if isNoRows(err) {
			return domain.User{}, domain.ErrNotFound
		}
		return domain.User{}, err
	}
	user.Role = domain.Role(role)

	return user, nil
}
