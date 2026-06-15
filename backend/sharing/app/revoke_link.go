package app

import (
	"context"
	"errors"

	shareddomain "github.com/flashcards-app/backend/sharing/domain"
	shareinfra "github.com/flashcards-app/backend/sharing/infra"
	"github.com/google/uuid"
)

type RevokeShareLinkUseCase struct {
	Links ShareLinkStore
}

func (uc *RevokeShareLinkUseCase) Execute(ctx context.Context, ownerLearnerID, linkID uuid.UUID) error {
	err := uc.Links.Revoke(ctx, linkID, ownerLearnerID)
	if errors.Is(err, shareddomain.ErrAlreadyRevoked) {
		return ErrAlreadyRevoked
	}
	if errors.Is(err, shareinfra.ErrShareLinkNotFound) {
		return ErrLinkUnavailable
	}
	return err
}
