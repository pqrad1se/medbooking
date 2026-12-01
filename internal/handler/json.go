package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const maxBodySize = 1 << 20

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// readJSON разбирает тело строго: неизвестные поля и лишние данные после объекта — ошибка.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return jsonError(err)
	}
	if dec.More() {
		return &malformedJSONError{msg: "request body must contain a single JSON object"}
	}
	return nil
}

func jsonError(err error) error {
	var (
		syntaxErr *json.SyntaxError
		typeErr   *json.UnmarshalTypeError
		sizeErr   *http.MaxBytesError
	)
	switch {
	case errors.Is(err, io.EOF):
		return &malformedJSONError{msg: "request body is empty"}
	case errors.As(err, &syntaxErr), errors.Is(err, io.ErrUnexpectedEOF):
		return &malformedJSONError{msg: "request body is not valid JSON"}
	case errors.As(err, &typeErr):
		return &malformedJSONError{
			msg:     "request body is not valid JSON for this operation",
			details: []FieldIssue{{Field: typeErr.Field, Issue: "must be " + typeErr.Type.String()}},
		}
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		field := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
		return &malformedJSONError{
			msg:     "request body contains unknown field",
			details: []FieldIssue{{Field: field, Issue: "unknown field"}},
		}
	case errors.As(err, &sizeErr):
		return &malformedJSONError{msg: fmt.Sprintf("request body must not be larger than %d bytes", maxBodySize)}
	}
	// например, дата не в формате RFC3339
	return &malformedJSONError{msg: "request body is not valid JSON for this operation: " + err.Error()}
}
