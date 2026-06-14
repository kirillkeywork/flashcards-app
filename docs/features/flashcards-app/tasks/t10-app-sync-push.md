---
id: T10
title: "Backend app — sync/push processor (7 mutation types + LWW + idempotency + tombstone-wins)"
layer: "app"
deps: ["T07", "T08", "T09"]
acs: ["AC-01", "AC-02", "AC-03", "AC-04", "AC-07", "AC-08b", "AC-14", "AC-15"]
files_hint:
  - "backend/sync/app/"
owner: "Backend Lead"
estimate: "L"
status: "todo"
---

# T10 — Backend app — sync/push processor (7 mutation types + LWW + idempotency + tombstone-wins)

## Why

Derives from [sad.md §6 runtime flows](../sad.md), [ADR-0003](../adr/0003-in-house-offline-first-sync-engine.md),
[ADR-0004](../adr/0004-record-level-last-writer-wins-conflict-resolution.md), [ADR-0010](../adr/0010-soft-delete-tombstones-for-sync.md),
and [spec §5 AC-01–AC-04, AC-07, AC-08b, AC-14, AC-15](../spec.md). The sync/push processor is the
heart of the offline-first engine: it applies each incoming mutation with LWW arbitration, guards
against duplicate replay, enforces domain invariants, and hides cross-account entities.

## What

Create `backend/sync/app/`:

- `push_processor.go` — `PushProcessor.Process(ctx, learnerID UUID, mutations []Mutation, acknowledgedConflictIDs []UUID) ([]MutationResult, []ConflictCopy, error)`:

  For each mutation in order:
  1. `ProcessedMutationRepository.HasBeenProcessed` → if true, emit `skipped_duplicate`
  2. Domain invariant check (T03): blank-name → `rejected_validation`; blank-sides → `rejected_validation`
  3. Ownership check: entity's `learner_id` must match the authenticated `learnerID` → `rejected_not_owned` (AC-14, existence hidden)
  4. Call `Reconciler.Reconcile` (T04 domain) against current DB state:
     - `Apply` → write via Set/Card/Side repos (T07)
     - `SkipTombstoneWins` → emit `skipped_tombstone_wins` (AC-08b)
     - `ConflictApply` → write winner, persist conflict copy via T08, emit `applied` + conflict copy in response
     - `SkipDuplicate` (handled at step 1)
  5. `ProcessedMutationRepository.MarkProcessed`
  6. `ConflictCopyRepository.DeleteAcknowledged(acknowledgedConflictIDs)`

  Mutation types to handle: `set.create`, `set.update`, `set.delete`, `card.create`, `card.update`,
  `card.delete`, `review_mark.create` (openapi.yaml Mutation schema).

## Definition of Done

- [ ] `set.create` applied; second push with same mutation ID → `skipped_duplicate`
- [ ] `card.create` with all-blank sides → `rejected_validation` with `ErrAllSidesBlank`
- [ ] `set.create` with blank name → `rejected_validation` with `ErrSetNameBlank`
- [ ] `card.update` when a tombstone is newer → `skipped_tombstone_wins` (AC-08b)
- [ ] Concurrent-edit scenario → `applied` + one `ConflictCopy` in response (AC-07)
- [ ] Mutation targeting another learner's card → `rejected_not_owned`; no entity existence revealed (AC-14)
- [ ] `card.delete` tombstones the card; incremental sync/pull includes the tombstone
- [ ] lint + vet clean

## Notes

Estimate L — most code paths of the sync engine converge here. Blocked by T07 (library infra),
T08 (processed_mutations + conflict_copies), T09 (accounts app — needed for guest-import call-path).
