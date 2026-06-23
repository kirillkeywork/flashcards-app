package app

import "github.com/google/uuid"

// SetPayload carries the fields for set.create and set.update mutations.
type SetPayload struct {
	Name string
}

// CardPayload carries the fields for card.create and card.update mutations.
type CardPayload struct {
	SetID    uuid.UUID
	Position int
	Sides    []SidePayload
}

// SidePayload is one side within a CardPayload.
type SidePayload struct {
	ID       uuid.UUID
	Position int
	Content  string
}

// ReviewMarkPayload carries the fields for review_mark.create mutations.
type ReviewMarkPayload struct {
	Known bool
}
