package service

import (
	"context"
	"testing"
	"time"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

type fakeTokenService struct {
	lastUserID string
	lastRole   domain.Role
}

func (f *fakeTokenService) Generate(userID string, role domain.Role) (string, error) {
	f.lastUserID = userID
	f.lastRole = role
	return "token", nil
}

func (f *fakeTokenService) Parse(token string) (string, domain.Role, error) {
	return "", "", nil
}

type fakeUserRepository struct {
	byEmail map[string]domain.User
}

func newFakeUserRepository() *fakeUserRepository {
	return &fakeUserRepository{byEmail: make(map[string]domain.User)}
}

func (f *fakeUserRepository) Create(_ context.Context, user domain.User) (domain.User, error) {
	if _, exists := f.byEmail[user.Email]; exists {
		return domain.User{}, domain.ErrUserExists
	}
	f.byEmail[user.Email] = user
	return user, nil
}

func (f *fakeUserRepository) GetByEmail(_ context.Context, email string) (domain.User, error) {
	user, ok := f.byEmail[email]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return user, nil
}

func TestAuthServiceDummyLoginAdmin(t *testing.T) {
	tokens := &fakeTokenService{}
	users := newFakeUserRepository()
	svc := NewAuthService(tokens, users)

	token, err := svc.DummyLogin(context.Background(), domain.RoleAdmin)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "token" {
		t.Fatalf("unexpected token")
	}
	if tokens.lastUserID != AdminUserID {
		t.Fatalf("unexpected admin user id")
	}
}

func TestAuthServiceDummyLoginInvalidRole(t *testing.T) {
	tokens := &fakeTokenService{}
	users := newFakeUserRepository()
	svc := NewAuthService(tokens, users)

	_, err := svc.DummyLogin(context.Background(), "guest")
	if err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid request error")
	}
}

func TestAuthServiceRegisterAndLogin(t *testing.T) {
	tokens := &fakeTokenService{}
	users := newFakeUserRepository()
	svc := NewAuthService(tokens, users)

	created, err := svc.Register(context.Background(), "User@Example.com", "secret123", domain.RoleUser)
	if err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}
	if created.ID == "" {
		t.Fatalf("expected user id")
	}
	if created.Email != "user@example.com" {
		t.Fatalf("expected normalized email")
	}
	if created.CreatedAt.IsZero() {
		t.Fatalf("expected createdAt")
	}
	if created.PasswordHash != "" {
		t.Fatalf("password hash should not be exposed")
	}

	token, err := svc.Login(context.Background(), "user@example.com", "secret123")
	if err != nil {
		t.Fatalf("unexpected login error: %v", err)
	}
	if token != "token" {
		t.Fatalf("expected token")
	}
	if tokens.lastRole != domain.RoleUser {
		t.Fatalf("expected user role")
	}
	if tokens.lastUserID == "" {
		t.Fatalf("expected user id in token generation")
	}
}

func TestAuthServiceRegisterAndLoginErrors(t *testing.T) {
	tokens := &fakeTokenService{}
	users := newFakeUserRepository()
	svc := NewAuthService(tokens, users)

	if _, err := svc.Register(context.Background(), "bad-email", "pass", domain.RoleUser); err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid request for bad email")
	}
	if _, err := svc.Register(context.Background(), "user2@example.com", "pass", "guest"); err != domain.ErrInvalidRequest {
		t.Fatalf("expected invalid request for bad role")
	}

	_, err := svc.Register(context.Background(), "user2@example.com", "pass", domain.RoleUser)
	if err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}
	if _, err := svc.Register(context.Background(), "user2@example.com", "pass", domain.RoleUser); err != domain.ErrUserExists {
		t.Fatalf("expected user exists")
	}

	if _, err := svc.Login(context.Background(), "user2@example.com", "wrong"); err != domain.ErrUnauthorized {
		t.Fatalf("expected unauthorized for wrong password")
	}
	if _, err := svc.Login(context.Background(), "missing@example.com", "pass"); err != domain.ErrUnauthorized {
		t.Fatalf("expected unauthorized for unknown user")
	}
}

func TestAuthServiceLoginRejectsUserWithoutPasswordHash(t *testing.T) {
	tokens := &fakeTokenService{}
	users := newFakeUserRepository()
	users.byEmail["dummy@example.com"] = domain.User{
		ID:        "00000000-0000-4000-8000-000000000009",
		Email:     "dummy@example.com",
		Role:      domain.RoleUser,
		CreatedAt: time.Now().UTC(),
	}
	svc := NewAuthService(tokens, users)

	if _, err := svc.Login(context.Background(), "dummy@example.com", "pass"); err != domain.ErrUnauthorized {
		t.Fatalf("expected unauthorized for user without password hash")
	}
}
