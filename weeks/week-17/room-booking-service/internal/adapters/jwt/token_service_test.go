package jwt

import (
	"strings"
	"testing"

	"github.com/CodebyTecs/room-booking-service/internal/domain"
)

func TestTokenServiceGenerateParse(t *testing.T) {
	svc := NewTokenService("secret")
	userID := "00000000-0000-4000-8000-000000000002"

	token, err := svc.Generate(userID, domain.RoleUser)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	parsedUserID, role, err := svc.Parse(token)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsedUserID != userID || role != domain.RoleUser {
		t.Fatalf("unexpected parsed claims")
	}
}

func TestTokenServiceParseInvalidSignature(t *testing.T) {
	svc := NewTokenService("secret")
	token, _ := svc.Generate("00000000-0000-4000-8000-000000000002", domain.RoleUser)
	bad := token + "x"

	_, _, err := svc.Parse(bad)
	if err == nil {
		t.Fatalf("expected parse error")
	}
}

func TestParseBearerToken(t *testing.T) {
	token, err := ParseBearerToken("Bearer abc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "abc" {
		t.Fatalf("unexpected token")
	}

	_, err = ParseBearerToken("bad")
	if err == nil {
		t.Fatalf("expected invalid header error")
	}

	_, err = ParseBearerToken("Bearer    ")
	if err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("expected empty token error")
	}
}
