---
id: T03
title: "Backend library domain — Set, Card, Side, ReviewMark entities + blank invariants"
layer: "domain"
deps: []
acs: ["AC-01", "AC-02", "AC-03", "AC-04", "AC-05", "AC-06b", "AC-14", "AC-15"]
files_hint:
  - "backend/library/domain/"
owner: "Backend Lead"
estimate: "S"
status: "todo"
---

# T03 — Backend library domain — Set, Card, Side, ReviewMark entities + blank invariants

## Why

Derives from [sad.md §5](../sad.md) (library module, domain layer) and [data-model.md](../data-model.md).
The library domain defines the core study entities and enforces the two domain invariants from
[spec §5](../spec.md): a Set must have a non-blank name (AC-04) and a Card must have at least one
non-blank Side (AC-02). These invariants are checked by the sync/push processor (T10) before any
mutation is persisted.

## What

Create `backend/library/domain/`:

- `set.go` — Set entity: `id (UUID)`, `learnerID`, `name (string)`, `version (int64)`,
  `serverReceivedAt`, `deletedAt *time.Time`, `createdAt`, `updatedAt`.
  Factory `NewSet(id, learnerID, name)` returns `ErrSetNameBlank` if `strings.TrimSpace(name) == ""`.
- `card.go` — Card entity: `id`, `setID`, `learnerID`, `position (int)`, `version (int64)`,
  `serverReceivedAt`, `deletedAt *time.Time`. `IsDeleted() bool`.
- `side.go` — Side entity: `id`, `cardID`, `position (1|2)`, `content (string)`.
  `ValidateSides(sides []Side) error` — returns `ErrAllSidesBlank` if every side's content is blank
  after trimming (AC-02). Enforces at most 2 sides (positions 1 and 2, per data-model.md UNIQUE constraint).
- `review_mark.go` — ReviewMark entity: `id`, `learnerID`, `cardID`, `known (bool)`, `createdAt`.
- `errors.go` — `ErrSetNameBlank`, `ErrAllSidesBlank`, `ErrSetNotFound`, `ErrCardNotFound`,
  `ErrNotOwned` (used for AC-14 existence-hiding).

## Definition of Done

- [ ] `NewSet` returns `ErrSetNameBlank` for blank and whitespace-only names (AC-04)
- [ ] `ValidateSides` returns `ErrAllSidesBlank` when all sides have blank content (AC-02)
- [ ] `ValidateSides` accepts a single non-blank side (single-sided card, AC-06b)
- [ ] `Card.IsDeleted()` returns true iff `deletedAt` non-nil
- [ ] Unit tests cover all invariant branches; lint + vet clean

## Notes

Pure domain. Parallel-start with T02, T04, T05, T15.
