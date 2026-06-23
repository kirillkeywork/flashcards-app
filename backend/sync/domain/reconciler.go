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
//   - primary comparator: server_received_at (latest received wins)
//   - secondary tie-break: version (higher wins; deterministic for equal timestamps)
//   - tombstone-wins: a delete that is newer than an edit always wins (ADR-0010)
//   - idempotency: AlreadyProcessed flag short-circuits to SkipDuplicate
//   - conflict: a concurrent edit (incoming built on a base at or behind the
//     current server version) that wins LWW also yields a recoverable conflict
//     copy of the losing (current) whole-Card version (AC-07).
//
// Concurrency is detected by version divergence, NOT wall-clock equality: in a
// clean sequential edit the client bases its change on the current version, so
// incoming.Version == current.Version+1. When two devices edit the same Card
// offline they both branch from the same base, so the second one to arrive
// carries a Version that has not advanced past current — that is the conflict.
func Reconcile(incoming Mutation, current *CardState) ReconcileResult {
	if incoming.AlreadyProcessed {
		return ReconcileResult{Kind: ReconcileSkipDuplicate}
	}

	if current.IsDeleted && !incomingIsNewer(incoming, current) {
		return ReconcileResult{Kind: ReconcileSkipTombstoneWins}
	}

	concurrent := incoming.Version <= current.Version
	if concurrent && incomingIsNewer(incoming, current) {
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
