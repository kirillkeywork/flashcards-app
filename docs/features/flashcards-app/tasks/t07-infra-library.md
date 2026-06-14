---
id: T07
title: "Backend infra — library repos (sets + cards + sides + review_marks)"
layer: "infra"
deps: ["T01", "T03"]
acs: ["AC-01", "AC-03", "AC-05", "AC-08", "AC-14", "AC-15"]
files_hint:
  - "backend/library/infra/"
owner: "Backend Lead"
estimate: "M"
status: "todo"
---

# T07 — Backend infra — library repos (sets + cards + sides + review_marks)

## Why

Derives from [sad.md §5](../sad.md) (library module, infra layer) and [data-model.md](../data-model.md)
(`sets`, `cards`, `sides`, `review_marks` tables). Provides the repository interfaces the sync/push
processor (T10), sync/pull use-case (T11), and sharing fork (T08) all depend on.

## What

Create `backend/library/infra/`:

- `set_repo.go` — `SetRepository`:
  - `Upsert(ctx, set) error` — INSERT … ON CONFLICT (id) DO UPDATE (LWW write path)
  - `Tombstone(ctx, setID, learnerID, version, serverReceivedAt) error` — sets `deleted_at`
  - `FindByLearner(ctx, learnerID, since *time.Time) ([]Set, error)` — includes tombstones; `since`
    filters by `updated_at` for incremental delta (sync/pull, AC-08)
  - `FindByID(ctx, id, learnerID) (Set, error)` — ownership check (AC-14)
- `card_repo.go` — `CardRepository`:
  - `Upsert(ctx, card) error`
  - `Tombstone(ctx, cardID, learnerID, version, serverReceivedAt) error`
  - `FindBySet(ctx, setID, learnerID) ([]Card, error)` — uses `idx_cards_set_id`
  - `FindByLearner(ctx, learnerID, since *time.Time) ([]Card, error)` — uses `idx_cards_learner_id`
  - `FindByID(ctx, id, learnerID) (Card, error)` — ownership check
- `side_repo.go` — `SideRepository`:
  - `UpsertBatch(ctx, sides []Side) error` — replaces sides for a card on each card update
  - `FindByCard(ctx, cardID) ([]Side, error)` — uses `sides_card_id_position_uq` index
  - `FindByLearner(ctx, learnerID, since *time.Time) ([]Side, error)` — joins through cards
- `review_mark_repo.go` — `ReviewMarkRepository`:
  - `Append(ctx, mark) error` — INSERT only (append-only per data-model.md)
  - `FindLatestByLearnerCard(ctx, learnerID, cardID) (ReviewMark, error)`

## Definition of Done

- [ ] SQL round-trip: `Upsert` Set → `FindByLearner` returns it; `Tombstone` → `FindByLearner` includes tombstone with non-nil `deleted_at`
- [ ] SQL round-trip: `FindByID` with wrong `learnerID` returns `ErrSetNotFound` (existence hidden, AC-14)
- [ ] `FindByLearner` with `since` returns only records updated after checkpoint (AC-08 incremental delta)
- [ ] `SideRepository.UpsertBatch` enforces at most one side per position (UNIQUE constraint)
- [ ] `ReviewMarkRepository.Append` is idempotent on PK collision (skips duplicate)
- [ ] Tests use test-fixture helpers from data-model.md; lint + vet clean

## Notes

Blocked by T01 (schema) and T03 (domain types). The `Upsert` path is the LWW write; the actual
LWW decision (who wins) is made in the domain layer (T04) — infra only writes what domain says to write.
