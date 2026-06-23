package cleanup

import (
	"context"
	"log/slog"
	"time"
)

type TombstonePurger interface {
	PurgeTombstones(ctx context.Context, deletedBefore time.Time) error
}

type ConflictCopyPurger interface {
	PurgeExpiredConflictCopies(ctx context.Context) error
}

type Job struct {
	tombstones     TombstonePurger
	conflictCopies ConflictCopyPurger
	recoveryWindow time.Duration
}

func NewJob(tombstones TombstonePurger, conflictCopies ConflictCopyPurger, recoveryWindow time.Duration) *Job {
	return &Job{tombstones: tombstones, conflictCopies: conflictCopies, recoveryWindow: recoveryWindow}
}

func (j *Job) RunOnce(ctx context.Context) error {
	cutoff := time.Now().UTC().Add(-j.recoveryWindow)
	if err := j.tombstones.PurgeTombstones(ctx, cutoff); err != nil {
		slog.Error("cleanup: purge tombstones failed", "err", err)
		return err
	}
	if err := j.conflictCopies.PurgeExpiredConflictCopies(ctx); err != nil {
		slog.Error("cleanup: purge conflict copies failed", "err", err)
		return err
	}
	slog.Info("cleanup: run complete", "cutoff", cutoff)
	return nil
}

// Start runs the cleanup job on the given interval until ctx is cancelled.
func (j *Job) Start(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = j.RunOnce(ctx)
		}
	}
}
