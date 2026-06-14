//go:build integration

package infra_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/flashcards-app/backend/internal/testdb"
	"github.com/flashcards-app/backend/library/domain"
	"github.com/flashcards-app/backend/library/infra"
	"github.com/google/uuid"
)

func mustInsertLearner(t *testing.T, db *sql.DB) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := db.QueryRowContext(context.Background(),
		`INSERT INTO learners (email, password_hash) VALUES ($1, 'hash') RETURNING id`,
		"learner-"+uuid.New().String()+"@example.test",
	).Scan(&id)
	if err != nil {
		t.Fatalf("insert learner: %v", err)
	}
	return id
}

func TestSetRepo_UpsertAndFindByLearner_IncludesTombstone(t *testing.T) {
	db := testdb.MustOpen(t)
	learnerID := mustInsertLearner(t, db)
	repo := infra.NewSetRepository(db)
	ctx := context.Background()

	setID := uuid.New()
	s := domain.Set{
		ID: setID, LearnerID: learnerID, Name: "Test Set",
		Version: 1, ServerReceivedAt: time.Now().UTC(),
	}
	if err := repo.Upsert(ctx, s); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	sets, err := repo.FindByLearner(ctx, learnerID, nil)
	if err != nil || len(sets) != 1 || sets[0].Name != "Test Set" {
		t.Fatalf("FindByLearner: expected 1 set, err=%v sets=%v", err, sets)
	}

	_ = repo.Tombstone(ctx, setID, learnerID, 2, time.Now().UTC())
	sets, _ = repo.FindByLearner(ctx, learnerID, nil)
	if len(sets) != 1 || sets[0].DeletedAt == nil {
		t.Fatal("tombstoned set should appear with non-nil deleted_at")
	}
}

func TestSetRepo_FindByID_WrongLearnerReturnsErrSetNotFound(t *testing.T) {
	db := testdb.MustOpen(t)
	learnerID := mustInsertLearner(t, db)
	repo := infra.NewSetRepository(db)
	ctx := context.Background()

	setID := uuid.New()
	_ = repo.Upsert(ctx, domain.Set{ID: setID, LearnerID: learnerID, Name: "Private",
		Version: 1, ServerReceivedAt: time.Now().UTC()})

	_, err := repo.FindByID(ctx, setID, uuid.New())
	if err != domain.ErrSetNotFound {
		t.Fatalf("expected ErrSetNotFound for cross-account access, got %v", err)
	}
}

func TestSetRepo_FindByLearner_SinceCheckpoint(t *testing.T) {
	db := testdb.MustOpen(t)
	learnerID := mustInsertLearner(t, db)
	repo := infra.NewSetRepository(db)
	ctx := context.Background()

	_ = repo.Upsert(ctx, domain.Set{ID: uuid.New(), LearnerID: learnerID, Name: "Old",
		Version: 1, ServerReceivedAt: time.Now().UTC()})

	time.Sleep(2 * time.Millisecond) // ensure checkpoint is after first insert
	checkpoint := time.Now().UTC()

	_ = repo.Upsert(ctx, domain.Set{ID: uuid.New(), LearnerID: learnerID, Name: "New",
		Version: 1, ServerReceivedAt: time.Now().UTC()})

	sets, _ := repo.FindByLearner(ctx, learnerID, &checkpoint)
	if len(sets) != 1 || sets[0].Name != "New" {
		t.Fatalf("since checkpoint: expected only 'New', got %v", sets)
	}
}
