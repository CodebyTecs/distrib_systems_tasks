package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
	"github.com/CodebyTecs/room-booking-service/internal/ports"
	"github.com/CodebyTecs/room-booking-service/pkg/uid"
	"golang.org/x/crypto/bcrypt"
)

const (
	AdminUserID   = "00000000-0000-4000-8000-000000000001"
	RegularUserID = "00000000-0000-4000-8000-000000000002"
)

type AuthService struct {
	tokens ports.TokenService
	users  ports.UserRepository
}

func NewAuthService(tokens ports.TokenService, users ports.UserRepository) *AuthService {
	return &AuthService{tokens: tokens, users: users}
}

func (s *AuthService) DummyLogin(_ context.Context, role domain.Role) (string, error) {
	var userID string

	switch role {
	case domain.RoleAdmin:
		userID = AdminUserID
	case domain.RoleUser:
		userID = RegularUserID
	default:
		return "", domain.ErrInvalidRequest
	}

	return s.tokens.Generate(userID, role)
}

func (s *AuthService) Register(ctx context.Context, email string, password string, role domain.Role) (domain.User, error) {
	email = normalizeEmail(email)
	if !isValidAuthRole(role) || !isValidEmail(email) || strings.TrimSpace(password) == "" {
		return domain.User{}, domain.ErrInvalidRequest
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, err
	}

	id, err := uid.NewUUID()
	if err != nil {
		return domain.User{}, err
	}

	user := domain.User{
		ID:           id,
		Email:        email,
		Role:         role,
		CreatedAt:    time.Now().UTC(),
		PasswordHash: string(hash),
	}

	created, err := s.users.Create(ctx, user)
	if err != nil {
		if errors.Is(err, domain.ErrUserExists) {
			return domain.User{}, domain.ErrUserExists
		}
		return domain.User{}, err
	}
	created.PasswordHash = ""

	return created, nil
}

func (s *AuthService) Login(ctx context.Context, email string, password string) (string, error) {
	email = normalizeEmail(email)
	if !isValidEmail(email) || strings.TrimSpace(password) == "" {
		return "", domain.ErrInvalidRequest
	}

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return "", domain.ErrUnauthorized
		}
		return "", err
	}
	if user.PasswordHash == "" {
		return "", domain.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", domain.ErrUnauthorized
	}

	return s.tokens.Generate(user.ID, user.Role)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func isValidEmail(email string) bool {
	if email == "" {
		return false
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}
	return normalizeEmail(parsed.Address) == email
}

func isValidAuthRole(role domain.Role) bool {
	return role == domain.RoleAdmin || role == domain.RoleUser
}
