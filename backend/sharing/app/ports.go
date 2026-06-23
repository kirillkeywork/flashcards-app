package app

import (
	"context"

	libdomain "github.com/flashcards-app/backend/library/domain"
	shareddomain "github.com/flashcards-app/backend/sharing/domain"
	"github.com/google/uuid"
)

type ShareLinkStore interface {
	Create(ctx context.Context, link shareddomain.ShareLink) error
	FindByTokenHash(ctx context.Context, hash string) (shareddomain.ShareLink, error)
	FindBySet(ctx context.Context, setID, ownerLearnerID uuid.UUID) ([]shareddomain.ShareLink, error)
	Revoke(ctx context.Context, id, ownerLearnerID uuid.UUID) error
}

type SetReader interface {
	FindByID(ctx context.Context, id, learnerID uuid.UUID) (libdomain.Set, error)
}

type CardReader interface {
	FindBySet(ctx context.Context, setID, learnerID uuid.UUID) ([]libdomain.Card, error)
}

// Forker is the transactional deep-copy operation from T08.
type Forker interface {
	Execute(ctx context.Context, spec shareddomain.ForkSpec, sourceSetID, sourceLearnerID uuid.UUID) (libdomain.Set, []libdomain.Card, []libdomain.Side, error)
}

// ForkResult is the data returned (and cached) from a successful fork.
type ForkResult struct {
	Set   libdomain.Set
	Cards []libdomain.Card
	Sides []libdomain.Side
}

// ForkIdempotencyStore caches AcceptFork results by the client-provided
// Idempotency-Key so network retries never produce duplicate forks.
type ForkIdempotencyStore interface {
	Load(ctx context.Context, key uuid.UUID) (ForkResult, bool, error)
	Store(ctx context.Context, key uuid.UUID, result ForkResult) error
}

// ShareLinkPreview is returned by PreviewSharedSetUseCase.
type ShareLinkPreview struct {
	SetName   string
	CardCount int
}
