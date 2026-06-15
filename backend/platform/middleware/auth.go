package middleware

import (
	"net/http"
	"strings"

	platformports "github.com/flashcards-app/backend/platform/ports"
	"github.com/google/uuid"
)

// TokenVerifier is the interface the BearerAuth middleware requires from a JWT verifier.
type TokenVerifier interface {
	Verify(token string) (uuid.UUID, error)
}

// BearerAuth returns middleware that extracts and verifies the Bearer JWT, then
// injects the learner ID into the request context. Returns 401 if absent or invalid.
func BearerAuth(v TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hdr := r.Header.Get("Authorization")
			if !strings.HasPrefix(hdr, "Bearer ") {
				platformports.ErrUnauthenticated(w)
				return
			}
			token := strings.TrimPrefix(hdr, "Bearer ")
			learnerID, err := v.Verify(token)
			if err != nil {
				platformports.ErrUnauthenticated(w)
				return
			}
			ctx := platformports.WithLearnerID(r.Context(), learnerID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
