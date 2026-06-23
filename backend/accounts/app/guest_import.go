package app

import (
	"context"

	syncdomain "github.com/flashcards-app/backend/sync/domain"
	"github.com/google/uuid"
)

// MutationProcessor is implemented by the sync app layer (T10). Using an interface avoids
// a circular package dependency between accounts and sync.
type MutationProcessor interface {
	Process(ctx context.Context, learnerID uuid.UUID, mutations []syncdomain.Mutation) error
}

type GuestImportUseCase struct{ Processor MutationProcessor }

// Execute takes the Guest's queued mutations and processes them under the newly registered
// learner, transitioning local-only data into the account (AC-13b).
func (uc *GuestImportUseCase) Execute(ctx context.Context, learnerID uuid.UUID, mutations []syncdomain.Mutation) error {
	return uc.Processor.Process(ctx, learnerID, mutations)
}
