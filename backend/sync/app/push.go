package app

import (
	"context"
	"errors"
	"time"

	libdomain "github.com/flashcards-app/backend/library/domain"
	syncdomain "github.com/flashcards-app/backend/sync/domain"
	"github.com/google/uuid"
)

// PushUseCase applies a batch of client mutations against the server state,
// enforcing LWW reconciliation, idempotency, tombstone-wins, and ownership (AC-14).
type PushUseCase struct {
	Sets           SetStore
	Cards          CardStore
	Sides          SideStore
	ReviewMarks    ReviewMarkStore
	Processed      ProcessedMutationStore
	ConflictCopies ConflictCopyStore
}

// Execute processes each mutation in order. It returns the IDs of any conflict
// copies created so the client can acknowledge them.
func (uc *PushUseCase) Execute(ctx context.Context, learnerID uuid.UUID, mutations []syncdomain.Mutation) ([]uuid.UUID, error) {
	serverAt := time.Now().UTC()
	var conflictIDs []uuid.UUID

	for i := range mutations {
		m := &mutations[i]
		m.ServerReceivedAt = serverAt

		already, err := uc.Processed.HasBeenProcessed(ctx, m.ID)
		if err != nil {
			return nil, err
		}
		m.AlreadyProcessed = already
		if already {
			continue
		}

		var applyErr error
		var conflictID *uuid.UUID

		switch m.Type {
		case syncdomain.MutationTypeSetCreate:
			applyErr = uc.applySetCreate(ctx, learnerID, *m)
		case syncdomain.MutationTypeSetUpdate:
			applyErr = uc.applySetUpdate(ctx, learnerID, *m)
		case syncdomain.MutationTypeSetDelete:
			applyErr = uc.applySetDelete(ctx, learnerID, *m)
		case syncdomain.MutationTypeCardCreate:
			applyErr = uc.applyCardCreate(ctx, learnerID, *m)
		case syncdomain.MutationTypeCardUpdate:
			conflictID, applyErr = uc.applyCardUpdate(ctx, learnerID, *m)
		case syncdomain.MutationTypeCardDelete:
			applyErr = uc.applyCardDelete(ctx, learnerID, *m)
		case syncdomain.MutationTypeReviewMarkCreate:
			applyErr = uc.applyReviewMark(ctx, learnerID, *m)
		}

		if applyErr != nil {
			return nil, applyErr
		}
		if conflictID != nil {
			conflictIDs = append(conflictIDs, *conflictID)
		}
		if err := uc.Processed.MarkProcessed(ctx, m.ID, learnerID); err != nil {
			return nil, err
		}
	}

	return conflictIDs, nil
}

func (uc *PushUseCase) applySetCreate(ctx context.Context, learnerID uuid.UUID, m syncdomain.Mutation) error {
	p := m.Payload.(SetPayload)
	return uc.Sets.Upsert(ctx, libdomain.Set{
		ID: m.SetID, LearnerID: learnerID, Name: p.Name,
		Version: m.Version, ServerReceivedAt: m.ServerReceivedAt,
	})
}

func (uc *PushUseCase) applySetUpdate(ctx context.Context, learnerID uuid.UUID, m syncdomain.Mutation) error {
	if _, err := uc.Sets.FindByID(ctx, m.SetID, learnerID); err != nil {
		if errors.Is(err, libdomain.ErrSetNotFound) {
			return ErrNotOwned
		}
		return err
	}
	p := m.Payload.(SetPayload)
	return uc.Sets.Upsert(ctx, libdomain.Set{
		ID: m.SetID, LearnerID: learnerID, Name: p.Name,
		Version: m.Version, ServerReceivedAt: m.ServerReceivedAt,
	})
}

func (uc *PushUseCase) applySetDelete(ctx context.Context, learnerID uuid.UUID, m syncdomain.Mutation) error {
	if _, err := uc.Sets.FindByID(ctx, m.SetID, learnerID); err != nil {
		if errors.Is(err, libdomain.ErrSetNotFound) {
			return ErrNotOwned
		}
		return err
	}
	return uc.Sets.Tombstone(ctx, m.SetID, learnerID, m.Version, m.ServerReceivedAt)
}

func (uc *PushUseCase) applyCardCreate(ctx context.Context, learnerID uuid.UUID, m syncdomain.Mutation) error {
	if _, err := uc.Sets.FindByID(ctx, m.SetID, learnerID); err != nil {
		if errors.Is(err, libdomain.ErrSetNotFound) {
			return ErrNotOwned
		}
		return err
	}
	p := m.Payload.(CardPayload)
	if err := uc.Cards.Upsert(ctx, libdomain.Card{
		ID: m.CardID, SetID: m.SetID, LearnerID: learnerID,
		Position: p.Position, Version: m.Version, ServerReceivedAt: m.ServerReceivedAt,
	}); err != nil {
		return err
	}
	return uc.Sides.UpsertBatch(ctx, toLibSides(m.CardID, p.Sides))
}

func (uc *PushUseCase) applyCardUpdate(ctx context.Context, learnerID uuid.UUID, m syncdomain.Mutation) (*uuid.UUID, error) {
	existing, err := uc.Cards.FindByID(ctx, m.CardID, learnerID)
	if err != nil {
		if errors.Is(err, libdomain.ErrCardNotFound) {
			return nil, ErrNotOwned
		}
		return nil, err
	}
	current := cardStateFrom(existing, m.ServerReceivedAt)
	result := syncdomain.Reconcile(m, &current)

	switch result.Kind {
	case syncdomain.ReconcileSkipTombstoneWins, syncdomain.ReconcileSkipDuplicate:
		return nil, nil
	}

	p := m.Payload.(CardPayload)
	if err := uc.Cards.Upsert(ctx, libdomain.Card{
		ID: m.CardID, SetID: m.SetID, LearnerID: learnerID,
		Position: p.Position, Version: m.Version, ServerReceivedAt: m.ServerReceivedAt,
	}); err != nil {
		return nil, err
	}
	if err := uc.Sides.UpsertBatch(ctx, toLibSides(m.CardID, p.Sides)); err != nil {
		return nil, err
	}

	if result.Kind == syncdomain.ReconcileConflictApply && result.ConflictCopy != nil {
		cc := *result.ConflictCopy
		cc.LearnerID = learnerID
		if err := uc.ConflictCopies.Create(ctx, cc); err != nil {
			return nil, err
		}
		id := cc.ID
		return &id, nil
	}
	return nil, nil
}

func (uc *PushUseCase) applyCardDelete(ctx context.Context, learnerID uuid.UUID, m syncdomain.Mutation) error {
	existing, err := uc.Cards.FindByID(ctx, m.CardID, learnerID)
	if err != nil {
		if errors.Is(err, libdomain.ErrCardNotFound) {
			return ErrNotOwned
		}
		return err
	}
	current := cardStateFrom(existing, m.ServerReceivedAt)
	result := syncdomain.Reconcile(m, &current)
	if result.Kind == syncdomain.ReconcileSkipTombstoneWins {
		return nil
	}
	return uc.Cards.Tombstone(ctx, m.CardID, learnerID, m.Version, m.ServerReceivedAt)
}

func (uc *PushUseCase) applyReviewMark(ctx context.Context, learnerID uuid.UUID, m syncdomain.Mutation) error {
	if _, err := uc.Cards.FindByID(ctx, m.CardID, learnerID); err != nil {
		if errors.Is(err, libdomain.ErrCardNotFound) {
			return ErrNotOwned
		}
		return err
	}
	p := m.Payload.(ReviewMarkPayload)
	return uc.ReviewMarks.Append(ctx, libdomain.ReviewMark{
		ID: m.ID, LearnerID: learnerID, CardID: m.CardID, Known: p.Known,
	})
}

// cardStateFrom builds a CardState for the reconciler from the current DB card.
// HasConcurrentEdit is true when the stored server_received_at equals the batch
// timestamp — meaning a prior mutation in this same push batch (or a simultaneous
// push from another device) already touched this card.
func cardStateFrom(c libdomain.Card, serverAt time.Time) syncdomain.CardState {
	return syncdomain.CardState{
		ID:                c.ID,
		Version:           c.Version,
		ServerReceivedAt:  c.ServerReceivedAt,
		IsDeleted:         c.IsDeleted(),
		HasConcurrentEdit: !c.ServerReceivedAt.IsZero() && c.ServerReceivedAt.Equal(serverAt),
	}
}

func toLibSides(cardID uuid.UUID, sp []SidePayload) []libdomain.Side {
	sides := make([]libdomain.Side, len(sp))
	for i, s := range sp {
		sides[i] = libdomain.Side{ID: s.ID, CardID: cardID, Position: s.Position, Content: s.Content}
	}
	return sides
}
