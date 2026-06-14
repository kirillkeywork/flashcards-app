package domain

import "time"

type ReconcileKind int

const (
	ReconcileApply             ReconcileKind = iota // incoming wins, apply it
	ReconcileSkipTombstoneWins                      // existing tombstone is newer, skip
	ReconcileConflictApply                          // incoming wins but concurrent edit → also create conflict copy
	ReconcileSkipDuplicate                          // idempotency replay, skip
)

type ReconcileResult struct {
	Kind         ReconcileKind
	ConflictCopy *ConflictCopy // populated only for ReconcileConflictApply
}

// Reconcile implements the LWW rule from ADR-0004:
//   - primary comparator: server_received_at (latest wins)
//   - secondary tie-break: version (higher wins; deterministic for equal timestamps)
//   - tombstone-wins: a delete that is newer than an edit always wins (ADR-0010)
//   - idempotency: AlreadyProcessed flag short-circuits to SkipDuplicate
func Reconcile(incoming Mutation, current *CardState) ReconcileResult {
	if incoming.AlreadyProcessed {
		return ReconcileResult{Kind: ReconcileSkipDuplicate}
	}

	if current.IsDeleted && !incomingIsNewer(incoming, current) {
		return ReconcileResult{Kind: ReconcileSkipTombstoneWins}
	}

	if current.HasConcurrentEdit && incomingIsNewer(incoming, current) {
		cc := buildConflictCopy(current)
		return ReconcileResult{Kind: ReconcileConflictApply, ConflictCopy: &cc}
	}

	return ReconcileResult{Kind: ReconcileApply}
}

// incomingIsNewer returns true if incoming should displace current.
// Primary: server_received_at; secondary: version number.
func incomingIsNewer(incoming Mutation, current *CardState) bool {
	if incoming.ServerReceivedAt.After(current.ServerReceivedAt) {
		return true
	}
	if incoming.ServerReceivedAt.Equal(current.ServerReceivedAt) {
		return incoming.Version > current.Version
	}
	return false
}

func buildConflictCopy(current *CardState) ConflictCopy {
	purgeAfter := time.Now().UTC().Add(30 * 24 * time.Hour) // 30-day recovery window
	return NewConflictCopy(current.ID, current.ID, current.Version, current.Snapshot, purgeAfter)
}
