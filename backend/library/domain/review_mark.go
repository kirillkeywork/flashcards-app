package domain

import (
	"time"

	"github.com/google/uuid"
)

type ReviewMark struct {
	ID        uuid.UUID
	LearnerID uuid.UUID
	CardID    uuid.UUID
	Known     bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
