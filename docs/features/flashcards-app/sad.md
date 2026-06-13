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

Greenfield repo — §2 records only what is **already fixed** by the spec. The technology stack itself
is an open decision, deliberately deferred to §4 (Solution strategy) where it is gated by ADRs.

**Technical.**
- Target platforms: **iOS + Android** — fixed by spec §1 (committed cross-platform approach).
- **Offline-first**: 100% of create / edit / review must work with no network (spec §6 NFR).
- **Text-only** Cards in MVP — no images / audio / video (spec §3 non-goal).
- A server-mediated **backend** is required — Sync, accounts, and Set sharing cannot be purely
  local (spec §6.1).
- Language / framework / datastore / mobile-delivery (native vs cross-platform): **not yet fixed** —
  decided in §4. No existing repo conventions to inherit.

**Organisational.**
- Effort budget: **TBD by PM** (not quoted in spec) — tracked in §11.
- Deadline: no hard date. KPI targets reference "within 90 days of launch" (spec §7) — soft, not a
  build deadline.
- Team composition: TBD.

**Conventions.**
- Greenfield — **no convention file exists yet.** Naming, ID strategy, and error-handling patterns
  are established as part of this feature and recorded in §8 (Crosscutting concepts).

**Regulatory / external.**
- Data classification **confidential** — user-generated study content + account email + auth
  credentials; a Learner's Sets are private by default (spec §6.1).
- **Security review required** — new authentication/authorization boundary and cross-account
  sharing (spec §6.1).
- Deletion behaviour: a deleted Set/Card stays recoverable for a limited window, then becomes
  permanent (spec AC-15).

## 3. Context and scope

flashcards-app lets self-learners create text Cards, study them by flipping, and keep their Sets in
Sync across their own devices — online or offline. An Owner can share a Set via a single link; the
Recipient receives an independent copy. The system spans mobile apps plus a backend Sync service,
but at L1 it is one black box; the internal split lives in §5.

<!-- brownfield: N/A — greenfield repo -->

**Trust boundary.** Everything inside flashcards-app's backend is trusted; data crossing in from a
device (Card/Set text, share-link tokens, auth credentials) is untrusted and validated/escaped at
the boundary. A Guest's data never leaves the device until they register.

**External systems (in / out):**

| Actor or system | Type | Interaction |
|---|---|---|
| Learner | Person | Creates/organizes/reviews Cards; syncs across devices; shares Sets (as Owner) and accepts shared Sets (as Recipient) |
| Guest | Person | Creates/reviews Cards locally; cannot sync or share until registered |
| External services | System | **None in v1** (deliberate): first-party auth, in-app notifications, no third-party identity/email/analytics in the MVP trust zone |

**C4 Context (L1):**

```mermaid
C4Context
    title flashcards-app — System Context

    Person(learner, "Learner", "Registered self-learner; creates, reviews, syncs, and shares Sets across own devices. Owner/Recipient are Learner sub-roles.")
    Person(guest, "Guest", "Unauthenticated visitor; creates and reviews Cards locally on one device only.")

    System(app, "flashcards-app", "Cross-platform study app: text-Card creation, flip-to-review, offline-first cross-device sync, and one-link Set sharing.")

    Rel(learner, app, "Creates/reviews Cards, syncs across devices, shares/accepts Sets", "HTTPS")
    Rel(guest, app, "Creates/reviews Cards locally", "on-device")
```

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
