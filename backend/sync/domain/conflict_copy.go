package domain

import (
	"time"

	"github.com/google/uuid"
)

// ConflictSnapshot mirrors the conflict_copies.snapshot JSONB shape from data-model.md.
type ConflictSnapshot struct {
	ID       uuid.UUID        `json:"id"`
	SetID    uuid.UUID        `json:"set_id"`
	Position int              `json:"position"`
	Sides    []SideSnapshot   `json:"sides"`
}

type SideSnapshot struct {
	ID       uuid.UUID `json:"id"`
	Position int       `json:"position"`
	Content  string    `json:"content"`
}

type ConflictCopy struct {
	ID          uuid.UUID
	CardID      uuid.UUID
	LearnerID   uuid.UUID
	CardVersion int64
	Snapshot    ConflictSnapshot
	PurgeAfter  time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewConflictCopy(cardID, learnerID uuid.UUID, losingVersion int64, snapshot ConflictSnapshot, purgeAfter time.Time) ConflictCopy {
	now := time.Now().UTC()
	return ConflictCopy{
		ID:          uuid.New(),
		CardID:      cardID,
		LearnerID:   learnerID,
		CardVersion: losingVersion,
		Snapshot:    snapshot,
		PurgeAfter:  purgeAfter,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}
