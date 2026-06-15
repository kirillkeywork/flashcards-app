package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	shareddomain "github.com/flashcards-app/backend/sharing/domain"
)

type PreviewShareLinkUseCase struct {
	Links ShareLinkStore
	Sets  SetReader
	Cards CardReader
}

func (uc *PreviewShareLinkUseCase) Execute(ctx context.Context, plainToken string) (ShareLinkPreview, error) {
	hash := hashToken(plainToken)

	link, err := uc.Links.FindByTokenHash(ctx, hash)
	if err != nil {
		if errors.Is(err, shareddomain.ErrTokenNotFound) {
			return ShareLinkPreview{}, ErrLinkUnavailable
		}
		return ShareLinkPreview{}, err
	}
	if !link.IsActive() {
		return ShareLinkPreview{}, ErrLinkUnavailable
	}

	set, err := uc.Sets.FindByID(ctx, link.SetID, link.OwnerLearnerID)
	if err != nil {
		return ShareLinkPreview{}, err
	}

	cards, err := uc.Cards.FindBySet(ctx, link.SetID, link.OwnerLearnerID)
	if err != nil {
		return ShareLinkPreview{}, err
	}

	live := 0
	for _, c := range cards {
		if !c.IsDeleted() {
			live++
		}
	}
	return ShareLinkPreview{SetName: set.Name, CardCount: live}, nil
}

func hashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}
