package conference

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type MockService struct {
	mode string
}

func NewMockService(mode string) *MockService {
	normalized := strings.ToLower(strings.TrimSpace(mode))
	if normalized == "" {
		normalized = "ok"
	}
	return &MockService{mode: normalized}
}

func (s *MockService) CreateLink(_ context.Context, bookingID string) (string, error) {
	if s.mode == "error" {
		return "", errors.New("conference service is unavailable")
	}
	if s.mode == "empty" {
		return "", nil
	}

	return fmt.Sprintf("https://conference.local/%s", bookingID), nil
}
