//go:build integration

package infra

import (
	"time"

	"github.com/flashcards-app/backend/sync/domain"
	"github.com/google/uuid"
)

// NewConflictCopyForTest builds a ConflictCopy with purge_after already in the past.
func NewConflictCopyForTest(cardID, learnerID uuid.UUID, purgeAfter time.Time) domain.ConflictCopy {
	return domain.ConflictCopy{
		ID:          uuid.New(),
		CardID:      cardID,
		LearnerID:   learnerID,
		CardVersion: 1,
		Snapshot:    domain.ConflictSnapshot{ID: cardID},
		PurgeAfter:  purgeAfter,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}
