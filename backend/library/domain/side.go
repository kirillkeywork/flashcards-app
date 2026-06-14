package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type Side struct {
	ID        uuid.UUID
	CardID    uuid.UUID
	Position  int // 1 = front, 2 = back
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ValidateSides returns ErrAllSidesBlank if every side's content is blank after trimming.
func ValidateSides(sides []Side) error {
	for _, s := range sides {
		if strings.TrimSpace(s.Content) != "" {
			return nil
		}
	}
	return ErrAllSidesBlank
}
