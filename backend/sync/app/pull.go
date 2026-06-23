package app

import (
	"context"
	"time"

	libdomain "github.com/flashcards-app/backend/library/domain"
	syncdomain "github.com/flashcards-app/backend/sync/domain"
	"github.com/google/uuid"
)

// SyncSnapshot is returned by PullUseCase. It includes tombstoned records so
// the client can reconcile deletions. SyncedAt is the server timestamp the
// client should store as its next `since` checkpoint (AC-08, AC-08b).
type SyncSnapshot struct {
	Sets           []libdomain.Set
	Cards          []libdomain.Card
	Sides          []libdomain.Side
	ReviewMarks    []libdomain.ReviewMark
	ConflictCopies []syncdomain.ConflictCopy
	SyncedAt       time.Time
}

// PullUseCase produces a full or incremental snapshot for the authenticated learner.
type PullUseCase struct {
	Sets           SetStore
	Cards          CardStore
	Sides          SideStore
	ReviewMarks    ReviewMarkStore
	ConflictCopies ConflictCopyStore
}

// Execute returns all records (since=nil → full snapshot) or only records
// updated after `since` (incremental delta). Tombstoned records are included
// so the client can apply deletions.
func (uc *PullUseCase) Execute(ctx context.Context, learnerID uuid.UUID, since *time.Time) (SyncSnapshot, error) {
	syncedAt := time.Now().UTC()

	sets, err := uc.Sets.FindByLearner(ctx, learnerID, since)
	if err != nil {
		return SyncSnapshot{}, err
	}
	cards, err := uc.Cards.FindByLearner(ctx, learnerID, since)
	if err != nil {
		return SyncSnapshot{}, err
	}
	sides, err := uc.Sides.FindByLearner(ctx, learnerID, since)
	if err != nil {
		return SyncSnapshot{}, err
	}
	marks, err := uc.ReviewMarks.FindByLearner(ctx, learnerID, since)
	if err != nil {
		return SyncSnapshot{}, err
	}
	conflicts, err := uc.ConflictCopies.FindByLearner(ctx, learnerID)
	if err != nil {
		return SyncSnapshot{}, err
	}

	return SyncSnapshot{
		Sets: sets, Cards: cards, Sides: sides, ReviewMarks: marks,
		ConflictCopies: conflicts, SyncedAt: syncedAt,
	}, nil
}
