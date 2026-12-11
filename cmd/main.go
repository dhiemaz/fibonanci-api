package main

import (
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/fibonanci-api/internal/config"
	"github.com/fibonanci-api/internal/server"
	"github.com/fibonanci-api/internal/transport/http/handler"
	"github.com/fibonanci-api/internal/transport/http/middleware"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Warn("Failed to load .env.example file. Application will be sing default values")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	logger := config.NewLogger(os.Stdout, cfg.LogLevel)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux, logger)
	httpHandler := middleware.LoggingMiddleware(logger)(mux)
	srv := server.New(cfg.Server, httpHandler, logger)

	if err := srv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("Server failed to start", "error", err)
	}
}
