package server

import (
	"log/slog"
	"net/http"
)

type Server struct {
	httpServer *http.Server
	logger     *slog.Logger
}

// NewServer create new server base on Config and run the server
func New(address string, handler http.Handler, logger *slog.Logger) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:    address,
			Handler: handler,
		},
		logger: logger,
	}
}

// Run starts the server
func (s *Server) Start() error {
	s.logger.Info("Server is starting...", slog.String("address", s.httpServer.Addr))
	return s.httpServer.ListenAndServe()
}
