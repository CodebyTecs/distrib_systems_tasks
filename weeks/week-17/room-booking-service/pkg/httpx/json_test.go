package httpx

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteJSON(rec, http.StatusCreated, map[string]string{"k": "v"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("unexpected status")
	}
}

func TestDecodeJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"a":1}`))
	var payload struct {
		A int `json:"a"`
	}
	if err := DecodeJSON(req, &payload); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if payload.A != 1 {
		t.Fatalf("unexpected payload")
	}
}
