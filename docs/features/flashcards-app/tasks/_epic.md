# Epic — flashcards-app

> **Spec:** [spec.md](../spec.md) · **Design:** [sad.md](../sad.md) · **Data model:** [data-model.md](../data-model.md) · **API:** [openapi.yaml](../contracts/openapi.yaml) · **ADRs:** [adr/](../adr/)

## Goal

Ship the complete flashcards-app MVP: a cross-platform (iOS + Android) offline-first study app backed
by a Go modular-monolith service. A Learner can create and flip text Cards, sync them across all
their devices, and share any Set with a single link — without ads, paywalls, or complex configuration.

## Scope

- **In:** backend modular monolith (accounts / library / sync / sharing modules + platform wiring);
  cross-platform mobile app (domain / infra / app / ui layers); all 9 DB migrations; auth + sync + sharing
  API surface as specced in `openapi.yaml`; security requirements (cross-account isolation, capability tokens).
- **Out:** spaced-repetition scheduling; image/audio on Cards; a public marketplace; real-time collaborative editing;
  bulk Card import; web surface (spec §3 non-goals).

## Task map

```mermaid
flowchart LR
    T01([T01 migration]) --> T06
    T01 --> T07
    T02([T02 domain/accounts]) --> T06
    T03([T03 domain/library]) --> T07
    T04([T04 domain/sync]) --> T08
    T05([T05 domain/sharing]) --> T08
    T06([T06 infra/accounts]) --> T08
    T06 --> T09
    T07([T07 infra/library]) --> T08
    T07 --> T09
    T08([T08 infra/sync+share]) --> T09
    T08 --> T10
    T08 --> T11
    T08 --> T12
    T09([T09 app/accounts]) --> T10
    T09 --> T11
    T09 --> T12
    T09 --> T13
    T10([T10 app/sync-push]) --> T13
    T11([T11 app/sync-pull]) --> T13
    T12([T12 app/sharing]) --> T13
    T13([T13 ports]) --> T14
    T14([T14 wiring]) --> T20
    T15([T15 domain/mobile]) --> T16
    T16([T16 infra/mobile]) --> T17
    T17([T17 app/mobile]) --> T18
    T17 --> T19
```

## Tasks

See [tracker.md](./tracker.md) for status. Machine contract: [tasks.json](../tasks.json).

| # | Task | Layer | Blocked by | DoD (short) |
|---|---|---|---|---|
| T01 | Promote all 9 staged backend DB migrations | migration | — | migrations apply and revert cleanly in CI |
| T02 | Backend accounts domain — Learner entity + token invariants | domain | — | unit tests for password-hash invariant, token expiry, revoked-token rejection |
| T03 | Backend library domain — Set, Card, Side, ReviewMark entities + blank invariants | domain | — | unit tests for non-blank-name (AC-04), non-blank-side (AC-02), single-sided card (AC-06b) |
| T04 | Backend sync domain — LWW reconciler, tombstone-wins, conflict-copy creation | domain | — | unit tests for LWW winner, tie-breaking, tombstone-wins, conflict-copy snapshot |
| T05 | Backend sharing domain — capability-token generator + copy-on-accept fork + revoke semantics | domain | — | unit tests for token generation, fork, revoke-without-cascade |
| T06 | Backend infra — accounts repos (learners + refresh_tokens) | infra | T01, T02 | SQL round-trip tests: create/find-by-email, token validate/revoke |
| T07 | Backend infra — library repos (sets + cards + sides + review_marks) | infra | T01, T03 | SQL round-trip tests: CRUD, tombstone filter, ownership index, review-mark append |
| T08 | Backend infra — sync + sharing repos (processed_mutations, conflict_copies, share_links) + deep-copy fork | infra | T01, T04, T05, T06, T07 | SQL round-trip tests: idempotency-key PK, conflict-copy purge index, share-link UNIQUE token_hash, deep-copy row count |
| T09 | Backend app — accounts use-cases (register, login, refresh, logout, guest-import) | app | T06, T07, T08 | integration tests: register→login→refresh→logout round-trip; guest-import merges local sets |
| T10 | Backend app — sync/push processor (7 mutation types + LWW + idempotency + tombstone-wins) | app | T07, T08, T09 | integration tests: each mutation type applied; LWW conflict copy created; idempotency replay skipped; tombstone wins stale edit; cross-account mutation rejected |
| T11 | Backend app — sync/pull snapshot + incremental delta use-case | app | T07, T08, T09 | integration tests: full snapshot contains all live+tombstone records; incremental delta respects since checkpoint |
| T12 | Backend app — sharing use-cases (create-link, revoke-link, preview-token, accept-fork) | app | T08, T09 | integration tests: create token→preview→accept produces independent copy; revoke → 404 on preview; owner delete does not cascade to recipient copy |
| T13 | Backend ports — HTTP handlers for /auth/*, /sync/push|pull, /sets/{id}/share-links, /share-links/{token}/* | ports | T09, T10, T11, T12 | HTTP-level tests against openapi.yaml: correct status codes, error codes, AC-14 existence-hiding, AC-11b revoked-link refusal |
| T14 | Backend wiring — router, bearer-auth middleware, rate-limiter, structured logging, scheduled cleanup job | wiring | T13 | service starts; auth middleware blocks unauthenticated calls; cleanup job deletes tombstones past recovery window |
| T15 | Mobile domain — Card/Set/Side/ReviewMark entities + invariants + mutation-queue item model | domain | — | unit tests: blank-name, blank-side, single-sided no-flip, mutation-item serialisation |
| T16 | Mobile infra — local store schema + repos, API client (auth/sync/sharing), secure token storage | infra | T15 | offline tests: entity round-trips in local store; token stored in Keychain/Keystore; API client serialises mutations correctly |
| T17 | Mobile app — create/edit/delete use-cases, review session, sync-queue dispatcher, conflict notification, guest-import | app | T15, T16 | offline test suite in CI: 100% create/edit/review works with no network; sync dispatcher enqueues and drains correctly |
| T18 | Mobile UI — Library screen, Set detail, Card editor, Review session (flip ≥60 fps on mid-tier device), empty-Set guard | ui | T17 | AC-05 flip animation profiled ≥60 fps on reference device; AC-06 empty-Set guard shown; no ads at any point (AC-16) |
| T19 | Mobile UI — Auth screens, share-link flow (create/accept/preview), conflict-copy notification + restore action | ui | T17 | AC-09 accept flow shows independent copy in library; AC-07 conflict notification shown with restore action; AC-13b guest data preserved on registration |
| T20 | Backend integration tests — sync reconciliation, cross-account authZ, sharing security | tests | T14 | LWW/tombstone/idempotency pass; AC-14 cross-account denied + existence hidden; AC-11b revoked-link → 404; AC-10/11 copy independence verified |

## Risks / Hard rules

- **LWW reconciler** (T04, T10) must never discard both sides of a conflict — the losing version is always preserved as a conflict copy (ADR-0004, spec AC-07).
- **Cross-account existence hiding** (T10, T13) — a mutation targeting another Learner's entity returns `rejected_not_owned` with no entity-existence signal (spec AC-14, §6.1).
- **Share-link token** (T05, T08, T13) — only the SHA-256 hash is ever stored; the plain token is returned once and never logged (ADR-0009, spec §6.1).
- **Card/Set text** — never logged on backend or mobile; treated as data and escaped on render (spec §6.1 injection abuse case, sad §8).
- **Flip animation** — T18 must profile ≥60 fps on the mid-tier reference device before marking done (spec §6 NFR, sad §10 QG-2).
- **No ad SDK** in the mobile build — enforced at build time, not runtime (spec AC-16, sad §6).
- **Tombstone migration T01** — `deleted_at` column added to `sets` and `cards` only; `sides` have no tombstone (purged with card, data-model.md).
