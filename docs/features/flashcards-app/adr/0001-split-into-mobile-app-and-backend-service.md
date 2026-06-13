---
status: Accepted
owner: "Architect / Tech Lead"
reviewers: ["Tech Lead"]
updated_at: "2026-06-13"
feature_size: "XL"
ticket: "flashcards-app"
---

# 0001 — Split into a mobile-app surface and a backend-service surface

- **Status:** Accepted
- **Date:** 2026-06-13
- **Deciders:** Architect + Owner (during the design Socratic walk)

## Context

flashcards-app is a Learner-facing cross-platform mobile product (spec §1), but Sync across devices,
accounts, and Set sharing cannot be purely local — they require a server (spec §6.1). The feature
therefore spans more than one separately deployable unit, which must be decided before §5 can draw
its containers.

## Decision drivers

- Cross-platform mobile is the committed product form (spec §1).
- Offline-first cross-device Sync, accounts, and sharing are server-mediated (spec §6.1).
- Cross-account privacy/isolation requires a trusted server-side authorization boundary (spec §6.1,
  §1 quality goal 3).

## Considered options

1. **Mobile-app + backend-service** — a device client plus a server that owns sync/accounts/sharing.
2. **Mobile-app only (peer-to-peer or local-only)** — no central server; devices sync directly.

## Decision outcome

**Chosen:** Option 1 — a `mobile-app` surface and a `backend-service` surface. A central backend is
the only place a cross-account authorization boundary and reliable cross-device reconciliation can
live; pure peer-to-peer cannot enforce privacy or mediate share links.

## Consequences

**Positive**
- A single trusted authorization boundary for cross-account privacy.
- Cross-device Sync and share-link mediation have a natural home.

**Negative**
- Two surfaces ⇒ larger scope: a `ui` task layer plus the backend layers, more test tiers (this is
  part of why the feature is XL).

**Neutral**
- Surface set is recorded in `sad.md` frontmatter `target_surfaces` and read by every downstream
  stage; adding a web surface later is a new decision, not a rework of this one.

## Links

- Spec: [[../spec.md]]
- SAD: [[../sad.md]] §4
- Related ADR: [[0002-cross-platform-mobile-codebase]], [[0003-in-house-offline-first-sync-engine]]
