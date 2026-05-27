package handlers

import "net/http"

type InfoHandler struct{}

func NewInfoHandler() *InfoHandler {
	return &InfoHandler{}
}

// Root godoc
// @Summary Health check
// @Tags Info
// @Success 200 {string} string "ok"
// @Router / [get]
func (h *InfoHandler) Root(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// GetInfo godoc
// @Summary Service info endpoint
// @Tags Info
// @Success 200 {string} string "ok"
// @Router /_info [get]
func (h *InfoHandler) GetInfo(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (h *InfoHandler) Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
