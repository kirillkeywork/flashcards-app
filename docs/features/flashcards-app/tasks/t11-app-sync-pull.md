---
id: T11
title: "Backend app — sync/pull snapshot + incremental delta use-case"
layer: "app"
deps: ["T07", "T08", "T09"]
acs: ["AC-08", "AC-08b"]
files_hint:
  - "backend/sync/app/"
owner: "Backend Lead"
estimate: "S"
status: "todo"
---

# T11 — Backend app — sync/pull snapshot + incremental delta use-case

## Why

Derives from [sad.md §6 "Initial sync on a second device" flow](../sad.md), [openapi.yaml `/api/v1/sync/pull`](../contracts/openapi.yaml),
and [spec §5 AC-08 / AC-08b](../spec.md). The sync/pull use-case is the read counterpart to push:
it returns either a full library snapshot (new device initial sync, AC-08) or an incremental delta
(`since` checkpoint, incremental sync). Tombstoned records are always included so receiving devices
remove stale local copies (AC-08b).

## What

Add to `backend/sync/app/`:

- `pull_use_case.go` — `PullUseCase.Execute(ctx, learnerID UUID, since *time.Time) (PullResult, error)`:
  - `SetRepository.FindByLearner(ctx, learnerID, since)` — includes tombstones regardless of `since`
  - `CardRepository.FindByLearner(ctx, learnerID, since)` — includes tombstones
  - `SideRepository.FindByLearner(ctx, learnerID, since)` — sides of live cards only (sides have no tombstone)
  - `ConflictCopyRepository.FindByLearner(ctx, learnerID)` — pending unacknowledged conflict notices
  - Assemble `PullResult{Sets, Cards, Sides, ConflictCopies, SyncedAt: now()}`.
  - `SyncedAt` is the server timestamp the client stores as its next `since` checkpoint.

## Definition of Done

- [ ] Full snapshot (no `since`): returns all Sets, Cards, Sides, and pending ConflictCopies for the learner (AC-08)
- [ ] Tombstoned Set included in full snapshot with non-nil `deleted_at` (AC-08b)
- [ ] Incremental delta (`since = T`): returns only records with `updated_at > T`; tombstones that occurred after `T` are included
- [ ] Learner with no data returns empty slices, not an error
- [ ] `SyncedAt` is monotonically increasing across calls
- [ ] lint + vet clean

## Notes

Short task. Shares `backend/sync/app/` with T10 — coordinate with T10 owner to avoid file conflicts.
Blocked by T07, T08, T09 (same as T10).
