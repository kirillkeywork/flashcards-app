package domain

import "github.com/google/uuid"

// ForkSpec describes the deep-copy instruction for copy-on-accept:
// source Set + all Cards → new IDs for the Recipient's copy.
// Actual DB writes happen in T08 (infra layer).
type ForkSpec struct {
	SourceSetID     uuid.UUID
	RecipientID     uuid.UUID
	NewSetID        uuid.UUID
	CardIDMap       map[uuid.UUID]uuid.UUID // source card ID → new card ID
}

// NewForkSpec assigns new server-generated UUIDs for the forked Set and Cards.
func NewForkSpec(sourceSetID, recipientID uuid.UUID, cardIDs []uuid.UUID) ForkSpec {
	cardMap := make(map[uuid.UUID]uuid.UUID, len(cardIDs))
	for _, id := range cardIDs {
		cardMap[id] = uuid.New()
	}
	return ForkSpec{
		SourceSetID: sourceSetID,
		RecipientID: recipientID,
		NewSetID:    uuid.New(),
		CardIDMap:   cardMap,
	}
}
