---
status: Accepted
owner: "Architect / Tech Lead"
reviewers: ["Tech Lead"]
updated_at: "2026-06-13"
feature_size: "XL"
ticket: "flashcards-app"
---

# 0007 — Deploy the backend as a single modular-monolith service

- **Status:** Accepted
- **Date:** 2026-06-13
- **Deciders:** Architect + Owner (during the design Socratic walk)

## Context

The backend has four bounded modules — accounts, library, sync, sharing (§5). They can run as one
deployable (modular monolith) or as independent services (microservices). The choice affects deploy,
monitoring, and — critically — whether reconciliation can use local ACID transactions.

## Decision drivers

- Sync reconciliation needs transactional integrity (ADR-0005, spec §6 NFR sync success ≥99.5%).
- Small team, MVP timeframe — minimize operational complexity.
- Single relational store (ADR-0005) is shared across modules.

## Considered options

1. **Modular monolith** — all four modules in one service with enforced internal boundaries.
2. **Microservices** — each module deployed independently, communicating over the network.

## Decision outcome

**Chosen:** Option 1 — a modular monolith. It keeps reconciliation inside local ACID transactions,
minimizes operational overhead for a small team, and preserves clean module boundaries so a future
split is possible if scale demands it. Microservices would impose distributed transactions on the
sync path and is premature for a new product.

## Consequences

**Positive**
- Simple deploy; cross-module ACID transactions; one observability surface.

**Negative**
- The whole service scales as a unit.

**Neutral**
- Module boundaries must stay clean (no cross-module DB reads) so a later service split stays cheap.

## Links

- Spec: [[../spec.md]]
- SAD: [[../sad.md]] §5
- Related ADR: [[0005-single-relational-backend-store]]
