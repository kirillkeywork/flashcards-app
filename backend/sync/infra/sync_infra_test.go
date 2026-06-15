//go:build integration

package infra_test

import (
	"context"
	"testing"
	"time"

	"github.com/flashcards-app/backend/internal/testdb"
	syncinfra "github.com/flashcards-app/backend/sync/infra"
	"github.com/google/uuid"
)

func mustInsertLearner(t *testing.T, db interface {
	QueryRowContext(context.Context, string, ...any) interface{ Scan(...any) error }
}) uuid.UUID {
	t.Helper()
	// Handled separately with *sql.DB below.
	return uuid.New()
}

func TestProcessedMutationRepo_IdempotencyKey(t *testing.T) {
	db := testdb.MustOpen(t)
	repo := syncinfra.NewProcessedMutationRepository(db)
	ctx := context.Background()

	// Need a learner FK — insert directly.
	var learnerID uuid.UUID
	_ = db.QueryRowContext(ctx, `INSERT INTO learners (email, password_hash) VALUES ($1, 'h') RETURNING id`,
		"sync-test@example.test").Scan(&learnerID)

	id := uuid.New()
	ok, _ := repo.HasBeenProcessed(ctx, id)
	if ok {
		t.Fatal("should not be processed yet")
	}

	_ = repo.MarkProcessed(ctx, id, learnerID)
	ok, _ = repo.HasBeenProcessed(ctx, id)
	if !ok {
		t.Fatal("should be processed after MarkProcessed")
	}

	// Second call is no-op (ON CONFLICT DO NOTHING).
	if err := repo.MarkProcessed(ctx, id, learnerID); err != nil {
		t.Fatalf("second MarkProcessed should be no-op: %v", err)
	}
}

func TestConflictCopyRepo_CreateAndDeleteExpired(t *testing.T) {
	db := testdb.MustOpen(t)
	ccRepo := syncinfra.NewConflictCopyRepository(db)
	ctx := context.Background()

	// Insert learner + set + card as FK prerequisites.
	var learnerID, cardID uuid.UUID
	_ = db.QueryRowContext(ctx, `INSERT INTO learners (email, password_hash) VALUES ($1, 'h') RETURNING id`,
		"cc-test@example.test").Scan(&learnerID)
	setID := uuid.New()
	_, _ = db.ExecContext(ctx, `INSERT INTO sets (id, learner_id, name) VALUES ($1, $2, 'S')`, setID, learnerID)
	cardID = uuid.New()
	_, _ = db.ExecContext(ctx, `INSERT INTO cards (id, set_id, learner_id, position) VALUES ($1, $2, $3, 0)`, cardID, setID, learnerID)

	cc := syncinfra.NewConflictCopyForTest(cardID, learnerID, time.Now().UTC().Add(-time.Hour))
	_ = ccRepo.Create(ctx, cc)

	copies, _ := ccRepo.FindByLearner(ctx, learnerID)
	if len(copies) != 1 {
		t.Fatalf("expected 1 conflict copy, got %d", len(copies))
	}

	n, err := ccRepo.DeleteExpired(ctx, time.Now().UTC())
	if err != nil || n != 1 {
		t.Fatalf("DeleteExpired: n=%d err=%v", n, err)
	}
	copies, _ = ccRepo.FindByLearner(ctx, learnerID)
	if len(copies) != 0 {
		t.Fatal("conflict copy should have been deleted")
	}
}
