package handler

import (
	"log/slog"
	"net/http"
)

type HealthHandler struct {
	log *slog.Logger
}

// NewHealthHandler creates a new HealthHandler with parameter
func NewHealthHandler(logger *slog.Logger) *HealthHandler {
	return &HealthHandler{log: logger}
}

// HealthCheck GoDoc
// @Summary      health check
// @Description  health check
// @Tags         health
// @Accept       json
// @Produce      json
// @Success      200  {object} map[string]interface{}
// @Failure      500  {object} map[string]interface{}
// @Router       /health [get]
func (h HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message": "OK"}`))
}
