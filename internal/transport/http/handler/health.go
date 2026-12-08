package handler

import (
	"log/slog"
	"net/http"
)

// HealthHandler
type HealthHandler struct {
	log *slog.Logger
}

// NewHealthHandler creates a new HealthHandler
func NewHealthHandler(logger *slog.Logger) *HealthHandler {
	return &HealthHandler{log: logger}
}

// Health godoc
// @Summary      health check
// @Description  health check
// @Tags         health
// @Accept       json
// @Produce      json
// @Success      200  {object} map[string]interface{}
// @Failure      500  {object} map[string]interface{}
// @Router       /health [get]
func (h HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message": "OK"}`))
}
