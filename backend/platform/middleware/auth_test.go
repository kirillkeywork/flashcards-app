package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/flashcards-app/backend/platform/auth"
	"github.com/flashcards-app/backend/platform/middleware"
	platformports "github.com/flashcards-app/backend/platform/ports"
	"github.com/google/uuid"
)

func TestBearerAuth_ValidToken_PutsLearnerIDInContext(t *testing.T) {
	issuer := auth.NewJWTIssuer([]byte("secret"), 15*time.Minute)
	learnerID := uuid.New()
	token, _ := issuer.Issue(learnerID)

	var got uuid.UUID
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := platformports.LearnerIDFromContext(r.Context())
		if !ok {
			t.Fatal("learner ID not in context")
		}
		got = id
		w.WriteHeader(http.StatusOK)
	})

	m := middleware.BearerAuth(issuer)
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	m(inner).ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if got != learnerID {
		t.Fatalf("expected %v, got %v", learnerID, got)
	}
}

func TestBearerAuth_MissingToken_Returns401(t *testing.T) {
	issuer := auth.NewJWTIssuer([]byte("secret"), 15*time.Minute)
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	m := middleware.BearerAuth(issuer)
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	m(inner).ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestBearerAuth_InvalidToken_Returns401(t *testing.T) {
	issuer := auth.NewJWTIssuer([]byte("secret"), 15*time.Minute)
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	m := middleware.BearerAuth(issuer)
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer garbage.token.value")
	w := httptest.NewRecorder()
	m(inner).ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}
