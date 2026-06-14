---
id: T17
title: "Mobile app — create/edit/delete use-cases, review session, sync-queue dispatcher, conflict notification, guest-import"
layer: "app"
deps: ["T15", "T16"]
acs: ["AC-01", "AC-02", "AC-03", "AC-04", "AC-05", "AC-06", "AC-06b", "AC-07", "AC-08", "AC-08b", "AC-12", "AC-13", "AC-13b", "AC-14", "AC-15"]
files_hint:
  - "mobile/app/"
owner: "Mobile Lead"
estimate: "L"
status: "todo"
---

# T17 — Mobile app — create/edit/delete use-cases, review session, sync-queue dispatcher, conflict notification, guest-import

## Why

Derives from [sad.md §5 mobile app layer](../sad.md): "use cases; offline mutation queue; review
session". This is the core use-case tier on the device — it orchestrates every learner action,
guards the Guest boundary, manages the offline mutation queue and sync lifecycle, and handles
conflict notifications. All UI screens (T18, T19) depend on this layer.

## What

Create `mobile/app/`:

**Library use-cases:**
- `CreateSetUseCase` — validates name (domain), saves to local store, enqueues `set.create` mutation.
- `UpdateSetUseCase` — validates name, upserts locally, enqueues `set.update`.
- `DeleteSetUseCase` — tombstones locally (`deletedAt = now()`), enqueues `set.delete` after explicit confirmation (AC-15).
- `CreateCardUseCase` — validates sides (domain), saves Card + Sides locally, enqueues `card.create` (AC-01, AC-02).
- `UpdateCardUseCase` — validates sides, upserts, enqueues `card.update`.
- `DeleteCardUseCase` — tombstones locally, enqueues `card.delete`.

**Review session:**
- `ReviewSessionUseCase` — loads Cards + Sides for a Set. Returns empty-set indicator if no cards (AC-06).
  Exposes `currentCard`, `flip()` (only available if card has a back Side — AC-06b), `mark(known:)` →
  appends `ReviewMark` locally + enqueues `review_mark.create`.

**Sync dispatcher:**
- `SyncDispatcher` — background actor: on network restore, calls `MutationQueueRepo.dequeuePending` →
  `SyncAPIClient.push(mutations:)` → marks mutations synced/failed. On success calls `PullUseCase`
  for incremental delta. Retry with exponential backoff (sad §6 "retry 3 times with exponential
  backoff on network failure during push").
- `PullApplyUseCase` — applies a `SyncPullResponse` to the local store: upsert live records,
  write tombstones (triggers local removal on UI — AC-08b), store new `synced_at` checkpoint.

**Guest guard:**
- `GuestGuard` — checks whether the current session has a learner account. Sync and share actions
  check this guard; if Guest → surface a "register to sync/share" prompt (AC-13). Keeps local data
  intact on device (never deletes Guest-local data).

**Guest-import:**
- `GuestImportUseCase` — after registration: reads all pending local mutations → `SyncAPIClient.push`
  under the new learner token → marks all as synced. Local store transitions to learner-owned state.
  Data is preserved; no local items are deleted (AC-13b).

**Conflict notification:**
- `ConflictNotificationService` — on each `SyncPullResponse`, reads `conflict_copies` → emits
  notifications to the UI with a restore-action payload. `acknowledgeConflict(id:)` queues the ID in
  the next `push` call's `acknowledged_conflict_ids` (AC-07).

## Definition of Done

- [ ] Offline test suite in CI: `CreateSet` + `CreateCard` + `ReviewSession.flip` all succeed with network stub returning errors (100% offline capability, spec §6 NFR)
- [ ] `ReviewSession` returns empty-set indicator for a Set with no cards (AC-06)
- [ ] `ReviewSession.flip()` is unavailable on a single-sided card (AC-06b)
- [ ] `SyncDispatcher` drains the mutation queue on reconnect; retries 3 times with exponential backoff before marking failed
- [ ] `GuestGuard` blocks sync and share; local data untouched (AC-13)
- [ ] `GuestImportUseCase` integration test: local set migrated to learner account, visible on second device after pull (AC-13b)
- [ ] `ConflictNotificationService` surfaces conflict notice after a conflicted push response (AC-07)
- [ ] lint clean

## Notes

Estimate L — widest scope task in the mobile surface. Blocked by T15, T16. T18 and T19 can start
in parallel once T17 is done (they depend only on this layer's interfaces, not each other).
