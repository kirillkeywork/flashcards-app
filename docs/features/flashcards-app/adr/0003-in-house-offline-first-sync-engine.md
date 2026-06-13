---
status: Accepted
owner: "Architect / Tech Lead"
reviewers: ["Tech Lead", "Security Lead"]
updated_at: "2026-06-13"
feature_size: "XL"
ticket: "flashcards-app"
---

# 0003 — Build an in-house offline-first sync engine over our own backend

- **Status:** Accepted
- **Date:** 2026-06-13
- **Deciders:** Architect + Owner (during the design Socratic walk)

## Context

Sync is the feature's core promise: every create/edit/review works offline and reconciles across a
Learner's devices with no lost or duplicated work (spec §6 NFR, §1 quality goal 1). The engine can be
built in-house over our own backend or delegated to a managed sync platform / BaaS. This choice
determines the data shape, the conflict model, data residency, and cost, and is the most expensive
decision to reverse.

## Decision drivers

- Offline capability 100%; sync success ≥99.5%; sync propagation p95 ≤5 s for a Set ≤100 Cards (spec
  §6 NFR).
- The exact conflict model is dictated by the spec — record-level LWW with conflict copies (AC-07).
- Data classification is confidential; Sets are private by default (spec §6.1) — first-party data
  residency is preferred.

## Considered options

1. **In-house sync engine over our own backend** — device-local store + a mutation queue + a backend
   sync endpoint that applies record-level conflict resolution.
2. **Managed sync platform / BaaS** — adopt Firebase/Firestore, PowerSync, ElectricSQL, Supabase, or
   similar, which provide offline cache + replication out of the box.

## Decision outcome

**Chosen:** Option 1 — in-house. It retains full control over the precise conflict model the spec
mandates and keeps confidential study data first-party (which is why §3 declares no external systems
in v1). The cost is significant engineering effort — accepted, and the reason the feature is sized XL.

## Consequences

**Positive**
- Full control of versioning, deltas, retries, and the record-level conflict model.
- No vendor lock-in; confidential data stays on our backend.

**Negative**
- Sync is hard to get right: we own versioning, delta computation, retry/backoff, and idempotency.

**Neutral**
- Switching to a managed platform later is possible but amounts to replacing the sync core — tracked
  as accepted scope, not debt.

## Links

- Spec: [[../spec.md]]
- SAD: [[../sad.md]] §4
- Related ADR: [[0004-record-level-last-writer-wins-conflict-resolution]], [[0005-single-relational-backend-store]]
