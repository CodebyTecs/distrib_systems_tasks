package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInfoHandlers(t *testing.T) {
	h := NewInfoHandler()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp := httptest.NewRecorder()
	h.Root(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("unexpected status")
	}

	req2 := httptest.NewRequest(http.MethodGet, "/_info", nil)
	resp2 := httptest.NewRecorder()
	h.GetInfo(resp2, req2)
	if resp2.Code != http.StatusOK {
		t.Fatalf("unexpected status")
	}
}
