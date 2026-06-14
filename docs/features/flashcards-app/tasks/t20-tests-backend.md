---
id: T20
title: "Backend integration tests — sync reconciliation, cross-account authZ, sharing security"
layer: "tests"
deps: ["T14"]
acs: ["AC-07", "AC-08b", "AC-10", "AC-11", "AC-11b", "AC-14"]
files_hint:
  - "backend/tests/"
  - "backend/sync/app/"
  - "backend/sharing/app/"
owner: "Backend Lead"
estimate: "M"
status: "todo"
---

# T20 — Backend integration tests — sync reconciliation, cross-account authZ, sharing security

## Why

Derives from [sad.md §10 QG-3 quality scenario](../sad.md) ("cross-account privacy & isolation"),
[sad.md §11 top risk](../sad.md) ("sync bugs risk data loss — extensive sync/conflict test suite"),
[spec §6.1 security review requirement](../spec.md), and [ADR-0004](../adr/0004-record-level-last-writer-wins-conflict-resolution.md)
(LWW correctness). These are the tests that validate the three most security- and data-integrity-critical
behaviours of the backend: LWW correctness, cross-account isolation, and sharing security.

## What

`backend/tests/` (end-to-end against the running service via `httptest` or equivalent):

**Sync reconciliation suite:**
- LWW winner: two devices push concurrent `card.update` mutations; higher `server_received_at` wins; losing version stored as conflict copy (AC-07)
- LWW tie-break: equal `server_received_at` + equal `version` → deterministic winner (same result on re-run)
- Tombstone wins over stale edit: device A deletes a card; device B (offline) later pushes an `card.update` with older `server_received_at` → `skipped_tombstone_wins` (AC-08b)
- Idempotency: push same mutation ID twice → second response is `skipped_duplicate`; DB state unchanged

**Cross-account authorization suite (AC-14):**
- Learner A pushes `card.update` targeting a Card owned by Learner B → `rejected_not_owned`; response does not reveal whether the Card exists
- Learner A calls `GET /api/v1/sets/{set_id}/share-links` for Learner B's Set → 404 (existence hidden)
- Learner A calls `DELETE /api/v1/sets/{set_id}/share-links/{link_id}` for Learner B's link → 404

**Sharing security suite:**
- Capability-token enumeration: a random string that is not a stored token returns 404 from `previewSharedSet` (AC-11b)
- Revoked-link refusal: token is valid then revoked → `previewSharedSet` returns 404; no distinction between revoked and non-existent (AC-11b)
- Copy independence: Recipient edits a Card in their copy → Owner's source Card unchanged (AC-10); Owner deletes source Set → Recipient copy remains (AC-11)

## Definition of Done

- [ ] All LWW reconciliation scenarios pass; conflict copy created and retrievable via `sync/pull`
- [ ] LWW tie-break is reproducible across 10 identical test runs (deterministic)
- [ ] Tombstone-wins scenario returns `skipped_tombstone_wins` and stale edit is not persisted (AC-08b)
- [ ] Cross-account mutation returns `rejected_not_owned` with no entity-existence information (AC-14)
- [ ] Random token returns 404 from preview; revoked token also returns 404 (no distinction, AC-11b)
- [ ] Recipient copy survives Owner Set deletion; Recipient Card edit does not touch Owner source (AC-10, AC-11)
- [ ] Tests run in CI against a real PostgreSQL instance (no mocks)
- [ ] lint + vet clean

## Notes

Blocked by T14 (fully wired backend must be running). Required for the security review gate (spec §6.1).
These tests constitute the "authorization test suite covering AC-14 and AC-11b" referenced in
[sad.md §10 QG-3 verification method](../sad.md). CI must use a real PostgreSQL instance — mock
databases cannot validate the LWW comparator and index behaviour that depend on PostgreSQL timestamp
precision.
