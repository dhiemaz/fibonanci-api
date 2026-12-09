package handler

import (
	"log/slog"
	"net/http"

	"github.com/swaggest/swgui/v5emb"
)

// RegisterRoutes register all routes to the mux
func RegisterRoutes(mux *http.ServeMux, logger *slog.Logger) {
	healthHandler := NewHealthHandler(logger)
	mathHandler := NewMathHandler(logger)

	mux.HandleFunc("GET /healthcheck", healthHandler.HealthCheck)
	mux.HandleFunc("GET /fibonacci/{number}", mathHandler.HandleFibonacci)

	mux.Handle("GET /docs/", v5emb.New("Fibonacci API", "/openapi.yaml", "/docs/"))
	mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./api/openapi.yaml")
	})
}
