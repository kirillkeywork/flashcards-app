---
id: T08
title: "Backend infra — sync + sharing repos (processed_mutations, conflict_copies, share_links) + deep-copy fork"
layer: "infra"
deps: ["T01", "T04", "T05", "T06", "T07"]
acs: ["AC-07", "AC-08b", "AC-09", "AC-11b"]
files_hint:
  - "backend/sync/infra/"
  - "backend/sharing/infra/"
owner: "Backend Lead"
estimate: "M"
status: "todo"
---

# T08 — Backend infra — sync + sharing repos (processed_mutations, conflict_copies, share_links) + deep-copy fork

## Why

Derives from [sad.md §5](../sad.md) (sync + sharing modules, infra layer), [data-model.md](../data-model.md)
(`processed_mutations`, `conflict_copies`, `share_links` tables), [ADR-0003](../adr/0003-in-house-offline-first-sync-engine.md),
[ADR-0009](../adr/0009-unguessable-capability-tokens-for-share-links.md), and [ADR-0010](../adr/0010-soft-delete-tombstones-for-sync.md).
Provides idempotency-key storage (mutation replay protection), conflict-copy persistence + purge,
share-link CRUD, and the transactional deep-copy fork used by accept-shared-set (AC-09).

## What

**`backend/sync/infra/`:**

- `processed_mutation_repo.go` — `ProcessedMutationRepository`:
  - `HasBeenProcessed(ctx, id UUID) (bool, error)` — PK lookup on `processed_mutations.id`
  - `MarkProcessed(ctx, id UUID, learnerID UUID) error` — INSERT (conflict = already processed)
- `conflict_copy_repo.go` — `ConflictCopyRepository`:
  - `Create(ctx, copy) error`
  - `FindByCard(ctx, cardID) ([]ConflictCopy, error)` — uses `idx_conflict_copies_card_id`
  - `FindByLearner(ctx, learnerID) ([]ConflictCopy, error)` — uses `idx_conflict_copies_learner_id`
  - `DeleteAcknowledged(ctx, ids []UUID) error` — learner-acknowledged, removes from pull response
  - `DeleteExpired(ctx, before time.Time) (int64, error)` — uses `idx_conflict_copies_purge_after` (called by cleanup job in T14)

**`backend/sharing/infra/`:**

- `share_link_repo.go` — `ShareLinkRepository`:
  - `Create(ctx, link) error` — stores `token_hash` only (plain token never stored, ADR-0009)
  - `FindByTokenHash(ctx, hash) (ShareLink, error)` — uses `share_links_token_hash_uq`
  - `FindBySet(ctx, setID, ownerLearnerID) ([]ShareLink, error)` — uses `idx_share_links_set_id`
  - `Revoke(ctx, id, ownerLearnerID) error` — sets `status = 'revoked'`, `revoked_at`; returns `ErrAlreadyRevoked` or `ErrShareLinkNotFound`
- `fork_repo.go` — `ForkRepository.Execute(ctx, spec ForkSpec, recipientLearnerID UUID) (Set, []Card, []Side, error)`:
  Transactional deep-copy — inserts Set + Cards + Sides with server-generated IDs into recipient's
  account. Uses a single transaction; rolls back on any failure. Returns the forked data for the
  client to hydrate its local store (openapi.yaml `AcceptShareResponse`).

## Definition of Done

- [ ] SQL round-trip: `MarkProcessed` → `HasBeenProcessed` returns true; second `MarkProcessed` is a no-op
- [ ] SQL round-trip: `Create` conflict copy → `FindByLearner` returns it; `DeleteExpired` removes it
- [ ] SQL round-trip: `Create` share link with token hash → `FindByTokenHash` returns it; `Revoke` → `status = 'revoked'`; second `Revoke` returns `ErrAlreadyRevoked`
- [ ] SQL round-trip: `ForkRepository.Execute` inserts Set + correct Card + Side count under recipient; source rows untouched
- [ ] lint + vet clean

## Notes

Blocked by T01, T04, T05, T06 (needs learner FK), T07 (needs set/card FK for share_links and fork).
The `ForkRepository.Execute` is the most complex write in the system — must be wrapped in a transaction.
