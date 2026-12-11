package server

import (
	"log/slog"
	"net/http"

	"github.com/fibonanci-api/internal/config"
)

type Server struct {
	httpServer *http.Server
	logger     *slog.Logger
}

// New server base on Config and run the server
func New(serverConfig config.ServerConfig, handler http.Handler, logger *slog.Logger) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:         serverConfig.Address,
			Handler:      handler,
			ReadTimeout:  serverConfig.HTTPReadTimeout,
			WriteTimeout: serverConfig.HTTPWriteTimeout,
		},
		logger: logger,
	}
}

// Start the server
func (s *Server) Start() error {
	s.logger.Info("Server is starting...", slog.String("address", s.httpServer.Addr))
	return s.httpServer.ListenAndServe()
}
