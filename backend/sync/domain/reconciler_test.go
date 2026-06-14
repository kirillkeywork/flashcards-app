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
	// incoming is newer but current is a concurrent non-deleted edit
	incoming := mutation(t2, 2)
	current := cardState(t1, 1, false)
	current.HasConcurrentEdit = true
	result := domain.Reconcile(incoming, &current)
	if result.Kind != domain.ReconcileConflictApply {
		t.Fatalf("expected ConflictApply, got %v", result.Kind)
	}
	if result.ConflictCopy == nil {
		t.Fatal("expected a conflict copy to be populated")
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

func TestReconcile_TieBreak_Deterministic(t *testing.T) {
	// Same server_received_at — tie-break by version (higher version wins).
	inc1 := mutation(t1, 2)
	inc2 := mutation(t1, 2)
	inc1.CardID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	inc2.CardID = uuid.MustParse("00000000-0000-0000-0000-000000000002")
	cur := cardState(t1, 1, false)

	r1 := domain.Reconcile(inc1, &cur)
	r2 := domain.Reconcile(inc2, &cur)

	// Both should return the same result kind (Apply wins when version is higher than current).
	if r1.Kind != r2.Kind {
		t.Fatalf("tie-break is non-deterministic: r1=%v r2=%v", r1.Kind, r2.Kind)
	}
}
