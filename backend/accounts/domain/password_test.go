package domain_test

import (
	"testing"

	"github.com/flashcards-app/backend/accounts/domain"
)

func TestHashAndCheckPassword_RoundTrip(t *testing.T) {
	hash, err := domain.HashPassword("s3cr3t")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if err := domain.CheckPassword("s3cr3t", hash); err != nil {
		t.Fatalf("CheckPassword with correct plain: %v", err)
	}
}

func TestCheckPassword_WrongPasswordReturnsErrInvalidCredentials(t *testing.T) {
	hash, _ := domain.HashPassword("correct")
	if err := domain.CheckPassword("wrong", hash); err != domain.ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}
