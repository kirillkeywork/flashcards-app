---
status: Draft
owner: "Architect / Tech Lead"
reviewers: ["Tech Lead", "Security Lead"]
updated_at: "2026-06-13"
feature_size: "XL"
target_surfaces: []  # filled in §4 — subset of: backend-service | web-frontend | mobile-app | desktop-app | cli | worker | library-sdk. Read (never re-derived) by api/sequences/tasks/plan-tests/review → _shared/surfaces.md
---

# Software Architecture Document — flashcards-app

<!-- 12 Arc42 sections. Empty section → N/A: <one-line reason>. -->
<!-- C4 Context (L1) lives inline in §3. C4 Container (L2) lives inline in §5. -->
<!-- Numbers in §10 come VERBATIM from spec.md §6 NFR — no inventing, no rounding. -->

## 1. Introduction and goals

**Intent.** flashcards-app is a cross-platform (iOS + Android) study app for universal self-learners.
It does four things well: fast text-card creation, a satisfying flip-to-reveal review mode,
offline-first sync across a Learner's devices, and one-link sharing of Sets — deliberately without
spaced-repetition configuration, paywalls on the basics, or ads in the study flow. Text-only Cards
and the absence of a spaced-repetition algorithm are deliberate MVP cuts to keep the product simple
and shippable.

**Top-3 quality goals (1-liners; full scenarios in §10):**

1. **Offline-first data integrity** — every create/edit/review works fully offline, and sync
   reconciles across a Learner's devices with no lost or duplicated work.
2. **Responsive study experience** — the Flip animation runs smoothly, local writes feel instant,
   and the app is usable seconds after launch.
3. **Cross-account privacy & isolation** — a Learner's Private Sets are visible only to them, and
   share links are unguessable single-purpose tokens that grant copy-on-accept, never source access.

**Stakeholders.**

| Role | Interest | Sign-off owner? |
|---|---|---|
| Learner | Creates, organizes, and reviews Cards across their own devices | No |
| Owner | Edits, deletes, and shares the source of their own Sets | No |
| Recipient | Receives and studies an independent copy of a shared Set | No |
| Guest | Tries the app locally before registering | No |
| Tech Lead | SAD approval | Yes |
| PM | Quality goals (§10) + risk severities (§11) | No |
| Security Lead | Auth boundary + cross-account isolation review | No |

<!-- Decision overrides (¶4) — populated by the critic resolution loop, empty otherwise. -->

## 2. Constraints

<!-- pending Socratic walk -->

## 3. Context and scope

<!-- pending Socratic walk -->

## 4. Solution strategy

<!-- pending Socratic walk -->

## 5. Building block view

<!-- pending Socratic walk -->

## 6. Runtime view

<!-- pending Socratic walk -->

## 7. Deployment view

<!-- pending Socratic walk -->

## 8. Crosscutting concepts

<!-- pending Socratic walk -->

## 9. Architecture decisions

<!-- pending Socratic walk -->

## 10. Quality requirements

<!-- pending Socratic walk -->

## 11. Risks and technical debt

<!-- pending Socratic walk -->

## 12. Glossary

<!-- pending Socratic walk -->
