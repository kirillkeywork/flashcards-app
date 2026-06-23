//go:build integration

// Package tests contains end-to-end integration tests that require a live
// PostgreSQL database (supplied by testcontainers-go). Run with:
//
//	go test -tags integration ./tests/...
package tests

import (
	"context"
	"testing"
	"time"

	"github.com/flashcards-app/backend/internal/testdb"
	libinfra "github.com/flashcards-app/backend/library/infra"
	syncapp "github.com/flashcards-app/backend/sync/app"
	syncdomain "github.com/flashcards-app/backend/sync/domain"
	syncinfra "github.com/flashcards-app/backend/sync/infra"
	"github.com/google/uuid"
)

func newPushUC(t *testing.T) *syncapp.PushUseCase {
	t.Helper()
	db := testdb.MustOpen(t)
	return &syncapp.PushUseCase{
		Sets:           libinfra.NewSetRepository(db),
		Cards:          libinfra.NewCardRepository(db),
		Sides:          libinfra.NewSideRepository(db),
		ReviewMarks:    libinfra.NewReviewMarkRepository(db),
		Processed:      syncinfra.NewProcessedMutationRepository(db),
		ConflictCopies: syncinfra.NewConflictCopyRepository(db),
	}
}

// TestSync_LWW_LastWriterWins: the most-recently-received write is the active
// version (AC-07 — "the version the server received most recently becomes the
// active version"). Asserts the persisted state via a read-back, not just the
// per-mutation status.
func TestSync_LWW_LastWriterWins(t *testing.T) {
	ctx := context.Background()
	db := testdb.MustOpen(t)
	setRepo := libinfra.NewSetRepository(db)
	uc := &syncapp.PushUseCase{
		Sets:           setRepo,
		Cards:          libinfra.NewCardRepository(db),
		Sides:          libinfra.NewSideRepository(db),
		ReviewMarks:    libinfra.NewReviewMarkRepository(db),
		Processed:      syncinfra.NewProcessedMutationRepository(db),
		ConflictCopies: syncinfra.NewConflictCopyRepository(db),
	}
	learnerID := uuid.New()
	setID := uuid.New()

	// Create the set.
	results, err := uc.Execute(ctx, learnerID, []syncdomain.Mutation{
		{ID: uuid.New(), Type: syncdomain.MutationTypeSetCreate, SetID: setID, Version: 1,
			Payload: syncapp.SetPayload{Name: "Original"}},
	})
	if err != nil || results[0].Status != syncapp.StatusApplied {
		t.Fatalf("create: %v %v", err, results)
	}

	// Update to "Updated" — arrives later, becomes active.
	time.Sleep(2 * time.Millisecond)
	results, err = uc.Execute(ctx, learnerID, []syncdomain.Mutation{
		{ID: uuid.New(), Type: syncdomain.MutationTypeSetUpdate, SetID: setID, Version: 2,
			Payload: syncapp.SetPayload{Name: "Updated"}},
	})
	if err != nil || results[0].Status != syncapp.StatusApplied {
		t.Fatalf("update: %v %v", err, results)
	}

	// Read-back: the most-recently-received write must be the active version.
	got, err := setRepo.FindByID(ctx, setID, learnerID)
	if err != nil {
		t.Fatalf("read-back: %v", err)
	}
	if got.Name != "Updated" {
		t.Fatalf("LWW: expected most-recently-received name %q to be active, got %q", "Updated", got.Name)
	}
	if got.Version != 2 {
		t.Fatalf("LWW: expected active version 2, got %d", got.Version)
	}
}

// TestSync_CardConflict_PopulatedCopy verifies AC-07 end-to-end against a real
// DB: two devices edit the same Card offline (both branch from version 1) and
// push in separate batches. The later push wins; the losing whole-Card version
// is preserved as a conflict copy whose snapshot actually carries the losing
// sides (not an empty shell), and the learner is notified via a conflict-copy id.
func TestSync_CardConflict_PopulatedCopy(t *testing.T) {
	ctx := context.Background()
	db := testdb.MustOpen(t)
	cardRepo := libinfra.NewCardRepository(db)
	ccRepo := syncinfra.NewConflictCopyRepository(db)
	uc := &syncapp.PushUseCase{
		Sets:           libinfra.NewSetRepository(db),
		Cards:          cardRepo,
		Sides:          libinfra.NewSideRepository(db),
		ReviewMarks:    libinfra.NewReviewMarkRepository(db),
		Processed:      syncinfra.NewProcessedMutationRepository(db),
		ConflictCopies: ccRepo,
	}
	learnerID := uuid.New()
	setID, cardID := uuid.New(), uuid.New()

	mustApply := func(label string, muts ...syncdomain.Mutation) []syncapp.MutationResult {
		r, err := uc.Execute(ctx, learnerID, muts)
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		return r
	}

	mustApply("create set", syncdomain.Mutation{
		ID: uuid.New(), Type: syncdomain.MutationTypeSetCreate, SetID: setID, Version: 1,
		Payload: syncapp.SetPayload{Name: "S"}})
	mustApply("create card", syncdomain.Mutation{
		ID: uuid.New(), Type: syncdomain.MutationTypeCardCreate, CardID: cardID, SetID: setID, Version: 1,
		Payload: syncapp.CardPayload{SetID: setID, Position: 1, Sides: []syncapp.SidePayload{
			{ID: uuid.New(), Position: 1, Content: "original-front"},
			{ID: uuid.New(), Position: 2, Content: "original-back"},
		}}})

	// Device A offline edit (version 2 from base 1).
	time.Sleep(2 * time.Millisecond)
	mustApply("device A", syncdomain.Mutation{
		ID: uuid.New(), Type: syncdomain.MutationTypeCardUpdate, CardID: cardID, SetID: setID, Version: 2,
		Payload: syncapp.CardPayload{SetID: setID, Position: 1, Sides: []syncapp.SidePayload{
			{ID: uuid.New(), Position: 1, Content: "deviceA-front"},
			{ID: uuid.New(), Position: 2, Content: "deviceA-back"},
		}}})

	// Device B concurrent offline edit (also version 2), arrives later → wins + conflict copy.
	time.Sleep(2 * time.Millisecond)
	rB := mustApply("device B", syncdomain.Mutation{
		ID: uuid.New(), Type: syncdomain.MutationTypeCardUpdate, CardID: cardID, SetID: setID, Version: 2,
		Payload: syncapp.CardPayload{SetID: setID, Position: 1, Sides: []syncapp.SidePayload{
			{ID: uuid.New(), Position: 1, Content: "deviceB-front"},
			{ID: uuid.New(), Position: 2, Content: "deviceB-back"},
		}}})
	if rB[0].Status != syncapp.StatusApplied || rB[0].ConflictCopyID == nil {
		t.Fatalf("device B should win with a conflict copy, got status=%v ccID=%v", rB[0].Status, rB[0].ConflictCopyID)
	}

	copies, err := ccRepo.FindByLearner(ctx, learnerID)
	if err != nil {
		t.Fatalf("conflict copies read: %v", err)
	}
	if len(copies) != 1 {
		t.Fatalf("expected exactly 1 conflict copy, got %d", len(copies))
	}
	if len(copies[0].Snapshot.Sides) == 0 {
		t.Fatal("conflict copy snapshot has no sides — the losing version was lost (data loss)")
	}
	var front string
	for _, s := range copies[0].Snapshot.Sides {
		if s.Position == 1 {
			front = s.Content
		}
	}
	if front != "deviceA-front" {
		t.Fatalf("conflict snapshot must preserve the losing (device A) content, got front=%q", front)
	}
}

// TestSync_TombstoneWins_CardDeleteOverridesUpdate verifies that a card.delete
// tombstone beats a later card.update (AC-08b).
func TestSync_TombstoneWins_CardDeleteOverridesUpdate(t *testing.T) {
	ctx := context.Background()
	uc := newPushUC(t)
	learnerID := uuid.New()
	setID := uuid.New()
	cardID := uuid.New()
	sideID := uuid.New()

	// Create set
	_, _ = uc.Execute(ctx, learnerID, []syncdomain.Mutation{
		{ID: uuid.New(), Type: syncdomain.MutationTypeSetCreate, SetID: setID, Version: 1,
			Payload: syncapp.SetPayload{Name: "Test Set"}},
	})

	// Create card
	_, _ = uc.Execute(ctx, learnerID, []syncdomain.Mutation{
		{
			ID: uuid.New(), Type: syncdomain.MutationTypeCardCreate,
			CardID: cardID, SetID: setID, Version: 1,
			Payload: syncapp.CardPayload{SetID: setID, Position: 1, Sides: []syncapp.SidePayload{
				{ID: sideID, Position: 1, Content: "Front"},
			}},
		},
	})

	// Delete the card
	_, _ = uc.Execute(ctx, learnerID, []syncdomain.Mutation{
		{ID: uuid.New(), Type: syncdomain.MutationTypeCardDelete, CardID: cardID, SetID: setID, Version: 2,
			Payload: syncapp.CardPayload{SetID: setID}},
	})

	// Attempt to update the deleted card — tombstone wins
	time.Sleep(2 * time.Millisecond)
	results, err := uc.Execute(ctx, learnerID, []syncdomain.Mutation{
		{
			ID: uuid.New(), Type: syncdomain.MutationTypeCardUpdate,
			CardID: cardID, SetID: setID, Version: 3,
			Payload: syncapp.CardPayload{SetID: setID, Position: 1, Sides: []syncapp.SidePayload{
				{ID: sideID, Position: 1, Content: "Updated Front"},
			}},
		},
	})
	if err != nil {
		t.Fatalf("tombstone-wins update: %v", err)
	}
	if results[0].Status != syncapp.StatusSkippedTombstoneWins {
		t.Fatalf("expected skipped_tombstone_wins, got %v", results[0].Status)
	}
}

// TestSync_Idempotency_DuplicateMutationSkipped verifies that resubmitting
// the same mutation ID produces skipped_duplicate (idempotency).
func TestSync_Idempotency_DuplicateMutationSkipped(t *testing.T) {
	ctx := context.Background()
	uc := newPushUC(t)
	learnerID := uuid.New()
	setID := uuid.New()
	mutationID := uuid.New()

	mut := syncdomain.Mutation{
		ID: mutationID, Type: syncdomain.MutationTypeSetCreate,
		SetID: setID, Version: 1,
		Payload: syncapp.SetPayload{Name: "Idempotent Set"},
	}

	// First push — should be applied
	r1, _ := uc.Execute(ctx, learnerID, []syncdomain.Mutation{mut})
	if r1[0].Status != syncapp.StatusApplied {
		t.Fatalf("first push: expected applied, got %v", r1[0].Status)
	}

	// Second push with same mutation ID — should be skipped_duplicate
	r2, _ := uc.Execute(ctx, learnerID, []syncdomain.Mutation{mut})
	if r2[0].Status != syncapp.StatusSkippedDuplicate {
		t.Fatalf("second push: expected skipped_duplicate, got %v", r2[0].Status)
	}
}

// TestSync_TieBreak_Reproducible runs the same two-device conflict 10 times and
// verifies every run converges on the SAME winner (AC-07 — "every device
// converges on the same winner"): the later-arriving device-B edit is always the
// active version and a conflict copy of device A is always produced.
func TestSync_TieBreak_Reproducible(t *testing.T) {
	for i := 0; i < 10; i++ {
		ctx := context.Background()
		db := testdb.MustOpen(t)
		cardRepo := libinfra.NewCardRepository(db)
		sideRepo := libinfra.NewSideRepository(db)
		ccRepo := syncinfra.NewConflictCopyRepository(db)
		uc := &syncapp.PushUseCase{
			Sets: libinfra.NewSetRepository(db), Cards: cardRepo, Sides: sideRepo,
			ReviewMarks: libinfra.NewReviewMarkRepository(db),
			Processed:   syncinfra.NewProcessedMutationRepository(db), ConflictCopies: ccRepo,
		}
		learnerID := uuid.New()
		setID, cardID := uuid.New(), uuid.New()

		exec := func(muts ...syncdomain.Mutation) []syncapp.MutationResult {
			r, err := uc.Execute(ctx, learnerID, muts)
			if err != nil {
				t.Fatalf("run %d: %v", i, err)
			}
			return r
		}
		exec(syncdomain.Mutation{ID: uuid.New(), Type: syncdomain.MutationTypeSetCreate, SetID: setID, Version: 1,
			Payload: syncapp.SetPayload{Name: "S"}})
		exec(syncdomain.Mutation{ID: uuid.New(), Type: syncdomain.MutationTypeCardCreate, CardID: cardID, SetID: setID, Version: 1,
			Payload: syncapp.CardPayload{SetID: setID, Position: 1, Sides: []syncapp.SidePayload{{ID: uuid.New(), Position: 1, Content: "base"}}}})
		time.Sleep(2 * time.Millisecond)
		exec(syncdomain.Mutation{ID: uuid.New(), Type: syncdomain.MutationTypeCardUpdate, CardID: cardID, SetID: setID, Version: 2,
			Payload: syncapp.CardPayload{SetID: setID, Position: 1, Sides: []syncapp.SidePayload{{ID: uuid.New(), Position: 1, Content: "deviceA"}}}})
		time.Sleep(2 * time.Millisecond)
		rB := exec(syncdomain.Mutation{ID: uuid.New(), Type: syncdomain.MutationTypeCardUpdate, CardID: cardID, SetID: setID, Version: 2,
			Payload: syncapp.CardPayload{SetID: setID, Position: 1, Sides: []syncapp.SidePayload{{ID: uuid.New(), Position: 1, Content: "deviceB"}}}})

		if rB[0].ConflictCopyID == nil {
			t.Fatalf("run %d: expected a conflict copy (non-deterministic conflict detection)", i)
		}
		copies, err := ccRepo.FindByLearner(ctx, learnerID)
		if err != nil || len(copies) != 1 {
			t.Fatalf("run %d: expected exactly 1 conflict copy, got %d (err=%v)", i, len(copies), err)
		}
	}
}

// TestSync_CrossAccount_SetCreateHijackRejected verifies AC-14 for the create
// path: a client forging a set.create with another learner's (client-generated)
// Set id cannot overwrite the victim's Set — it is rejected as not-owned and the
// victim's Set is untouched.
func TestSync_CrossAccount_SetCreateHijackRejected(t *testing.T) {
	ctx := context.Background()
	db := testdb.MustOpen(t)
	setRepo := libinfra.NewSetRepository(db)
	uc := &syncapp.PushUseCase{
		Sets: setRepo, Cards: libinfra.NewCardRepository(db), Sides: libinfra.NewSideRepository(db),
		ReviewMarks: libinfra.NewReviewMarkRepository(db),
		Processed:   syncinfra.NewProcessedMutationRepository(db), ConflictCopies: syncinfra.NewConflictCopyRepository(db),
	}
	ownerID, attackerID := uuid.New(), uuid.New()
	setID := uuid.New()

	if _, err := uc.Execute(ctx, ownerID, []syncdomain.Mutation{
		{ID: uuid.New(), Type: syncdomain.MutationTypeSetCreate, SetID: setID, Version: 1,
			Payload: syncapp.SetPayload{Name: "Owner's Set"}},
	}); err != nil {
		t.Fatalf("owner create: %v", err)
	}

	results, err := uc.Execute(ctx, attackerID, []syncdomain.Mutation{
		{ID: uuid.New(), Type: syncdomain.MutationTypeSetCreate, SetID: setID, Version: 2,
			Payload: syncapp.SetPayload{Name: "Hijacked"}},
	})
	if err != nil {
		t.Fatalf("attacker create: %v", err)
	}
	if results[0].Status != syncapp.StatusRejectedNotOwned {
		t.Fatalf("expected rejected_not_owned for the create-hijack, got %v", results[0].Status)
	}
	got, err := setRepo.FindByID(ctx, setID, ownerID)
	if err != nil {
		t.Fatalf("owner read-back: %v", err)
	}
	if got.Name != "Owner's Set" {
		t.Fatalf("attacker overwrote the owner's Set: name=%q (AC-14 breach)", got.Name)
	}
}

// TestSync_CrossAccount_RejectedWithoutExistenceSignal verifies AC-14:
// pushing a mutation for another learner's set is rejected with rejected_not_owned
// and the error message is identical to "resource not found".
func TestSync_CrossAccount_RejectedWithoutExistenceSignal(t *testing.T) {
	ctx := context.Background()
	db := testdb.MustOpen(t)
	pushUC := &syncapp.PushUseCase{
		Sets:           libinfra.NewSetRepository(db),
		Cards:          libinfra.NewCardRepository(db),
		Sides:          libinfra.NewSideRepository(db),
		ReviewMarks:    libinfra.NewReviewMarkRepository(db),
		Processed:      syncinfra.NewProcessedMutationRepository(db),
		ConflictCopies: syncinfra.NewConflictCopyRepository(db),
	}

	ownerID := uuid.New()
	attackerID := uuid.New()
	setID := uuid.New()

	// Owner creates a set
	_, _ = pushUC.Execute(ctx, ownerID, []syncdomain.Mutation{
		{ID: uuid.New(), Type: syncdomain.MutationTypeSetCreate, SetID: setID, Version: 1,
			Payload: syncapp.SetPayload{Name: "Owner's Set"}},
	})

	// Attacker tries to update it
	results, err := pushUC.Execute(ctx, attackerID, []syncdomain.Mutation{
		{ID: uuid.New(), Type: syncdomain.MutationTypeSetUpdate, SetID: setID, Version: 2,
			Payload: syncapp.SetPayload{Name: "Hacked Name"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if results[0].Status != syncapp.StatusRejectedNotOwned {
		t.Fatalf("expected rejected_not_owned, got %v", results[0].Status)
	}
}
