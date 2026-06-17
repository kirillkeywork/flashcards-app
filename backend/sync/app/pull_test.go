package app_test

import (
	"context"
	"testing"
	"time"

	syncapp "github.com/flashcards-app/backend/sync/app"
	libdomain "github.com/flashcards-app/backend/library/domain"
	"github.com/google/uuid"
)

func newPull(sets *fakeSetStore, cards *fakeCardStore, sides *fakeSideStore) *syncapp.PullUseCase {
	return &syncapp.PullUseCase{
		Sets: sets, Cards: cards, Sides: sides,
		ReviewMarks: &fakeReviewMarkStore{},
		ConflictCopies: &fakeConflictCopyStore{},
	}
}

func TestPull_FullSnapshot_AllRecordsReturned(t *testing.T) {
	sets := newFakeSetStore()
	cards := newFakeCardStore()
	sides := newFakeSideStore()
	uc := newPull(sets, cards, sides)
	learner := uuid.New()
	setID := uuid.New()
	ctx := context.Background()
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learner, Name: "S", Version: 1})
	now := time.Now().UTC()
	deleted := now.Add(-time.Hour)
	sets.sets[uuid.New()] = libdomain.Set{
		ID: uuid.New(), LearnerID: learner, Name: "Deleted", Version: 2,
		DeletedAt: &deleted,
	}

	snap, err := uc.Execute(ctx, learner, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Sets) != 2 {
		t.Fatalf("expected 2 sets (live + tombstoned), got %d", len(snap.Sets))
	}
	if snap.SyncedAt.IsZero() {
		t.Fatal("SyncedAt must not be zero")
	}
}

func TestPull_IncrementalDelta_RespectsCheckpoint(t *testing.T) {
	sets := newFakeSetStore()
	cards := newFakeCardStore()
	sides := newFakeSideStore()
	learner := uuid.New()
	ctx := context.Background()

	checkpoint := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	// "Old" set – would be excluded by the since filter.
	oldID := uuid.New()
	sets.sets[oldID] = libdomain.Set{
		ID: oldID, LearnerID: learner, Name: "Old", Version: 1,
		UpdatedAt: checkpoint.Add(-time.Hour),
	}
	// "New" set – updated after checkpoint, must appear.
	newID := uuid.New()
	sets.sets[newID] = libdomain.Set{
		ID: newID, LearnerID: learner, Name: "New", Version: 2,
		UpdatedAt: checkpoint.Add(time.Hour),
	}

	// Patch FindByLearner to actually filter by since (fakeSetStore ignores since).
	// Instead use a thin wrapper.
	filteredSets := &sinceFilterSetStore{inner: sets, checkpoint: checkpoint}
	uc := &syncapp.PullUseCase{
		Sets: filteredSets, Cards: cards, Sides: sides,
		ReviewMarks: &fakeReviewMarkStore{},
		ConflictCopies: &fakeConflictCopyStore{},
	}

	since := checkpoint
	snap, err := uc.Execute(ctx, learner, &since)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Sets) != 1 || snap.Sets[0].ID != newID {
		t.Fatalf("incremental delta should return only 1 new set, got %d", len(snap.Sets))
	}
}

func TestPull_SyncedAt_MonotonicallyIncreasing(t *testing.T) {
	sets := newFakeSetStore()
	cards := newFakeCardStore()
	sides := newFakeSideStore()
	uc := newPull(sets, cards, sides)
	learner := uuid.New()
	ctx := context.Background()

	before := time.Now().UTC()
	snap, err := uc.Execute(ctx, learner, nil)
	after := time.Now().UTC()
	if err != nil {
		t.Fatal(err)
	}
	if snap.SyncedAt.Before(before) || snap.SyncedAt.After(after) {
		t.Fatalf("SyncedAt %v not within [%v, %v]", snap.SyncedAt, before, after)
	}
}

// sinceFilterSetStore wraps fakeSetStore and applies the since filter.
type sinceFilterSetStore struct {
	inner      *fakeSetStore
	checkpoint time.Time
}

func (s *sinceFilterSetStore) Upsert(ctx context.Context, set libdomain.Set) error {
	return s.inner.Upsert(ctx, set)
}
func (s *sinceFilterSetStore) Tombstone(ctx context.Context, id, l uuid.UUID, v int64, at time.Time) error {
	return s.inner.Tombstone(ctx, id, l, v, at)
}
func (s *sinceFilterSetStore) FindByID(ctx context.Context, id, l uuid.UUID) (libdomain.Set, error) {
	return s.inner.FindByID(ctx, id, l)
}
func (s *sinceFilterSetStore) FindByIDAnyLearner(ctx context.Context, id uuid.UUID) (libdomain.Set, error) {
	return s.inner.FindByIDAnyLearner(ctx, id)
}
func (s *sinceFilterSetStore) FindByLearner(ctx context.Context, learnerID uuid.UUID, since *time.Time) ([]libdomain.Set, error) {
	all, err := s.inner.FindByLearner(ctx, learnerID, nil)
	if err != nil || since == nil {
		return all, err
	}
	var out []libdomain.Set
	for _, set := range all {
		if set.UpdatedAt.After(*since) {
			out = append(out, set)
		}
	}
	return out, nil
}
