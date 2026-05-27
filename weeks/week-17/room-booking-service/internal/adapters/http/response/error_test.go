package response

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestResponseHelpers(t *testing.T) {
	cases := []struct {
		fn   func(w *httptest.ResponseRecorder)
		code string
	}{
		{func(w *httptest.ResponseRecorder) { InvalidRequest(w, "") }, CodeInvalidRequest},
		{func(w *httptest.ResponseRecorder) { Unauthorized(w) }, CodeUnauthorized},
		{func(w *httptest.ResponseRecorder) { InvalidCredentials(w) }, CodeUnauthorized},
		{func(w *httptest.ResponseRecorder) { Forbidden(w, "") }, CodeForbidden},
		{func(w *httptest.ResponseRecorder) { RoomNotFound(w) }, CodeRoomNotFound},
		{func(w *httptest.ResponseRecorder) { ScheduleExists(w) }, CodeScheduleExists},
		{func(w *httptest.ResponseRecorder) { SlotNotFound(w) }, CodeSlotNotFound},
		{func(w *httptest.ResponseRecorder) { SlotAlreadyBooked(w) }, CodeSlotBooked},
		{func(w *httptest.ResponseRecorder) { BookingNotFound(w) }, CodeBookingNotFound},
		{func(w *httptest.ResponseRecorder) { Internal(w) }, CodeInternalError},
	}

	for _, tc := range cases {
		rec := httptest.NewRecorder()
		tc.fn(rec)
		var payload map[string]map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("failed to unmarshal body: %v", err)
		}
		if payload["error"]["code"] != tc.code {
			t.Fatalf("expected code %s, got %s", tc.code, payload["error"]["code"])
		}
	}
}
