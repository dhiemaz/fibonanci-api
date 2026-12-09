package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/fibonanci-api/internal/config"
	"github.com/fibonanci-api/internal/server"
	"github.com/fibonanci-api/internal/transport/http/handler"
	"github.com/fibonanci-api/internal/transport/http/middleware"
)

func main() {
	cfg := config.Config{
		Server: config.ServerConfig{
			Host: "0.0.0.0",
			Port: 8080,
		},

		Logger: slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})),
	}

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux, cfg.Logger)
	httpHandler := middleware.LoggingMiddleware(cfg.Logger)(mux)
	srv := server.New(cfg.Server.SetAddress(), httpHandler, cfg.Logger)

	if err := srv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		cfg.Logger.Error("Server failed to start", "error", err)
	}
}
