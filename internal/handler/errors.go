package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/pqrad1se/medbooking/internal/domain"
)

type errorResponse struct {
	Code      string    `json:"code"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

// writeError — единственное место, где ошибки превращаются в HTTP-статусы.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	status, code, msg := http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error"

	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		status, code, msg = http.StatusBadRequest, "INVALID_INPUT", err.Error()
	case errors.Is(err, domain.ErrNotFound):
		status, code, msg = http.StatusNotFound, "NOT_FOUND", err.Error()
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrAlreadyExists):
		status, code, msg = http.StatusConflict, "CONFLICT", err.Error()
	default:
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	}

	writeJSON(w, status, errorResponse{Code: code, Message: msg, Timestamp: time.Now().UTC()})
}
