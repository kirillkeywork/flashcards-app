package app

import (
	"context"
	"errors"

	libdomain "github.com/flashcards-app/backend/library/domain"
	shareddomain "github.com/flashcards-app/backend/sharing/domain"
	"github.com/google/uuid"
)

type CreateShareLinkUseCase struct {
	Sets  SetReader
	Links ShareLinkStore
}

type ShareLinkCreated struct {
	LinkID     uuid.UUID
	PlainToken string // return once, never stored
}

func (uc *CreateShareLinkUseCase) Execute(ctx context.Context, ownerLearnerID, setID uuid.UUID) (ShareLinkCreated, error) {
	if _, err := uc.Sets.FindByID(ctx, setID, ownerLearnerID); err != nil {
		if errors.Is(err, libdomain.ErrSetNotFound) {
			return ShareLinkCreated{}, ErrSetNotOwned
		}
		return ShareLinkCreated{}, err
	}

	plain, hash, err := shareddomain.GenerateCapabilityToken()
	if err != nil {
		return ShareLinkCreated{}, err
	}

	link := shareddomain.ShareLink{
		ID:             uuid.New(),
		SetID:          setID,
		OwnerLearnerID: ownerLearnerID,
		TokenHash:      hash,
		Status:         "active",
	}
	if err := uc.Links.Create(ctx, link); err != nil {
		return ShareLinkCreated{}, err
	}
	return ShareLinkCreated{LinkID: link.ID, PlainToken: plain}, nil
}
