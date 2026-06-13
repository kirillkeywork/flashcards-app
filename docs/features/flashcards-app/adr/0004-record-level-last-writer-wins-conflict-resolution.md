---
status: Accepted
owner: "Architect / Tech Lead"
reviewers: ["Tech Lead"]
updated_at: "2026-06-13"
feature_size: "XL"
ticket: "flashcards-app"
---

# 0004 — Resolve sync conflicts by record-level last-writer-wins with conflict copies

- **Status:** Accepted
- **Date:** 2026-06-13
- **Deciders:** Architect + Owner (during the design Socratic walk)

## Context

When the same Card is edited on two devices offline and both reconnect, the sync engine (ADR-0003)
must converge every device on one winner without losing data. The resolution granularity and the
tie-break rule must be fixed because they shape the data model on both client and server.

## Decision drivers

- Spec AC-07 and the glossary mandate record-level LWW: the most-recently-server-received whole-Card
  version wins, exact ties broken deterministically, the loser kept as a recoverable conflict copy.
- Sync success ≥99.5% without data loss (spec §6 NFR) — the loser must never be silently discarded.
- All devices must converge on the same winner (no divergence).

## Considered options

1. **Record-level LWW + conflict copy** — the whole Card is the unit; the server-arrival-latest
   version wins; ties break deterministically (e.g. by `(server_received_at, version_id/device_id)`);
   the losing whole Card is retained as a recoverable conflict copy.
2. **Field-level merge / CRDT** — merge per Side/field or use conflict-free replicated data types.

## Decision outcome

**Chosen:** Option 1. It is simple, deterministic, and exactly matches the spec. Field-level merge /
CRDT would contradict the spec's explicit record-level choice and add substantial complexity for a
text-only Card.

## Consequences

**Positive**
- Deterministic convergence; matches spec exactly; the losing version stays recoverable.

**Negative**
- Concurrent edits to different Sides of one Card do not merge — the whole Card wins or loses.

**Neutral**
- Revisiting to field-level merge later would be a new ADR superseding this one and a data-model
  change.

## Links

- Spec: [[../spec.md]]
- SAD: [[../sad.md]] §4
- Related ADR: [[0003-in-house-offline-first-sync-engine]]
