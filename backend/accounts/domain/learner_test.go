package domain_test

import (
	"testing"

	"github.com/flashcards-app/backend/accounts/domain"
)

func TestNewLearner_RejectsBlankEmail(t *testing.T) {
	_, err := domain.NewLearner("", "somehash")
	if err != domain.ErrEmailBlank {
		t.Fatalf("expected ErrEmailBlank, got %v", err)
	}
}

func TestNewLearner_RejectsInvalidEmail(t *testing.T) {
	for _, bad := range []string{"notanemail", "missing@", "@nodomain"} {
		_, err := domain.NewLearner(bad, "somehash")
		if err != domain.ErrEmailInvalid {
			t.Fatalf("email %q: expected ErrEmailInvalid, got %v", bad, err)
		}
	}
}

func TestNewLearner_AcceptsValidEmail(t *testing.T) {
	l, err := domain.NewLearner("alice@example.test", "hash")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if l.Email != "alice@example.test" {
		t.Fatalf("email not stored: %q", l.Email)
	}
}

func TestRefreshToken_IsValid_ExpiredReturnsFalse(t *testing.T) {
	tok := domain.RefreshTokenExpiredFixture()
	if tok.IsValid() {
		t.Fatal("expected IsValid() == false for expired token")
	}
}

func TestRefreshToken_IsValid_RevokedReturnsFalse(t *testing.T) {
	tok := domain.RefreshTokenRevokedFixture()
	if tok.IsValid() {
		t.Fatal("expected IsValid() == false for revoked token")
	}
}

func TestRefreshToken_IsValid_ActiveReturnsTrue(t *testing.T) {
	tok := domain.RefreshTokenActiveFixture()
	if !tok.IsValid() {
		t.Fatal("expected IsValid() == true for active token")
	}
}
