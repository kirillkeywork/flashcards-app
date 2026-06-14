package domain

import (
	"time"

	"github.com/google/uuid"
)

type Card struct {
	ID               uuid.UUID
	SetID            uuid.UUID
	LearnerID        uuid.UUID
	Position         int
	Version          int64
	ServerReceivedAt time.Time
	DeletedAt        *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (c Card) IsDeleted() bool {
	return c.DeletedAt != nil
}
