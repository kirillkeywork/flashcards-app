---
id: T15
title: "Mobile domain — Card/Set/Side/ReviewMark entities + invariants + mutation-queue item model"
layer: "domain"
deps: []
acs: ["AC-01", "AC-02", "AC-03", "AC-04", "AC-06b"]
files_hint:
  - "mobile/domain/"
owner: "Mobile Lead"
estimate: "S"
status: "todo"
---

# T15 — Mobile domain — Card/Set/Side/ReviewMark entities + invariants + mutation-queue item model

## Why

Derives from [sad.md §5 mobile domain layer](../sad.md) — "Card, Set, Side entities + invariants
(non-blank Side, non-blank Set name)". The mobile domain mirrors the backend library domain (T03)
so the client enforces the same invariants locally before queuing a mutation, giving instant feedback
without a server round-trip (spec §6 NFR: local Card save p95 ≤100 ms, offline-first).

## What

Create `mobile/domain/`:

- `Set` — `id (UUID)`, `learnerID`, `name (String)`, `version (Int64)`, `deletedAt (Date?)`,
  `createdAt`, `updatedAt`. `validateName() throws SetNameBlankError` — throws if
  `name.trimmingCharacters(in:.whitespaces).isEmpty`.
- `Card` — `id`, `setID`, `learnerID`, `position (Int)`, `version (Int64)`, `deletedAt (Date?)`.
  `isDeleted: Bool`.
- `Side` — `id`, `cardID`, `position (1|2)`, `content (String)`. Static `validateSides(_ sides: [Side]) throws AllSidesBlankError`
  — throws if every side's content is blank after trimming (AC-02). At most 2 sides per card. A card
  with only position=1 is single-sided (AC-06b — no flip control shown).
- `ReviewMark` — `id`, `learnerID`, `cardID`, `known (Bool)`, `createdAt`.
- `MutationQueueItem` — value object representing a queued offline mutation:
  `id (UUID, idempotency key)`, `type (MutationType)`, `occurredAt (Date)`, `payload (Data, JSON-encoded)`,
  `status (pending | syncing | synced | failed)`. Matches the server `Mutation` schema from
  openapi.yaml so the API client can serialise without transformation.
- `Errors` — `SetNameBlankError`, `AllSidesBlankError`.

Use the cross-platform language/framework chosen by ADR-0002; no platform-specific UI imports.

## Definition of Done

- [ ] `Set.validateName()` throws `SetNameBlankError` for blank and whitespace-only names (AC-04)
- [ ] `Side.validateSides` throws `AllSidesBlankError` when all sides blank; passes for single non-blank side (AC-02, AC-06b)
- [ ] `Card.isDeleted` is true iff `deletedAt` is non-nil
- [ ] `MutationQueueItem` serialises to / from the openapi.yaml `Mutation` JSON schema with no loss
- [ ] Unit tests cover all invariant branches; lint clean

## Notes

Pure domain — no local store, no network, no UI imports. Parallel-start with T01–T05 (mobile side
starts fully independently of the backend). Mobile Lead owns T15–T19.
