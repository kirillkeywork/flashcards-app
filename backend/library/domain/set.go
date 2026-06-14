package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type Set struct {
	ID               uuid.UUID
	LearnerID        uuid.UUID
	Name             string
	Version          int64
	ServerReceivedAt time.Time
	DeletedAt        *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func NewSet(id, learnerID uuid.UUID, name string) (Set, error) {
	if strings.TrimSpace(name) == "" {
		return Set{}, ErrSetNameBlank
	}
	now := NowUTC()
	return Set{
		ID:               id,
		LearnerID:        learnerID,
		Name:             name,
		Version:          0,
		ServerReceivedAt: now,
		CreatedAt:        now,
		UpdatedAt:        now,
	}, nil
}
