package handler

import (
	"log/slog"
	"net/http"
)

type MathHandler struct {
	log *slog.Logger
}

func NewMathHandler(logger *slog.Logger) *MathHandler {
	return &MathHandler{log: logger}
}

// HandleFibonanci godoc
// @Summary      HandleFibonanci
// @Description  HandleFibonanci
// @Tags         math
// @Accept       json
// @Produce      json
// @Success      200  {object} map[string]interface{}
// @Failure      500  {object} map[string]interface{}
// @Router       /fibonanci [get]
func (h MathHandler) HandleFibonanci(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message": "OK"}`))
}
