package handler

import (
	"log/slog"
	"net/http"
)

// RegisterRoutes register all routes to the mux
func RegisterRoutes(mux *http.ServeMux, logger *slog.Logger) {
	healthHandler := NewHealthHandler(logger)
	mathHandler := NewMathHandler(logger)

	mux.HandleFunc("GET /health", healthHandler.Health)
	mux.HandleFunc("GET /fibonacci/{number}", mathHandler.HandleFibonanci)
}
