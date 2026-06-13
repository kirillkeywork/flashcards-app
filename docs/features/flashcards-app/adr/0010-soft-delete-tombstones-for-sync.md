---
status: Accepted
owner: "Architect / Tech Lead"
reviewers: ["Tech Lead"]
updated_at: "2026-06-13"
feature_size: "XL"
ticket: "flashcards-app"
---

# 0010 — Represent deletes as soft-delete tombstones within sync

- **Status:** Accepted
- **Date:** 2026-06-13
- **Deciders:** Architect + Owner (during the design Socratic walk)

## Context

A Learner may delete a Card or Set on one device while another device is offline and still holds the
old copy. On reconnect the deletion must propagate and the stale copy must not be resurrected
(spec AC-08b), while the deletion stays recoverable for a limited window before becoming permanent
(spec AC-15). This is the distributed-delete problem and interacts directly with the record-level
LWW model (ADR-0004).

## Decision drivers

- Deletions must not be undone by a stale offline edit (spec AC-08b).
- Deletions stay recoverable for a limited window, then permanent (spec AC-15).
- Must compose with record-level LWW (ADR-0004) and the in-house sync engine (ADR-0003).

## Considered options

1. **Soft-delete tombstones** — a delete is a versioned record state (`deleted=true`) that
   participates in LWW; a later-server-received delete beats a stale edit; the tombstone is purged by
   the scheduled cleanup job after the recovery window (§7).
2. **Immediate hard delete** — the row is physically removed on delete.

## Decision outcome

**Chosen:** Option 1 — soft-delete tombstones. Treating a delete as just another versioned state lets
LWW resolve delete-vs-edit deterministically (no resurrection) and gives a natural recovery window.
Immediate hard delete would let a stale offline copy resurrect on sync (violating AC-08b) and leaves
no recovery window (violating AC-15).

## Consequences

**Positive**
- No resurrection of deleted content; deterministic delete-vs-edit; built-in recovery window.

**Negative**
- Tombstones occupy space until purged by the cleanup job.

**Neutral**
- The recovery-window length and purge cadence are configuration tuned operationally (§7).

## Links

- Spec: [[../spec.md]]
- SAD: [[../sad.md]] §6
- Related ADR: [[0003-in-house-offline-first-sync-engine]], [[0004-record-level-last-writer-wins-conflict-resolution]]
