package logging

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type captureHandler struct {
	attrs map[string]any
}

func (h *captureHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return true
}

func (h *captureHandler) Handle(ctx context.Context, rec slog.Record) error {
	if h.attrs == nil {
		h.attrs = make(map[string]any)
	}
	rec.Attrs(func(attr slog.Attr) bool {
		h.attrs[attr.Key] = attr.Value.Any()
		return true
	})
	return nil
}

func (h *captureHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *captureHandler) WithGroup(name string) slog.Handler {
	return h
}

func TestHandlerMiddlewareAddsContextAttributes(t *testing.T) {
	base := &captureHandler{}
	logger := slog.New(NewHandlerMiddleware(base))

	ctx := context.Background()
	ctx = WithRequest(ctx, "req-1", http.MethodGet, "/ping")
	ctx = WithUserID(ctx, "user-1")
	ctx = WithRole(ctx, "admin")
	ctx = WithResponse(ctx, http.StatusOK, 42*time.Millisecond)

	logger.InfoContext(ctx, "test")

	if base.attrs["requestID"] != "req-1" {
		t.Fatalf("expected requestID")
	}
	if base.attrs["method"] != http.MethodGet {
		t.Fatalf("expected method")
	}
	if base.attrs["path"] != "/ping" {
		t.Fatalf("expected path")
	}
	if base.attrs["userID"] != "user-1" {
		t.Fatalf("expected userID")
	}
	if base.attrs["role"] != "admin" {
		t.Fatalf("expected role")
	}
}

func TestHTTPMiddlewareSetsRequestIDAndLogs(t *testing.T) {
	capture := &captureHandler{}
	prev := slog.Default()
	slog.SetDefault(slog.New(NewHandlerMiddleware(capture)))
	t.Cleanup(func() {
		slog.SetDefault(prev)
	})

	handler := HTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))

	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}
	if rec.Header().Get("X-Request-Id") == "" {
		t.Fatalf("expected request id header")
	}
	if capture.attrs["status"] != int64(http.StatusCreated) && capture.attrs["status"] != http.StatusCreated {
		t.Fatalf("expected status in log attrs")
	}
}
