# Tracker — flashcards-app

> Status of every task in the epic. `implement` updates `done` as it commits each task.
> States: `todo` · `in_progress` · `blocked` · `review` · `done`.

| # | Task | Layer | Owner | Estimate | Blocked by | Status |
|---|---|---|---|---|---|---|
| T01 | Promote all 9 staged backend DB migrations | migration | Backend Lead | S | — | done |
| T02 | Backend accounts domain — Learner entity + token invariants | domain | Backend Lead | S | — | done |
| T03 | Backend library domain — Set, Card, Side, ReviewMark entities + blank invariants | domain | Backend Lead | S | — | done |
| T04 | Backend sync domain — LWW reconciler, tombstone-wins, conflict-copy creation | domain | Backend Lead | M | — | done |
| T05 | Backend sharing domain — capability-token generator + copy-on-accept fork + revoke semantics | domain | Backend Lead | S | — | done |
| T06 | Backend infra — accounts repos (learners + refresh_tokens) | infra | Backend Lead | S | T01, T02 | done |
| T07 | Backend infra — library repos (sets + cards + sides + review_marks) | infra | Backend Lead | M | T01, T03 | done |
| T08 | Backend infra — sync + sharing repos (processed_mutations, conflict_copies, share_links) + deep-copy fork | infra | Backend Lead | M | T01, T04, T05, T06, T07 | done |
| T09 | Backend app — accounts use-cases (register, login, refresh, logout, guest-import) | app | Backend Lead | M | T06, T07, T08 | done |
| T10 | Backend app — sync/push processor (7 mutation types + LWW + idempotency + tombstone-wins) | app | Backend Lead | L | T07, T08, T09 | done |
| T11 | Backend app — sync/pull snapshot + incremental delta use-case | app | Backend Lead | S | T07, T08, T09 | done |
| T12 | Backend app — sharing use-cases (create-link, revoke-link, preview-token, accept-fork) | app | Backend Lead | M | T08, T09 | done |
| T13 | Backend ports — HTTP handlers for /auth/*, /sync/push\|pull, /sets/{id}/share-links, /share-links/{token}/* | ports | Backend Lead | M | T09, T10, T11, T12 | done |
| T14 | Backend wiring — router, bearer-auth middleware, rate-limiter, structured logging, scheduled cleanup job | wiring | Backend Lead | M | T13 | done |
| T15 | Mobile domain — Card/Set/Side/ReviewMark entities + invariants + mutation-queue item model | domain | Mobile Lead | S | — | done |
| T16 | Mobile infra — local store schema + repos, API client (auth/sync/sharing), secure token storage | infra | Mobile Lead | M | T15 | done |
| T17 | Mobile app — create/edit/delete use-cases, review session, sync-queue dispatcher, conflict notification, guest-import | app | Mobile Lead | L | T15, T16 | in_progress |
| T18 | Mobile UI — Library screen, Set detail, Card editor, Review session (flip ≥60 fps), empty-Set guard | ui | Mobile Lead | M | T17 | todo |
| T19 | Mobile UI — Auth screens, share-link flow, conflict-copy notification + restore action | ui | Mobile Lead | M | T17 | todo |
| T20 | Backend integration tests — sync reconciliation, cross-account authZ, sharing security | tests | Backend Lead | M | T14 | todo |

**Total:** 20 tasks, ~14–16 person-days.

**Parallel start:** T01, T02, T03, T04, T05, T15 can all begin simultaneously.
**Critical path:** T01 → T07 → T08 → T09 → T10 → T13 → T14 → T20 (~8 sequential steps on backend);
T15 → T16 → T17 → T18/T19 runs in parallel on the mobile side.
