package domain_test

import (
	"testing"
	"time"

	"github.com/flashcards-app/backend/sync/domain"
	"github.com/google/uuid"
)

var (
	t0 = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t1 = t0.Add(time.Second)
	t2 = t1.Add(time.Second)
)

func cardState(receivedAt time.Time, version int64, deleted bool) domain.CardState {
	return domain.CardState{
		ID:               uuid.New(),
		Version:          version,
		ServerReceivedAt: receivedAt,
		IsDeleted:        deleted,
	}
}

func mutation(receivedAt time.Time, version int64) domain.Mutation {
	return domain.Mutation{
		ID:               uuid.New(),
		Type:             domain.MutationTypeCardUpdate,
		CardID:           uuid.New(),
		Version:          version,
		ServerReceivedAt: receivedAt,
	}
}

func TestReconcile_Apply_IncomingNewerWins(t *testing.T) {
	incoming := mutation(t2, 2)
	current := cardState(t1, 1, false)
	result := domain.Reconcile(incoming, &current)
	if result.Kind != domain.ReconcileApply {
		t.Fatalf("expected Apply, got %v", result.Kind)
	}
}

func TestReconcile_SkipTombstoneWins_DeleteNewerThanEdit(t *testing.T) {
	incoming := mutation(t1, 1) // edit
	current := cardState(t2, 2, true) // tombstone is newer
	result := domain.Reconcile(incoming, &current)
	if result.Kind != domain.ReconcileSkipTombstoneWins {
		t.Fatalf("expected SkipTombstoneWins, got %v", result.Kind)
	}
}

func TestReconcile_ConflictApply_TrueConflict(t *testing.T) {
	// Two devices branched from the same base version: current is already at
	// version 2, the incoming edit also carries version 2 (did not advance past
	// current) but arrives later (t2 > t1). Latest-received wins AND a conflict
	// copy of the losing current version is produced.
	incoming := mutation(t2, 2)
	current := cardState(t1, 2, false)
	result := domain.Reconcile(incoming, &current)
	if result.Kind != domain.ReconcileConflictApply {
		t.Fatalf("expected ConflictApply, got %v", result.Kind)
	}
	if result.ConflictCopy == nil {
		t.Fatal("expected a conflict copy to be populated")
	}
}

func TestReconcile_Apply_SequentialEditNoConflict(t *testing.T) {
	// A clean sequential edit advances the version (base+1); it must NOT be
	// mistaken for a concurrent conflict.
	incoming := mutation(t2, 3)
	current := cardState(t1, 2, false)
	result := domain.Reconcile(incoming, &current)
	if result.Kind != domain.ReconcileApply {
		t.Fatalf("expected plain Apply for a sequential edit, got %v", result.Kind)
	}
	if result.ConflictCopy != nil {
		t.Fatal("a sequential edit must not create a conflict copy")
	}
}

func TestReconcile_SkipDuplicate_SameMutationID(t *testing.T) {
	id := uuid.New()
	incoming := domain.Mutation{
		ID:               id,
		Type:             domain.MutationTypeCardUpdate,
		CardID:           uuid.New(),
		Version:          1,
		ServerReceivedAt: t1,
		AlreadyProcessed: true,
	}
	current := cardState(t0, 0, false)
	result := domain.Reconcile(incoming, &current)
	if result.Kind != domain.ReconcileSkipDuplicate {
		t.Fatalf("expected SkipDuplicate, got %v", result.Kind)
	}
}

func TestReconcile_TieBreak_HigherVersionDisplacesOnEqualTimestamp(t *testing.T) {
	// Exact server_received_at tie for the SAME card: the higher version is the
	// deterministic winner (displaces current → Apply), and the decision is
	// stable across repeated evaluations so every device converges (AC-07).
	cur := cardState(t1, 2, false)
	higher := mutation(t1, 3) // same timestamp, version advanced past current

	first := domain.Reconcile(higher, &cur).Kind
	if first != domain.ReconcileApply {
		t.Fatalf("higher version on an equal timestamp must win (Apply), got %v", first)
	}
	for i := 0; i < 50; i++ {
		if got := domain.Reconcile(higher, &cur).Kind; got != first {
			t.Fatalf("tie-break is non-deterministic across runs: first=%v got=%v", first, got)
		}
	}

	// A strictly lower version on the same timestamp must NOT be treated as newer.
	lower := mutation(t1, 1)
	curForLower := cardState(t1, 2, false)
	curForLower.IsDeleted = true // make "not newer" observable: tombstone is retained
	if got := domain.Reconcile(lower, &curForLower).Kind; got != domain.ReconcileSkipTombstoneWins {
		t.Fatalf("lower version on equal timestamp is not newer; tombstone must win, got %v", got)
	}
}
