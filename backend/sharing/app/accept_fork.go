package app

import (
	"context"
	"errors"

	shareddomain "github.com/flashcards-app/backend/sharing/domain"
	"github.com/google/uuid"
)

type AcceptForkUseCase struct {
	Links          ShareLinkStore
	Cards          CardReader
	Fork           Forker
	Idempotency    ForkIdempotencyStore
}

// Execute forks the source Set into the recipient's library. The client supplies
// recipientSetID (ADR-0008) and a unique idempotencyKey that prevents a double-fork
// on network retry (TTL managed by the ForkIdempotencyStore).
func (uc *AcceptForkUseCase) Execute(
	ctx context.Context,
	plainToken string,
	recipientLearnerID, recipientSetID, idempotencyKey uuid.UUID,
) (ForkResult, error) {
	// Check idempotency cache first.
	if cached, ok, err := uc.Idempotency.Load(ctx, idempotencyKey); err != nil {
		return ForkResult{}, err
	} else if ok {
		return cached, nil
	}

	hash := hashToken(plainToken)
	link, err := uc.Links.FindByTokenHash(ctx, hash)
	if err != nil {
		if errors.Is(err, shareddomain.ErrTokenNotFound) {
			return ForkResult{}, ErrLinkUnavailable
		}
		return ForkResult{}, err
	}
	if !link.IsActive() {
		return ForkResult{}, ErrLinkUnavailable
	}

	// Build ForkSpec: use client-provided recipientSetID; server assigns new card IDs.
	srcCards, err := uc.Cards.FindBySet(ctx, link.SetID, link.OwnerLearnerID)
	if err != nil {
		return ForkResult{}, err
	}
	cardIDs := make([]uuid.UUID, 0, len(srcCards))
	for _, c := range srcCards {
		if !c.IsDeleted() {
			cardIDs = append(cardIDs, c.ID)
		}
	}
	spec := shareddomain.NewForkSpec(link.SetID, recipientLearnerID, cardIDs)
	spec.NewSetID = recipientSetID // honour client-provided ID (ADR-0008)

	forkedSet, forkedCards, forkedSides, err := uc.Fork.Execute(ctx, spec, link.SetID, link.OwnerLearnerID)
	if err != nil {
		return ForkResult{}, err
	}

	result := ForkResult{Set: forkedSet, Cards: forkedCards, Sides: forkedSides}
	if err := uc.Idempotency.Store(ctx, idempotencyKey, result); err != nil {
		return ForkResult{}, err
	}
	return result, nil
}
