//go:build integration

package tests

import (
	"context"
	"testing"
	"time"

	"github.com/flashcards-app/backend/internal/testdb"
	libinfra "github.com/flashcards-app/backend/library/infra"
	libdomain "github.com/flashcards-app/backend/library/domain"
	sharingapp "github.com/flashcards-app/backend/sharing/app"
	sharinginfra "github.com/flashcards-app/backend/sharing/infra"
	"github.com/google/uuid"
)

type shareScenario struct {
	ownerID   uuid.UUID
	setID     uuid.UUID
	setRepo   libinfra.SetRepository
	cardRepo  libinfra.CardRepository
	createUC  *sharingapp.CreateShareLinkUseCase
	revokeUC  *sharingapp.RevokeShareLinkUseCase
	previewUC *sharingapp.PreviewShareLinkUseCase
	acceptUC  *sharingapp.AcceptForkUseCase
}

func newShareScenario(t *testing.T) shareScenario {
	t.Helper()
	db := testdb.MustOpen(t)
	setRepo := libinfra.NewSetRepository(db)
	cardRepo := libinfra.NewCardRepository(db)
	linkRepo := sharinginfra.NewShareLinkRepository(db)

	ownerID := uuid.New()
	setID := uuid.New()

	// Create set in DB
	s, err := libdomain.NewSet(setID, ownerID, "Shared Set")
	if err != nil {
		t.Fatalf("NewSet: %v", err)
	}
	if err := setRepo.Upsert(context.Background(), s); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	return shareScenario{
		ownerID:  ownerID,
		setID:    setID,
		setRepo:  setRepo,
		cardRepo: cardRepo,
		createUC:  &sharingapp.CreateShareLinkUseCase{Links: linkRepo, Sets: setRepo},
		revokeUC:  &sharingapp.RevokeShareLinkUseCase{Links: linkRepo},
		previewUC: &sharingapp.PreviewShareLinkUseCase{Links: linkRepo, Sets: setRepo, Cards: cardRepo},
		acceptUC: &sharingapp.AcceptForkUseCase{
			Links:       linkRepo,
			Cards:       cardRepo,
			Fork:        sharinginfra.NewForkRepository(db),
			Idempotency: sharinginfra.NewInMemForkIdempotencyStore(),
		},
	}
}

// TestSharing_AC11b_RevokedAndInvalidTokenIndistinguishable verifies that a
// revoked share link and an invalid token both return ErrLinkUnavailable (AC-11b).
func TestSharing_AC11b_RevokedAndInvalidTokenIndistinguishable(t *testing.T) {
	sc := newShareScenario(t)
	ctx := context.Background()

	created, err := sc.createUC.Execute(ctx, sc.ownerID, sc.setID)
	if err != nil {
		t.Fatalf("create link: %v", err)
	}
	if err := sc.revokeUC.Execute(ctx, sc.ownerID, created.LinkID); err != nil {
		t.Fatalf("revoke: %v", err)
	}

	// Revoked link → ErrLinkUnavailable
	_, errRevoked := sc.previewUC.Execute(ctx, created.PlainToken)
	if errRevoked != sharingapp.ErrLinkUnavailable {
		t.Fatalf("revoked: expected ErrLinkUnavailable, got %v", errRevoked)
	}

	// Invalid/nonexistent token → same ErrLinkUnavailable (AC-11b: no distinction)
	_, errInvalid := sc.previewUC.Execute(ctx, "totally-invalid-nonexistent-token")
	if errInvalid != sharingapp.ErrLinkUnavailable {
		t.Fatalf("invalid: expected ErrLinkUnavailable, got %v", errInvalid)
	}

	// Both errors must be identical at the surface (AC-11b: no existence signal)
	if errRevoked.Error() != errInvalid.Error() {
		t.Fatalf("AC-11b violated: revoked=%q, invalid=%q", errRevoked.Error(), errInvalid.Error())
	}
}

// TestSharing_AC10_ForkProducesIndependentCopy verifies that the forked set
// is owned by the recipient, not the original owner (independence).
func TestSharing_AC10_ForkProducesIndependentCopy(t *testing.T) {
	sc := newShareScenario(t)
	ctx := context.Background()

	created, err := sc.createUC.Execute(ctx, sc.ownerID, sc.setID)
	if err != nil {
		t.Fatalf("create link: %v", err)
	}

	recipientID := uuid.New()
	recipientSetID := uuid.New()
	fork, err := sc.acceptUC.Execute(ctx, created.PlainToken, recipientID, recipientSetID, uuid.New())
	if err != nil {
		t.Fatalf("accept fork: %v", err)
	}

	if fork.Set.LearnerID != recipientID {
		t.Fatalf("fork owner: expected %v, got %v", recipientID, fork.Set.LearnerID)
	}
	if fork.Set.ID != recipientSetID {
		t.Fatalf("fork set ID: expected %v, got %v", recipientSetID, fork.Set.ID)
	}
}

// TestSharing_AC14_CrossAccountCannotCreateLink verifies that a non-owner
// cannot create a share link for a set (AC-14: error hidden as "set not found").
func TestSharing_AC14_CrossAccountCannotCreateLink(t *testing.T) {
	sc := newShareScenario(t)
	ctx := context.Background()
	attackerID := uuid.New()

	_, err := sc.createUC.Execute(ctx, attackerID, sc.setID)
	if err != sharingapp.ErrSetNotOwned {
		t.Fatalf("expected ErrSetNotOwned, got %v", err)
	}
	// Error text must be "set not found" — identical to a non-existent set (AC-14)
	const wantMsg = "set not found"
	if err.Error() != wantMsg {
		t.Fatalf("AC-14 error text: expected %q, got %q", wantMsg, err.Error())
	}
}

// TestSharing_AC11_HappyPath_PreviewAndAccept is the normal share flow.
func TestSharing_AC11_HappyPath_PreviewAndAccept(t *testing.T) {
	sc := newShareScenario(t)
	ctx := context.Background()

	created, err := sc.createUC.Execute(ctx, sc.ownerID, sc.setID)
	if err != nil {
		t.Fatalf("create link: %v", err)
	}

	pv, err := sc.previewUC.Execute(ctx, created.PlainToken)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if pv.SetName != "Shared Set" {
		t.Fatalf("set name: expected 'Shared Set', got %q", pv.SetName)
	}

	_, err = sc.acceptUC.Execute(ctx, created.PlainToken, uuid.New(), uuid.New(), uuid.New())
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
}

// TestSharing_AC11_OwnerDeleteSourceLeavesCopiesIntact verifies AC-11: after a
// Recipient accepts a copy of a shared Set, the Owner deleting the source Set
// must NOT cascade to the Recipient's independent copy — it stays live.
func TestSharing_AC11_OwnerDeleteSourceLeavesCopiesIntact(t *testing.T) {
	sc := newShareScenario(t)
	ctx := context.Background()

	created, err := sc.createUC.Execute(ctx, sc.ownerID, sc.setID)
	if err != nil {
		t.Fatalf("create link: %v", err)
	}

	recipientID := uuid.New()
	recipientSetID := uuid.New()
	if _, err := sc.acceptUC.Execute(ctx, created.PlainToken, recipientID, recipientSetID, uuid.New()); err != nil {
		t.Fatalf("accept fork: %v", err)
	}

	// Owner deletes (tombstones) the source Set.
	if err := sc.setRepo.Tombstone(ctx, sc.setID, sc.ownerID, 2, time.Now().UTC()); err != nil {
		t.Fatalf("tombstone source: %v", err)
	}

	// Source is gone for the owner...
	src, err := sc.setRepo.FindByID(ctx, sc.setID, sc.ownerID)
	if err != nil {
		t.Fatalf("source read-back: %v", err)
	}
	if src.DeletedAt == nil {
		t.Fatal("expected the owner's source Set to be tombstoned")
	}

	// ...but the Recipient's independent copy remains live and usable.
	recipientCopy, err := sc.setRepo.FindByID(ctx, recipientSetID, recipientID)
	if err != nil {
		t.Fatalf("recipient copy read-back: %v (copy must survive the source deletion)", err)
	}
	if recipientCopy.DeletedAt != nil {
		t.Fatal("AC-11 violated: deleting the owner's source cascaded to the recipient's copy")
	}
}
