package domain_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/flashcards-app/backend/sharing/domain"
	"github.com/google/uuid"
)

func TestGenerateCapabilityToken_UniqueOnEachCall(t *testing.T) {
	plain1, _, err1 := domain.GenerateCapabilityToken()
	plain2, _, err2 := domain.GenerateCapabilityToken()
	if err1 != nil || err2 != nil {
		t.Fatalf("unexpected error: %v / %v", err1, err2)
	}
	if plain1 == plain2 {
		t.Fatal("GenerateCapabilityToken returned identical tokens on two calls")
	}
}

func TestGenerateCapabilityToken_HashMatchesPlain(t *testing.T) {
	plain, hash, err := domain.GenerateCapabilityToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	sum := sha256.Sum256([]byte(plain))
	expected := hex.EncodeToString(sum[:])
	if hash != expected {
		t.Fatalf("hash mismatch: got %q, want %q", hash, expected)
	}
}

func TestShareLink_Revoke_SecondCallReturnsErrAlreadyRevoked(t *testing.T) {
	link := domain.ShareLink{
		ID:            uuid.New(),
		SetID:         uuid.New(),
		OwnerLearnerID: uuid.New(),
		TokenHash:     "testhash",
		Status:        "active",
	}
	if err := link.Revoke(); err != nil {
		t.Fatalf("first Revoke: %v", err)
	}
	if err := link.Revoke(); err != domain.ErrAlreadyRevoked {
		t.Fatalf("second Revoke: expected ErrAlreadyRevoked, got %v", err)
	}
}

func TestForkSpec_AssignsDistinctUUIDs(t *testing.T) {
	sourceSetID := uuid.New()
	sourceCardID := uuid.New()
	spec := domain.NewForkSpec(sourceSetID, uuid.New(), []uuid.UUID{sourceCardID})

	if spec.NewSetID == sourceSetID {
		t.Fatal("ForkSpec must assign a new UUID for the recipient's set, not reuse the source")
	}
	for src, dst := range spec.CardIDMap {
		if src == dst {
			t.Fatalf("ForkSpec card %v was not remapped to a new UUID", src)
		}
	}
}
