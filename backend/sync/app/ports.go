package app

import (
	"context"
	"time"

	libdomain "github.com/flashcards-app/backend/library/domain"
	syncdomain "github.com/flashcards-app/backend/sync/domain"
	"github.com/google/uuid"
)

type SetStore interface {
	Upsert(ctx context.Context, s libdomain.Set) error
	Tombstone(ctx context.Context, setID, learnerID uuid.UUID, version int64, serverReceivedAt time.Time) error
	FindByID(ctx context.Context, id, learnerID uuid.UUID) (libdomain.Set, error)
	FindByLearner(ctx context.Context, learnerID uuid.UUID, since *time.Time) ([]libdomain.Set, error)
}

type CardStore interface {
	Upsert(ctx context.Context, c libdomain.Card) error
	Tombstone(ctx context.Context, cardID, learnerID uuid.UUID, version int64, serverReceivedAt time.Time) error
	FindByID(ctx context.Context, id, learnerID uuid.UUID) (libdomain.Card, error)
	FindByLearner(ctx context.Context, learnerID uuid.UUID, since *time.Time) ([]libdomain.Card, error)
}

type SideStore interface {
	UpsertBatch(ctx context.Context, sides []libdomain.Side) error
	FindByLearner(ctx context.Context, learnerID uuid.UUID, since *time.Time) ([]libdomain.Side, error)
}

type ReviewMarkStore interface {
	Append(ctx context.Context, rm libdomain.ReviewMark) error
	FindLatestByLearnerCard(ctx context.Context, learnerID, cardID uuid.UUID) (libdomain.ReviewMark, error)
	FindByLearner(ctx context.Context, learnerID uuid.UUID, since *time.Time) ([]libdomain.ReviewMark, error)
}

type ProcessedMutationStore interface {
	HasBeenProcessed(ctx context.Context, id uuid.UUID) (bool, error)
	MarkProcessed(ctx context.Context, id, learnerID uuid.UUID) error
}

type ConflictCopyStore interface {
	Create(ctx context.Context, cc syncdomain.ConflictCopy) error
	FindByLearner(ctx context.Context, learnerID uuid.UUID) ([]syncdomain.ConflictCopy, error)
}
