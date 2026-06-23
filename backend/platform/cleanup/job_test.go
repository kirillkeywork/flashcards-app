package cleanup_test

import (
	"context"
	"testing"
	"time"

	"github.com/flashcards-app/backend/platform/cleanup"
)

type fakeTombstonePurger struct{ called bool; err error }

func (f *fakeTombstonePurger) PurgeTombstones(ctx context.Context, deletedBefore time.Time) error {
	f.called = true
	return f.err
}

type fakeConflictCopyPurger struct{ called bool; err error }

func (f *fakeConflictCopyPurger) PurgeExpiredConflictCopies(ctx context.Context) error {
	f.called = true
	return f.err
}

func TestCleanupJob_RunOnce(t *testing.T) {
	tombstones := &fakeTombstonePurger{}
	conflicts := &fakeConflictCopyPurger{}

	job := cleanup.NewJob(tombstones, conflicts, 30*24*time.Hour)
	if err := job.RunOnce(context.Background()); err != nil {
		t.Fatalf("RunOnce: %v", err)
	}
	if !tombstones.called {
		t.Fatal("expected PurgeTombstones to be called")
	}
	if !conflicts.called {
		t.Fatal("expected PurgeExpiredConflictCopies to be called")
	}
}
