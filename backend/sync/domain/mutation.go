package domain

import (
	"time"

	"github.com/google/uuid"
)

type MutationType string

const (
	MutationTypeSetCreate        MutationType = "set.create"
	MutationTypeSetUpdate        MutationType = "set.update"
	MutationTypeSetDelete        MutationType = "set.delete"
	MutationTypeCardCreate       MutationType = "card.create"
	MutationTypeCardUpdate       MutationType = "card.update"
	MutationTypeCardDelete       MutationType = "card.delete"
	MutationTypeReviewMarkCreate MutationType = "review_mark.create"
)

// Mutation is the value object representing one client-sent change.
type Mutation struct {
	ID               uuid.UUID
	Type             MutationType
	CardID           uuid.UUID
	SetID            uuid.UUID
	Version          int64
	ServerReceivedAt time.Time
	Payload          interface{} // discriminated by Type; parsed at ports layer

	// AlreadyProcessed is set by the app layer after an idempotency-key lookup.
	AlreadyProcessed bool
}

// CardState is the current server-side snapshot passed into Reconcile.
type CardState struct {
	ID               uuid.UUID
	Version          int64
	ServerReceivedAt time.Time
	IsDeleted        bool
	HasConcurrentEdit bool // true when another device edited the same card at the same time
	Snapshot         ConflictSnapshot
}
