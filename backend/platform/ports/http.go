package ports

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type contextKey int

const learnerIDKey contextKey = 1

// WithLearnerID returns a context carrying the authenticated learner's ID (set by auth middleware).
func WithLearnerID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, learnerIDKey, id)
}

// LearnerIDFromContext extracts the learner ID that auth middleware placed in the context.
func LearnerIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(learnerIDKey).(uuid.UUID)
	return id, ok
}

// WriteJSON writes a JSON-encoded body with the given status.
func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body) //nolint:errcheck
}

// ErrorBody is the canonical error envelope used by all endpoints.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteError writes a JSON error envelope.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, ErrorBody{Code: code, Message: message})
}

// ErrUnauthenticated is the standard 401 response for missing/expired bearer tokens.
func ErrUnauthenticated(w http.ResponseWriter) {
	WriteError(w, http.StatusUnauthorized, "auth.token_expired", "Access token is missing or has expired.")
}

// ParseUUID parses a path-value UUID and returns false (writing 400) on failure.
func ParseUUID(w http.ResponseWriter, raw string) (uuid.UUID, bool) {
	id, err := uuid.Parse(raw)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid_param", "Path parameter is not a valid UUID.")
		return uuid.UUID{}, false
	}
	return id, true
}
