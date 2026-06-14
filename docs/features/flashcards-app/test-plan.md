---
status: Draft
owner: "QA Lead"
reviewers: ["Backend Lead", "Mobile Lead", "Tech Lead"]
updated_at: "2026-06-14"
feature_size: "XL"
---

# Test plan — flashcards-app

Cross-platform (iOS + Android) study app: text-Card creation, flip-to-reveal review mode,
offline-first cross-device sync, and one-link Set sharing — deliberately without ads in the study
flow. This plan maps every acceptance criterion in spec.md §5 to at least one named test so that
`implement` has a verified coverage target before a single test is written.

## Levels

| Level | Scope | Strategy (generic — no tool names) |
|---|---|---|
| Unit | Pure logic: a rule, a calculation, a validator — no I/O. | In-memory, no external dependency. |
| Integration | The module against a real dependency it owns (DB). | Ephemeral real DB container (throwaway PostgreSQL instance, testcontainers-style) spun up per suite, torn down after. |
| Contract | A boundary between two participants — an API shape agreed by both sides. | Validate the real HTTP response shape against the OpenAPI contract in `docs/features/flashcards-app/contracts/`; no hand-rolled stubs. |
| E2E | One full flow end to end through the real API (no UI). | The flow exercised through the real API entry point against ephemeral dependencies. |
| Load | NFR validation — only when an NFR carries a number. | The load tool already in your repo, or e.g. k6 or Locust; on-device NFRs use the platform's profiling toolchain. |
| Component *(mobile-app surface)* | A UI component exercised in isolation — props/state → rendered output + interactions. | Render in a component harness; assert output + behaviour, no full app boot. |
| E2E-through-UI *(mobile-app surface)* | A user-story flow driven through the real mobile UI, not just the API. | The flow exercised through the rendered mobile UI against ephemeral dependencies. |

> **Visual-regression** is not included — it applies to web-frontend surfaces only (surfaces.md); this
> feature declares `mobile-app` + `backend-service`.

---

## AC coverage

Every acceptance criterion in spec.md §5 maps to ≥ 1 test. One AC may fan out to several rows.
Expected outcomes are in plain words — no status codes, no error strings, no SQL.

| AC (spec.md §5) | Test name (intent-based) | Level(s) | Expected outcome |
|---|---|---|---|
| AC-01 — Card creation happy path | double-sided Card is saved and confirmed | unit · integration · e2e-through-UI | Card row and two Side rows exist in the DB; learner sees a "Card added" confirmation in the UI |
| AC-02 — all sides blank → save blocked | all-blank Card save is rejected | unit · component | Domain layer rejects the save before any DB write; UI disables the save action and shows "at least one side needs text" |
| AC-03 — Set creation happy path | named Set with Cards appears in library | integration · e2e-through-UI | Set row exists with its Card rows; the learner's library screen shows the new Set |
| AC-04 — blank/whitespace Set name → blocked | blank-name Set creation is rejected | unit · component | Domain layer rejects the name before any DB write; UI blocks the create action and shows "name cannot be blank" |
| AC-05 — flip Card in review mode | flip reveals back Side and shows mark controls | component · e2e-through-UI | Back Side is revealed with a rotation animation; known/not-known controls appear |
| AC-06 — empty Set opened in review | empty Set shows an informative message | unit · component | Review session guard detects zero Cards; UI shows "no Cards yet" and an add-Cards offer instead of a blank or broken screen |
| AC-06b — single-sided Card → no flip control | single-sided Card shows no flip control | unit · component | Domain confirms the Card has only one Side (position 1); UI renders no flip control |
| AC-07 — sync conflict, LWW whole-Card | latest-received version wins; losing version stored as conflict copy | unit · integration · e2e | LWW comparator picks the higher `server_received_at`; exact-tie broken deterministically; losing whole-Card snapshot stored in `conflict_copies`; learner notified of resolution |
| AC-08 — initial sync on second device | all Sets and Cards appear after signing in on a new device | integration · e2e | Full library of the learner's live Sets and Cards is present on the second device after sync completes |
| AC-08b — offline delete propagates | deletion made offline on one device propagates to a second device on reconnect | integration · e2e | Tombstoned record (`deleted_at` set) replaces the stale live copy on the second device; deleted content does not reappear |
| AC-09 — share link accept → independent copy | accepting a share link adds an independent copy to the Recipient's library | integration · e2e | A new Set row with a distinct `id` and `learner_id = recipient` appears; the original Owner's Set row is unchanged |
| AC-10 — Recipient edit doesn't affect Owner | editing the Recipient's copy leaves the Owner's source unchanged | integration · contract | Owner's source Set and Card rows have unchanged content; API response for the Recipient's copy confirms a different `id` than the source |
| AC-11 — Owner deletes source; copies remain | deleting the source Set leaves Recipient copies intact | integration | Source Set row has `deleted_at` set; all Recipient Set rows copied via share links remain live (`deleted_at NULL`) |
| AC-11b — share link reuse and revoke | active link is reusable; revoked link is refused; earlier accepted copies are unaffected | unit · integration | State machine: `active → revoked` transition sets `status = 'revoked'` and `revoked_at`; multiple Recipient accepts succeed on an active link; a revoked-link request is refused with the same response as "not found"; previously accepted copies remain live |
| AC-12 — Guest creates and reviews locally | Guest creates and reviews Cards on the device without an account | e2e-through-UI | Cards created and reviewable on-device; no network call made to the backend during the session |
| AC-13 — Guest sync/share requires account | unauthenticated sync or share attempt is refused with a registration offer | integration · component | Sync endpoint refuses the request without authentication; UI displays "an account is required" and surfaces a registration action while keeping the Guest's local data intact |
| AC-13b — Guest content imported on registration | Guest-created Sets and Cards are imported into the new account on registration | integration · e2e-through-UI | All locally-created Sets and Cards appear in the new account's library and begin syncing immediately after registration completes |
| AC-14 — cross-account isolation | Learner A cannot see or access Learner B's private Set | integration · contract | Request for Learner B's Set returns the same response shape as a non-existent Set (existence not revealed); API contract confirms no distinguishing field leaks the real state |
| AC-15 — edit and delete own content | Card edit and Set deletion with confirmation persists across a Learner's signed-in devices | integration · e2e-through-UI | Edited Card text is stored and visible on all signed-in devices; Set deletion requires a confirmation tap, removed Set is absent from the library, and the deletion remains recoverable within the configured window |
| AC-16 — no ads in study flow | review session contains no advertising elements | e2e-through-UI | A full card-flip review session UI scan finds no ad-network scripts, banner placeholders, or interstitial elements at any point during the session |

---

## Edge cases / error paths

Each error and authorization criterion above has its own dedicated row in the AC table. Additional
boundary and failure cases the spec implies:

- Share link token not found (invalid or never issued) → expected: refused; response indistinguishable from "Set does not exist" — no existence revealed
- Share link revoked before the Recipient follows it → expected: refused with the same "not found" shape; the revoked row is never deleted (so the validation query can distinguish "revoked" internally without leaking it externally)
- Duplicate mutation id (idempotency key already in `processed_mutations`) → expected: server acknowledges the mutation as already applied; no second write to Sets/Cards/Sides
- Sync mutation arrives with a Card version older than the current LWW winner → expected: mutation is the losing version; server keeps the current winner unchanged
- Set name submitted as only whitespace (e.g. `"   "`) → expected: blocked at the domain layer before any DB write
- Card save with all Side `content` fields as empty strings → expected: blocked at the domain layer; same result as all-blank (AC-02)
- Unauthenticated request to any protected endpoint → expected: refused; no Set, Card, or Learner data returned
- Refresh token used after `expires_at` or after `revoked_at` is set → expected: request refused; Learner is prompted to re-authenticate
- Conflict copy read past its `purge_after` timestamp → expected: copy no longer returned by the restore-action query; no error surfaced to the Learner

---

## Test data

- **Seed strategy:** use the factories defined in `data-model.md § Test fixtures`:
  `NewLearner`, `NewRefreshToken`, `NewSet`, `NewCard`, `NewSide`, `NewShareLink`,
  `NewConflictCopy`, `NewReviewMark`, `NewProcessedMutation`.
  All learner emails must end in `@example.test` (PII guard — no real-looking addresses).
  Client-generated UUIDs are produced by the test factory; server-generated UUIDs (`learners.id`,
  `refresh_tokens.id`, `share_links.id`, `conflict_copies.id`) are left to the DB default.
- **Integration dependency:** an **ephemeral real DB container** (throwaway PostgreSQL instance,
  testcontainers-style), NOT a mocked store. A passing mock is not a passing production — the
  LWW reconciliation, tombstone propagation, `UNIQUE (card_id, position)` enforcement, and FK
  cascade behaviour all depend on real SQL semantics.
- **Cleanup boundary:** **per-test** for all write tests — each test seeds its own rows in a
  transaction and rolls back (or truncates its tables) after the assertion. A shared, read-only
  seed is acceptable only for purely read-only queries where no test can mutate shared state.
  No cleanup → flaky suite → CI block.

---

## NFR validation (load)

All numeric NFRs from spec.md §6 are covered. Two categories: on-device performance (client-side,
measured on the mid-tier reference device — 3-year-old phone, ~4 GB RAM, release build) and backend
load (server-side, measured via the load tool in your repo or e.g. k6 / Locust).

### On-device performance

| NFR (spec.md §6) | Scenario | Measured metric | Threshold |
|---|---|---|---|
| Flip animation ≥ 60 fps | Profile a 20-Card review session on the reference device; all card flips are animated | Frame time (platform frame-timing profiler) | ≤ 16 ms per frame throughout the session |
| Local Card save/edit p95 ≤ 100 ms | Execute 50 consecutive Card creates + edits on the device with network off | Interaction trace p95 (platform interaction profiler) | ≤ 100 ms perceived latency |
| App cold start to usable library ≤ 2 s | Kill the app process and launch it 10 times in a row on the reference device | Time from launch tap to library screen usable, p95 | ≤ 2 s |

### Backend load

| NFR (spec.md §6) | Scenario | Measured metric | Threshold |
|---|---|---|---|
| Sync propagation p95 ≤ 5 s (Set ≤ 100 Cards) | 100 concurrent Learners each push a 100-Card set-sync burst to the backend, then poll for the updated state | Server reconciliation timestamp vs. client reconnect timestamp, p95 | ≤ 5 s end-to-end propagation |
| Sync success rate ≥ 99.5% | Sustain 200 concurrent sync operations for 10 minutes; include conflict-resolution cases in the mix | Successful reconciliations / total reconciliation attempts | ≥ 99.5% |

> **Sync backend availability 99.9%** is an operational SLO, not a load test — monitored via
> uptime observability tooling, not covered by this plan.
>
> **Offline capability 100%** (all create/edit/review with no network) is covered by the
> e2e-through-UI suite for AC-12 (Guest offline) and the integration + e2e suites for AC-08b
> (offline delete) — not a separate load scenario.

---

## CI placement

Advice only — `implement` and the repo's CI own the actual wiring.

| Suite | When to run |
|---|---|
| Unit, Contract, Component | On every PR — fast, in-memory or lightweight harness; no containers |
| Integration | On every PR that touches DB-layer code; otherwise nightly |
| E2E (API-level) | Nightly and on pre-release gate |
| E2E-through-UI (mobile) | Nightly on the device farm and on release branch cut |
| Load (on-device perf + backend) | On release branch cut; not per-PR |
