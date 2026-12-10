package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/fibonanci-api/pkg/math"
)

type MathHandler struct {
	log *slog.Logger
}

// NewMathHandler create a new MathHandler with provided parameter
func NewMathHandler(logger *slog.Logger) *MathHandler {
	return &MathHandler{log: logger}
}

// HandleFibonacci GoDoc
// @Summary      HandleFibonacci
// @Description  HandleFibonacci
// @Tags         math
// @Accept       json
// @Produce      json
// @Success      200  {object} map[string]interface{}
// @Failure      400  {object} map[string]interface{}
// @Failure      500  {object} map[string]interface{}
// @Router       /fibonanci [get]
func (h MathHandler) HandleFibonacci(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	number := r.PathValue("number")
	numberInt, err := strconv.Atoi(number)
	if err != nil {
		h.log.Error("Invalid number, should be a positive integer.", slog.String("number", number))
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "Invalid number, should be a positive integer"}`))
		return
	}

	if numberInt < 0 {
		h.log.Error("Invalid number provided (negative number).", slog.String("number", number))
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "Invalid number, should not negative number"}`))
		return
	}

	if numberInt > 1000000 {
		h.log.Error("Number is too large, acceptable range 1-1000000.", slog.Int64("number", int64(numberInt)))
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "Number is too large, acceptable range 0-1000000"}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	result := math.CalculateFibonacciWithNumberOfNth(numberInt)
	response := map[string][]int{
		"result": result,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.log.Error("Error encoding response.", slog.String("number", number))
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Internal server error"}`))
		return
	}
}
