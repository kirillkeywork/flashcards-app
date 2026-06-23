---
feature: flashcards-app
reviewer: "Kirill Kotelenets (independent re-review gate)"
date: "2026-06-17"
supersedes: review-2026-06-17.md
verdict: "PASS (with pre-ship condition)"
---

# Re-review record — flashcards-app (2026-06-17)

Independent, clean-context re-review of the fix loop that followed
`review-2026-06-17.md` (CHANGES REQUESTED, 16 findings, all dispositioned
**Fix now**). The reviewer re-read spec §5 / sad §6 / contracts / ADRs itself and
verified each finding against the actual code + tests, ran the suites, and
scanned for regressions.

## Scope (the fix surface)

- `git diff 991a08e..HEAD` — three fix commits:
  - `33f61b6` backend AC-07 / AC-14 / AC-09 (sync + sharing)
  - `66014fb` mobile app shell + AC-05/06/12/13/15/16
  - `ba24fc8` platform rate limiter (review #16)

## Verdict: PASS — all 16 findings resolved, no regressions

| # | AC | Status | Evidence |
|---|----|--------|----------|
| 1 | UI shell / 12 | RESOLVED | `mobile/lib/main.dart` real `FlashcardsApp`/`GuestHome` shell; `mobile/test/widget_test.dart` asserts Library, not counter |
| 2 | AC-13 | RESOLVED | `sync_dispatcher.dart` guest `AccountRequiredError` before dequeue; `account_required_notice.dart` + tests |
| 3 | AC-06 | RESOLVED | `review_session_screen.dart` distinct "no Cards yet" + Add Cards; test asserts no "Session complete!" |
| 4 | AC-05 | RESOLVED | `review_session_screen_test.dart` taps flip, asserts back reveal + `onMark` fires |
| 5 | AC-15 | RESOLVED | `set_detail_screen.dart` confirm dialog gates `onDelete`; test covers cancel + confirm |
| 6 | AC-16 | RESOLVED | `mobile/test/ads_free_test.dart` scans pubspec.lock for 10 ad SDKs |
| 7 | AC-07 | RESOLVED (code) | `sync_integration_test.go` LWW reads back active version (no inert `_ = results`) |
| 8 | AC-07 | RESOLVED (code) | tie-break runs 10× asserting a reproducible single conflict copy |
| 9 | AC-11 | RESOLVED (code) | `sharing_security_integration_test.go` source-delete-then-recipient-copy-survives |
| 10 | AC-09 | RESOLVED | `cmd/server/main.go` wires `Sets` into PreviewShareLinkUseCase; builds clean |
| 11 | AC-14 | RESOLVED | `push.go` applySetCreate rejects forged id via FindByIDAnyLearner; unit test asserts victim untouched |
| 12 | AC-14 | RESOLVED (code) | integration set.create-hijack test asserts rejected_not_owned + owner preserved |
| 13 | AC-07 | RESOLVED | `push.go` cardStateFrom loads sides into Snapshot; unit test asserts losing content preserved |
| 14 | AC-07 | RESOLVED | `reconciler.go` version-divergence concurrency (wall-clock free); sequential edit correctly not flagged; cross-batch test green |
| 15 | AC-07 | RESOLVED (code) | real-DB populated-copy integration test via repos |
| 16 | §6.1 / contract | RESOLVED | `platform/middleware/rate_limit.go` token-bucket + 429; wired on 5 contract endpoints (`router.go`); unit tests green |

Reviewer regression scan: **clean** — reconciler branches verified correct;
dead `HasConcurrentEdit` removed with no dangling refs; `applyCardDelete` does not
emit a spurious conflict copy; snapshot captures the losing (device A) content
because `cardStateFrom` runs before the winning upsert; `pull_test.go` fake
updated for the new interface method. Backend unit suite + 47 mobile tests pass.

## Pre-ship condition (must clear before `/sdd:ship`)

**The DB-backed integration tier is code-correct but UNVERIFIED here.** It is
`//go:build integration` (testcontainers) and additionally cannot compile in this
environment because `golang-migrate` / `testcontainers` are absent from `go.mod`
offline. Findings #7, #8, #9, #12, #15 assert real outcomes in the test code but
have not executed. Before ship:

1. Add `golang-migrate/v4` + `testcontainers-go` to `go.mod`.
2. Run `go test -tags integration ./tests/...` with a Docker daemon and confirm
   green — this is the test-plan's required tier for AC-07/AC-11/AC-14 (LWW,
   tombstone, FK/cascade, conflict-snapshot round-trip).
3. Run the mobile e2e-through-UI suite on the device farm (test-plan §CI) — out
   of local scope; component/boot tests cover the UI ACs here.

## Note (non-blocking, not a finding)

`set.update` / `set.create` have no version-guarded LWW (only cards do). Under
received-time LWW this is mostly correct; the only gap is the equal-timestamp
(same-batch) version tie-break for Sets. Low severity; logged for a future pass.
