package server

import (
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/fibonanci-api/internal/config"
)

func TestNewAppliesServerConfig(t *testing.T) {
	serverConfig := config.ServerConfig{
		Address:          "127.0.0.1:9090",
		HTTPReadTimeout:  5 * time.Second,
		HTTPWriteTimeout: 7 * time.Second,
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	srv := New(serverConfig, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}), logger)

	if srv.httpServer.Addr != serverConfig.Address {
		t.Errorf("Addr = %q, want %q", srv.httpServer.Addr, serverConfig.Address)
	}
	if srv.httpServer.ReadTimeout != serverConfig.HTTPReadTimeout {
		t.Errorf("ReadTimeout = %s, want %s", srv.httpServer.ReadTimeout, serverConfig.HTTPReadTimeout)
	}
	if srv.httpServer.WriteTimeout != serverConfig.HTTPWriteTimeout {
		t.Errorf("WriteTimeout = %s, want %s", srv.httpServer.WriteTimeout, serverConfig.HTTPWriteTimeout)
	}
}