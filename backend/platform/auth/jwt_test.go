package auth_test

import (
	"testing"
	"time"

	"github.com/flashcards-app/backend/platform/auth"
	"github.com/google/uuid"
)

func TestJWTIssuer_IssueAndVerify(t *testing.T) {
	issuer := auth.NewJWTIssuer([]byte("test-secret"), 15*time.Minute)
	learnerID := uuid.New()

	token, err := issuer.Issue(learnerID)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	got, err := issuer.Verify(token)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if got != learnerID {
		t.Fatalf("expected learnerID %v, got %v", learnerID, got)
	}
}

func TestJWTIssuer_ExpiredToken(t *testing.T) {
	issuer := auth.NewJWTIssuer([]byte("test-secret"), -1*time.Second) // already expired
	learnerID := uuid.New()

	token, _ := issuer.Issue(learnerID)
	_, err := issuer.Verify(token)
	if err == nil {
		t.Fatal("expected error for expired token, got nil")
	}
}

func TestJWTIssuer_WrongSecret(t *testing.T) {
	issuer1 := auth.NewJWTIssuer([]byte("secret-a"), 15*time.Minute)
	issuer2 := auth.NewJWTIssuer([]byte("secret-b"), 15*time.Minute)

	token, _ := issuer1.Issue(uuid.New())
	_, err := issuer2.Verify(token)
	if err == nil {
		t.Fatal("expected error for wrong secret, got nil")
	}
}

func TestJWTIssuer_InvalidToken(t *testing.T) {
	issuer := auth.NewJWTIssuer([]byte("secret"), 15*time.Minute)
	_, err := issuer.Verify("not.a.jwt")
	if err == nil {
		t.Fatal("expected error for invalid token")
	}
}
