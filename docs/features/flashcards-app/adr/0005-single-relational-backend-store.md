---
status: Accepted
owner: "Architect / Tech Lead"
reviewers: ["Tech Lead"]
updated_at: "2026-06-13"
feature_size: "XL"
ticket: "flashcards-app"
---

# 0005 — Use a single relational backend store

- **Status:** Accepted
- **Date:** 2026-06-13
- **Deciders:** Architect + Owner (during the design Socratic walk)

## Context

The backend must persist accounts, Sets, Cards (each with one or two Sides), share-link tokens, and
the sync versions used for conflict resolution (ADR-0004). The storage shape is expensive to change
later and is read by every backend repository.

## Decision drivers

- Clear related entities: Learner → Set → Card → Side, plus share links and sync versions.
- Transactional integrity during conflict reconciliation (sync success ≥99.5%, spec §6 NFR).
- Record-level LWW (ADR-0004) maps cleanly onto a per-row version.

## Considered options

1. **Single relational store** — one relational database (e.g. PostgreSQL) with foreign keys and
   ACID transactions.
2. **Document store** — a document database with Sets embedding their Cards.

## Decision outcome

**Chosen:** Option 1 — a single relational store. Foreign keys enforce the entity relationships,
ACID transactions make conflict reconciliation safe, and a row version is a natural fit for the
record-level LWW unit. A document store would weaken cross-entity integrity and complicate
record-level conflict handling when Cards are embedded in a Set document.

## Consequences

**Positive**
- Referential integrity via foreign keys; safe transactional reconciliation; mature tooling.

**Negative**
- A rigid schema — adding a field is a migration.

**Neutral**
- Single store is comfortable at MVP scale; partitioning/sharding is deferred to §7 thresholds.

## Links

- Spec: [[../spec.md]]
- SAD: [[../sad.md]] §4
- Related ADR: [[0004-record-level-last-writer-wins-conflict-resolution]]
