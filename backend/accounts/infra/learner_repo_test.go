//go:build integration

package infra_test

import (
	"context"
	"testing"

	"github.com/flashcards-app/backend/accounts/domain"
	"github.com/flashcards-app/backend/accounts/infra"
	"github.com/flashcards-app/backend/internal/testdb"
)

func TestLearnerRepo_CreateAndFindByEmail(t *testing.T) {
	db := testdb.MustOpen(t)
	repo := infra.NewLearnerRepository(db)
	ctx := context.Background()

	l, _ := domain.NewLearner("alice@example.test", "hash")
	if err := repo.Create(ctx, l); err != nil {
		t.Fatalf("Create: %v", err)
	}
	found, err := repo.FindByEmail(ctx, "alice@example.test")
	if err != nil {
		t.Fatalf("FindByEmail: %v", err)
	}
	if found.Email != "alice@example.test" {
		t.Fatalf("email mismatch: %q", found.Email)
	}
}

func TestRefreshTokenRepo_RoundTrip(t *testing.T) {
	db := testdb.MustOpen(t)
	learnerRepo := infra.NewLearnerRepository(db)
	tokenRepo := infra.NewRefreshTokenRepository(db)
	ctx := context.Background()

	l, _ := domain.NewLearner("bob@example.test", "hash")
	if err := learnerRepo.Create(ctx, l); err != nil {
		t.Fatalf("create learner: %v", err)
	}
	found, _ := learnerRepo.FindByEmail(ctx, "bob@example.test")

	tok := domain.RefreshTokenActiveFixture()
	tok.LearnerID = found.ID
	tok.TokenHash = "testhash123"
	if err := tokenRepo.Create(ctx, tok); err != nil {
		t.Fatalf("Create token: %v", err)
	}

	retrieved, err := tokenRepo.FindByHash(ctx, "testhash123")
	if err != nil {
		t.Fatalf("FindByHash: %v", err)
	}
	if !retrieved.IsValid() {
		t.Fatal("token should be valid before revocation")
	}

	if err := tokenRepo.RevokeByHash(ctx, "testhash123"); err != nil {
		t.Fatalf("RevokeByHash: %v", err)
	}
	revoked, _ := tokenRepo.FindByHash(ctx, "testhash123")
	if revoked.IsValid() {
		t.Fatal("token should be invalid after revocation")
	}
}

func TestRefreshTokenRepo_RevokeAllForLearner_Scoped(t *testing.T) {
	db := testdb.MustOpen(t)
	learnerRepo := infra.NewLearnerRepository(db)
	tokenRepo := infra.NewRefreshTokenRepository(db)
	ctx := context.Background()

	la, _ := domain.NewLearner("a@example.test", "h")
	lb, _ := domain.NewLearner("b@example.test", "h")
	_ = learnerRepo.Create(ctx, la)
	_ = learnerRepo.Create(ctx, lb)
	foundA, _ := learnerRepo.FindByEmail(ctx, "a@example.test")
	foundB, _ := learnerRepo.FindByEmail(ctx, "b@example.test")

	tokA := domain.RefreshTokenActiveFixture()
	tokA.LearnerID = foundA.ID
	tokA.TokenHash = "hash-a"
	tokB := domain.RefreshTokenActiveFixture()
	tokB.LearnerID = foundB.ID
	tokB.TokenHash = "hash-b"
	_ = tokenRepo.Create(ctx, tokA)
	_ = tokenRepo.Create(ctx, tokB)

	if err := tokenRepo.RevokeAllForLearner(ctx, foundA.ID); err != nil {
		t.Fatalf("RevokeAllForLearner: %v", err)
	}

	rA, _ := tokenRepo.FindByHash(ctx, "hash-a")
	rB, _ := tokenRepo.FindByHash(ctx, "hash-b")
	if rA.IsValid() {
		t.Fatal("learner A token should be revoked")
	}
	if !rB.IsValid() {
		t.Fatal("learner B token must not be revoked (different learner)")
	}
}
