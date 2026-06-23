## Summary

Ships **flashcards-app** end to end: a cross-platform (iOS + Android) flashcard
app and its Go sync/sharing backend. Self-learners create text Cards, group them
into Sets, review with a flip-to-reveal animation, use Guest mode before signing
up, sync offline-first across devices, and share Sets via one reusable link
(copy-on-accept). No ads in study, no paywall on basics. See
[spec](docs/features/flashcards-app/spec.md).

## Acceptance criteria

- AC-01/02 — create text Card; reject a Card with every Side blank ✓
- AC-03/04 — named Sets shown in library; reject blank/whitespace name ✓
- AC-05/06/06b — flip-to-reveal + mark; empty-set message; no flip on single-sided ✓
- AC-07 — record-level LWW: most-recent received version wins, deterministic
  tie-break, losing version kept as recoverable conflict copy, learner notified ✓
- AC-08/08b — second device sees full library; offline deletes propagate (no resurrection) ✓
- AC-09/10/11/11b — copy-on-accept share; Recipient edits never touch source;
  Owner delete leaves copies intact; link reusable + revocable without leaking existence ✓
- AC-12/13/13b — Guest create/review locally; account-required guard on sync/share;
  Guest content imported on registration ✓
- AC-14 — cross-account access denied/hidden (incl. forged `set.create` rejected) ✓
- AC-15 — Owner edit/delete with confirm dialog + recovery window ✓
- AC-16 — no advertising anywhere in the study flow ✓

## Design

- Spec: `docs/features/flashcards-app/spec.md`
- Architecture: `docs/features/flashcards-app/sad.md`
- Decisions: `docs/features/flashcards-app/adr/`
- Data model + migrations: `docs/features/flashcards-app/data-model.md` (`000001`–`000009`)
- API: `docs/features/flashcards-app/contracts/openapi.yaml`
- Changelog: `docs/features/flashcards-app/CHANGELOG.md`

## Tasks (commit history)

T01 migrations · T02 accounts domain · T03 library domain · T04 sync domain (LWW
reconciler) · T05 sharing domain · T06/T07 accounts+library infra · T08/T16 sync/
sharing infra + Flutter store/API client · T09–T11 accounts/sync push+pull use-
cases · T12 sharing use-cases · T13 HTTP handlers · T14 wiring (JWT, middleware,
router, cleanup) · T15 mobile domain · T17 mobile use-cases · T18/T19 mobile UI ·
T20 backend integration tests. Plus 3 review-fix commits: `33f61b6` (AC-07/AC-14/
AC-09), `66014fb` (mobile shell + AC-05/06/13/15/16), `ba24fc8` (rate limiter).

## Verification

- **Unit/domain (backend):** GREEN — `go test ./...` all packages ok; `go vet ./...` clean.
- **Mobile:** GREEN — 47 tests pass; `flutter analyze` clean (info-level lint only).
- **Critical AC spot-checks (real assertions, run here):**
  - AC-07 — `sync/domain` reconciler: incoming-newer-wins, tombstone-wins,
    true-conflict copy, sequential-edit NOT flagged, same-mutation-id dedup,
    equal-timestamp higher-version tie-break — all pass.
  - AC-14 — `sync/app`: `TestPush_CrossAccount_SetCreateRejected` passes (forged
    `set.create` rejected, victim Set untouched).
  - AC-02/04 — `library/domain`: blank Set name rejected, all-blank Sides rejected,
    single non-blank Side accepted.
  - Server binary builds and boots; reaches the DB-ping step and exits only
    because no Postgres is reachable here (not a code defect).
- **Integration (Docker-backed) — DEFERRED, required CI gate:** the
  `//go:build integration` testcontainers tier (AC-07/AC-11/AC-14 round-trips
  against real Postgres) did not run — no Docker/Postgres in this env and
  `golang-migrate/v4` + `testcontainers-go` are not yet in `go.mod`. **Before
  merge/deploy:** add those deps and run `go test -tags integration ./tests/...`
  with a Docker daemon; confirm green.
- **Mobile e2e (device farm) — DEFERRED:** out of local scope; component/boot
  tests cover the UI ACs here.

## Operational notes

- **Migrations:** `000001`–`000009` (golang-migrate, sequential) applied on
  deploy; each reverts via paired `.down.sql` (`migrate down`).
- **Config:** `DATABASE_URL` (Postgres) + `JWT_SECRET` required; server pings DB
  on boot. Rate limiting (token-bucket, `429`) on the 5 creation/contract endpoints.
- **Rollback:** `migrate down` + redeploy prior build; client degrades to
  local-only if backend unavailable.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
