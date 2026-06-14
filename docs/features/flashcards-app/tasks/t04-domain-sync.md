---
id: T04
title: "Backend sync domain — LWW reconciler, tombstone-wins, conflict-copy creation"
layer: "domain"
deps: []
acs: ["AC-07", "AC-08b"]
files_hint:
  - "backend/sync/domain/"
owner: "Backend Lead"
estimate: "M"
status: "todo"
---

# T04 — Backend sync domain — LWW reconciler, tombstone-wins, conflict-copy creation

## Why

Derives from [ADR-0004](../adr/0004-record-level-last-writer-wins-conflict-resolution.md),
[ADR-0010](../adr/0010-soft-delete-tombstones-for-sync.md), and [spec §5 AC-07 / AC-08b](../spec.md).
The LWW reconciler is the defining invariant of the sync engine: the version the server received
most recently wins; ties break deterministically; the losing whole-Card is preserved as a conflict
copy. Tombstone-wins ensures a delete propagated from one device is not resurrected by a stale
offline edit from another.

## What

Create `backend/sync/domain/`:

- `reconciler.go` — pure function `Reconcile(incoming Mutation, current CardState) ReconcileResult`.
  `ReconcileResult` carries one of: `Apply` (incoming wins), `SkipTombstoneWins` (existing tombstone
  is newer), `ConflictApply` (incoming wins but a concurrent edit existed → create conflict copy),
  `SkipDuplicate` (idempotency replay).
  LWW comparator: `server_received_at` primary, `version` secondary (deterministic tie-break per ADR-0004).
- `conflict_copy.go` — `NewConflictCopy(cardID, learnerID, losingVersion int64, snapshot ConflictSnapshot, purgeAfter time.Time) ConflictCopy`.
  `ConflictSnapshot` mirrors `conflict_copies.snapshot` JSONB shape from data-model.md:
  `{id, set_id, position, sides:[{id,position,content}]}`.
- `mutation.go` — `MutationType` enum (7 types from openapi.yaml) + `Mutation` value object carrying
  the discriminated payload.
- `errors.go` — `ErrDuplicateMutation`, `ErrTombstoneWins`, `ErrConflict`.

## Definition of Done

- [ ] `Reconcile` returns `Apply` when incoming `server_received_at` is newer
- [ ] `Reconcile` returns `SkipTombstoneWins` when a tombstone's `server_received_at` is newer than incoming
- [ ] `Reconcile` returns `ConflictApply` + populated `ConflictCopy` for a true concurrent-edit conflict
- [ ] Tie-break is deterministic: same result for any ordering of equal-timestamp inputs
- [ ] Unit tests cover all four `ReconcileResult` branches with table-driven cases
- [ ] lint + vet clean; no persistence imports

## Notes

The most risk-prone domain task (sad §11: "sync bugs risk data loss"). Extensive unit tests are the
primary mitigation. Pure domain — no DB imports. Parallel-start with T02, T03, T05, T15.
