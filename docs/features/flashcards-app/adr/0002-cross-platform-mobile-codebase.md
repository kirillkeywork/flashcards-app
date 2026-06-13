---
status: Accepted
owner: "Architect / Tech Lead"
reviewers: ["Tech Lead"]
updated_at: "2026-06-13"
feature_size: "XL"
ticket: "flashcards-app"
---

# 0002 — Build the mobile client as a single cross-platform codebase

- **Status:** Accepted
- **Date:** 2026-06-13
- **Deciders:** Architect + Owner (during the design Socratic walk)

## Context

The `mobile-app` surface (ADR-0001) targets both iOS and Android. The delivery model — native dual
codebases versus a single cross-platform codebase — shapes the entire UI layer, team size, and
release cadence, and is expensive to reverse.

## Decision drivers

- "Simple and shippable" positioning and a small team (spec §1).
- ≥60 fps Flip animation and ≤2 s cold start on a mid-tier device (spec §6 NFR).
- Offline-first: 100% of create/edit/review works with no network (spec §6 NFR).

## Considered options

1. **Cross-platform, one codebase** — one UI codebase (e.g. Flutter / React Native / .NET MAUI /
   Kotlin Multiplatform) for both platforms.
2. **Native, two codebases** — Swift/SwiftUI for iOS, Kotlin/Compose for Android.

## Decision outcome

**Chosen:** Option 1 — a single cross-platform codebase. It roughly halves UI work and ships both
platforms together, matching the simplicity/speed positioning and a small team. The ≥60 fps Flip is
attainable on a modern framework but is treated as a verified risk (§10 QG-2, §11).

## Consequences

**Positive**
- One UI codebase; faster simultaneous release on both platforms; smaller team.

**Negative**
- Native-API access goes through plugins; very fine animation/gesture polish may need extra work.

**Neutral**
- The concrete framework is left to implementation; this ADR fixes cross-platform vs native, not the
  specific tool.

## Links

- Spec: [[../spec.md]]
- SAD: [[../sad.md]] §4
- Related ADR: [[0001-split-into-mobile-app-and-backend-service]]
