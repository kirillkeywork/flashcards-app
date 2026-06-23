package domain

import (
	"time"

	"github.com/google/uuid"
)

type ShareLink struct {
	ID             uuid.UUID
	SetID          uuid.UUID
	OwnerLearnerID uuid.UUID
	TokenHash      string
	Status         string // "active" | "revoked"
	RevokedAt      *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (s *ShareLink) IsActive() bool {
	return s.Status == "active"
}

// Revoke transitions status to "revoked". Returns ErrAlreadyRevoked if already revoked.
func (s *ShareLink) Revoke() error {
	if s.Status == "revoked" {
		return ErrAlreadyRevoked
	}
	now := time.Now().UTC()
	s.Status = "revoked"
	s.RevokedAt = &now
	s.UpdatedAt = now
	return nil
}
