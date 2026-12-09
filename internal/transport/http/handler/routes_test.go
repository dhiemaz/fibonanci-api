package handler

import (
	"io"
	"log/slog"
	"net/http"
	"testing"
)

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	RegisterRoutes(mux, logger)
	return mux
}
