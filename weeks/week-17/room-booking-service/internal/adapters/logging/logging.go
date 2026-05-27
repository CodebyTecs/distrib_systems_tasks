package logging

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/CodebyTecs/room-booking-service/pkg/uid"
)

type HandlerMiddleware struct {
	next slog.Handler
}

func NewHandlerMiddleware(next slog.Handler) *HandlerMiddleware {
	return &HandlerMiddleware{next: next}
}

func (h *HandlerMiddleware) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *HandlerMiddleware) Handle(ctx context.Context, rec slog.Record) error {
	if c, ok := ctx.Value(contextKey).(logContext); ok {
		if c.RequestID != "" {
			rec.Add("requestID", c.RequestID)
		}
		if c.Method != "" {
			rec.Add("method", c.Method)
		}
		if c.Path != "" {
			rec.Add("path", c.Path)
		}
		if c.Status != 0 {
			rec.Add("status", c.Status)
		}
		if c.DurationMs != 0 {
			rec.Add("durationMs", c.DurationMs)
		}
		if c.UserID != "" {
			rec.Add("userID", c.UserID)
		}
		if c.Role != "" {
			rec.Add("role", c.Role)
		}
	}

	return h.next.Handle(ctx, rec)
}

func (h *HandlerMiddleware) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &HandlerMiddleware{next: h.next.WithAttrs(attrs)}
}

func (h *HandlerMiddleware) WithGroup(name string) slog.Handler {
	return &HandlerMiddleware{next: h.next.WithGroup(name)}
}

type contextKeyType int

const contextKey contextKeyType = 0

type logContext struct {
	RequestID  string
	Method     string
	Path       string
	Status     int
	DurationMs int64
	UserID     string
	Role       string
}

func Init() {
	handler := slog.Handler(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	handler = NewHandlerMiddleware(handler)
	slog.SetDefault(slog.New(handler))
}

func WithUserID(ctx context.Context, userID string) context.Context {
	if c, ok := ctx.Value(contextKey).(logContext); ok {
		c.UserID = userID
		return context.WithValue(ctx, contextKey, c)
	}
	return context.WithValue(ctx, contextKey, logContext{UserID: userID})
}

func WithRole(ctx context.Context, role string) context.Context {
	if c, ok := ctx.Value(contextKey).(logContext); ok {
		c.Role = role
		return context.WithValue(ctx, contextKey, c)
	}
	return context.WithValue(ctx, contextKey, logContext{Role: role})
}

func WithRequest(ctx context.Context, requestID, method, path string) context.Context {
	if c, ok := ctx.Value(contextKey).(logContext); ok {
		c.RequestID = requestID
		c.Method = method
		c.Path = path
		return context.WithValue(ctx, contextKey, c)
	}

	return context.WithValue(ctx, contextKey, logContext{
		RequestID: requestID,
		Method:    method,
		Path:      path,
	})
}

func WithResponse(ctx context.Context, status int, duration time.Duration) context.Context {
	if c, ok := ctx.Value(contextKey).(logContext); ok {
		c.Status = status
		c.DurationMs = duration.Milliseconds()
		return context.WithValue(ctx, contextKey, c)
	}

	return context.WithValue(ctx, contextKey, logContext{
		Status:     status,
		DurationMs: duration.Milliseconds(),
	})
}

func HTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := r.Header.Get("X-Request-Id")
		if requestID == "" {
			generated, err := uid.NewUUID()
			if err == nil {
				requestID = generated
			} else {
				requestID = time.Now().UTC().Format(time.RFC3339Nano)
			}
		}

		w.Header().Set("X-Request-Id", requestID)
		ctx := WithRequest(r.Context(), requestID, r.Method, r.URL.Path)

		writer := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(writer, r.WithContext(ctx))

		status := writer.status
		if status == 0 {
			status = http.StatusOK
		}

		ctx = WithResponse(ctx, status, time.Since(start))
		slog.InfoContext(ctx, "request handled")
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *statusRecorder) WriteHeader(statusCode int) {
	w.status = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *statusRecorder) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(data)
}
