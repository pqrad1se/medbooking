package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/pqrad1se/medbooking/internal/domain"
	"github.com/pqrad1se/medbooking/internal/logging"
)

type FieldIssue struct {
	Field string `json:"field"`
	Issue string `json:"issue"`
}

type errorBody struct {
	Code      string       `json:"code"`
	Message   string       `json:"message"`
	Details   []FieldIssue `json:"details,omitempty"`
	RequestID string       `json:"requestId"`
	Timestamp time.Time    `json:"timestamp"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

type validationError struct {
	details []FieldIssue
}

func (e *validationError) Error() string { return "request validation failed" }

func fieldError(field, issue string) error {
	return &validationError{details: []FieldIssue{{Field: field, Issue: issue}}}
}

type malformedJSONError struct {
	msg     string
	details []FieldIssue
}

func (e *malformedJSONError) Error() string { return e.msg }

// apiFunc — обработчик, который не пишет ошибки сам, а возвращает их.
type apiFunc func(w http.ResponseWriter, r *http.Request) error

func handle(fn apiFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			writeError(w, r, err)
		}
	}
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	body := errorBody{
		RequestID: logging.RequestID(r.Context()),
		Timestamp: time.Now().UTC().Truncate(time.Second),
	}
	status := http.StatusInternalServerError

	var (
		valErr  *validationError
		jsonErr *malformedJSONError
	)
	switch {
	case errors.As(err, &valErr):
		status, body.Code, body.Message, body.Details = http.StatusBadRequest, "VALIDATION_ERROR", valErr.Error(), valErr.details
	case errors.As(err, &jsonErr):
		status, body.Code, body.Message, body.Details = http.StatusBadRequest, "MALFORMED_JSON", jsonErr.msg, jsonErr.details
	case errors.Is(err, domain.ErrInvalidInput):
		status, body.Code, body.Message = http.StatusBadRequest, "INVALID_INPUT", err.Error()
	case errors.Is(err, domain.ErrNotFound):
		status, body.Code, body.Message = http.StatusNotFound, "NOT_FOUND", err.Error()
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrAlreadyExists):
		status, body.Code, body.Message = http.StatusConflict, "CONFLICT", err.Error()
	default:
		body.Code, body.Message = "INTERNAL_ERROR", "internal server error"
		slog.ErrorContext(r.Context(), "unhandled error",
			"method", r.Method, "path", r.URL.Path, "err", err.Error(), "stack", string(debug.Stack()))
	}

	writeJSON(w, status, errorResponse{Error: body})
}
