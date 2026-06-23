package app

import (
	"context"
	"errors"
	"strings"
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

	// Now supplies the server-received timestamp; defaults to time.Now().UTC().
	// Injectable so conflict-resolution across separate push batches is testable.
	Now func() time.Time
}

func (uc *PushUseCase) now() time.Time {
	if uc.Now != nil {
		return uc.Now()
	}
	return time.Now().UTC()
}

// Execute processes each mutation in order and returns a per-mutation result.
// Only infrastructure errors (DB failures) cause the whole batch to abort.
// Business-rule rejections (not-owned, validation) are captured per-mutation.
func (uc *PushUseCase) Execute(ctx context.Context, learnerID uuid.UUID, mutations []syncdomain.Mutation) ([]MutationResult, error) {
	serverAt := uc.now()
	results := make([]MutationResult, len(mutations))

	for i := range mutations {
		m := &mutations[i]
		m.ServerReceivedAt = serverAt

		already, err := uc.Processed.HasBeenProcessed(ctx, m.ID)
		if err != nil {
			return nil, err
		}
		m.AlreadyProcessed = already
		if already {
			results[i] = MutationResult{MutationID: m.ID, Status: StatusSkippedDuplicate}
			continue
		}

		var ccID *uuid.UUID
		var applyErr error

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
			ccID, applyErr = uc.applyCardUpdate(ctx, learnerID, *m)
		case syncdomain.MutationTypeCardDelete:
			applyErr = uc.applyCardDelete(ctx, learnerID, *m)
		case syncdomain.MutationTypeReviewMarkCreate:
			applyErr = uc.applyReviewMark(ctx, learnerID, *m)
		}

		if applyErr != nil {
			r, isBusinessErr := mapBusinessError(m.ID, applyErr)
			if isBusinessErr {
				results[i] = r
				continue
			}
			return nil, applyErr // infrastructure error — abort
		}

		if err := uc.Processed.MarkProcessed(ctx, m.ID, learnerID); err != nil {
			return nil, err
		}
		results[i] = MutationResult{MutationID: m.ID, Status: StatusApplied, ConflictCopyID: ccID}
	}

	return results, nil
}

// mapBusinessError converts known domain/app errors to a MutationResult.
// Returns (result, true) for known business errors, (zero, false) for infra errors.
func mapBusinessError(id uuid.UUID, err error) (MutationResult, bool) {
	if errors.Is(err, ErrNotOwned) {
		return MutationResult{MutationID: id, Status: StatusRejectedNotOwned}, true
	}
	if errors.Is(err, libdomain.ErrSetNameBlank) {
		return MutationResult{MutationID: id, Status: StatusRejectedValidation, ValidationCode: "set.name_blank"}, true
	}
	if errors.Is(err, libdomain.ErrAllSidesBlank) {
		return MutationResult{MutationID: id, Status: StatusRejectedValidation, ValidationCode: "card.all_sides_blank"}, true
	}
	if errors.Is(err, syncdomain.ErrTombstoneWins) {
		return MutationResult{MutationID: id, Status: StatusSkippedTombstoneWins}, true
	}
	return MutationResult{}, false
}

func (uc *PushUseCase) applySetCreate(ctx context.Context, learnerID uuid.UUID, m syncdomain.Mutation) error {
	// A client-generated Set id (ADR-0008) must not collide with another
	// learner's Set: reject the create as not-owned without revealing existence
	// (AC-14), so a crafted payload cannot overwrite a victim's Set.
	if existing, err := uc.Sets.FindByIDAnyLearner(ctx, m.SetID); err == nil {
		if existing.LearnerID != learnerID {
			return ErrNotOwned
		}
	} else if !errors.Is(err, libdomain.ErrSetNotFound) {
		return err
	}
	p := m.Payload.(SetPayload)
	if strings.TrimSpace(p.Name) == "" {
		return libdomain.ErrSetNameBlank
	}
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
	if strings.TrimSpace(p.Name) == "" {
		return libdomain.ErrSetNameBlank
	}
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
	libSides := toLibSides(m.CardID, p.Sides)
	if err := libdomain.ValidateSides(libSides); err != nil {
		return err
	}
	if err := uc.Cards.Upsert(ctx, libdomain.Card{
		ID: m.CardID, SetID: m.SetID, LearnerID: learnerID,
		Position: p.Position, Version: m.Version, ServerReceivedAt: m.ServerReceivedAt,
	}); err != nil {
		return err
	}
	return uc.Sides.UpsertBatch(ctx, libSides)
}

func (uc *PushUseCase) applyCardUpdate(ctx context.Context, learnerID uuid.UUID, m syncdomain.Mutation) (*uuid.UUID, error) {
	existing, err := uc.Cards.FindByID(ctx, m.CardID, learnerID)
	if err != nil {
		if errors.Is(err, libdomain.ErrCardNotFound) {
			return nil, ErrNotOwned
		}
		return nil, err
	}
	p := m.Payload.(CardPayload)
	libSides := toLibSides(m.CardID, p.Sides)
	if err := libdomain.ValidateSides(libSides); err != nil {
		return nil, err
	}

	current, err := uc.cardStateFrom(ctx, existing)
	if err != nil {
		return nil, err
	}
	result := syncdomain.Reconcile(m, &current)

	switch result.Kind {
	case syncdomain.ReconcileSkipTombstoneWins:
		return nil, syncdomain.ErrTombstoneWins
	case syncdomain.ReconcileSkipDuplicate:
		return nil, nil
	}

	if err := uc.Cards.Upsert(ctx, libdomain.Card{
		ID: m.CardID, SetID: m.SetID, LearnerID: learnerID,
		Position: p.Position, Version: m.Version, ServerReceivedAt: m.ServerReceivedAt,
	}); err != nil {
		return nil, err
	}
	if err := uc.Sides.UpsertBatch(ctx, libSides); err != nil {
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
	current, err := uc.cardStateFrom(ctx, existing)
	if err != nil {
		return err
	}
	result := syncdomain.Reconcile(m, &current)
	if result.Kind == syncdomain.ReconcileSkipTombstoneWins {
		return syncdomain.ErrTombstoneWins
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

// cardStateFrom builds a CardState for the reconciler from the current DB card,
// loading its current sides so a conflict copy snapshots the full losing
// whole-Card version rather than an empty shell (AC-07).
func (uc *PushUseCase) cardStateFrom(ctx context.Context, c libdomain.Card) (syncdomain.CardState, error) {
	sides, err := uc.Sides.FindByCard(ctx, c.ID)
	if err != nil {
		return syncdomain.CardState{}, err
	}
	snapSides := make([]syncdomain.SideSnapshot, len(sides))
	for i, s := range sides {
		snapSides[i] = syncdomain.SideSnapshot{ID: s.ID, Position: s.Position, Content: s.Content}
	}
	return syncdomain.CardState{
		ID:               c.ID,
		Version:          c.Version,
		ServerReceivedAt: c.ServerReceivedAt,
		IsDeleted:        c.IsDeleted(),
		Snapshot: syncdomain.ConflictSnapshot{
			ID:       c.ID,
			SetID:    c.SetID,
			Position: c.Position,
			Sides:    snapSides,
		},
	}, nil
}

func toLibSides(cardID uuid.UUID, sp []SidePayload) []libdomain.Side {
	sides := make([]libdomain.Side, len(sp))
	for i, s := range sp {
		sides[i] = libdomain.Side{ID: s.ID, CardID: cardID, Position: s.Position, Content: s.Content}
	}
	return sides
}
