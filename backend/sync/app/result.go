package app

import "github.com/google/uuid"

// MutationStatus describes the per-mutation outcome returned by PushUseCase.
type MutationStatus string

const (
	StatusApplied              MutationStatus = "applied"
	StatusSkippedDuplicate     MutationStatus = "skipped_duplicate"
	StatusSkippedTombstoneWins MutationStatus = "skipped_tombstone_wins"
	StatusRejectedNotOwned     MutationStatus = "rejected_not_owned"
	StatusRejectedValidation   MutationStatus = "rejected_validation"
)

// MutationResult is the outcome of one mutation in a push batch.
type MutationResult struct {
	MutationID     uuid.UUID
	Status         MutationStatus
	ValidationCode string     // non-empty when Status == StatusRejectedValidation
	ConflictCopyID *uuid.UUID // non-nil when a conflict copy was created
}
