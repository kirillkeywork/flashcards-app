---
id: T14
title: "Backend wiring — router, bearer-auth middleware, rate-limiter, structured logging, scheduled cleanup job"
layer: "wiring"
deps: ["T13"]
acs: ["AC-15", "AC-16"]
files_hint:
  - "backend/platform/"
  - "backend/cmd/"
owner: "Backend Lead"
estimate: "M"
status: "todo"
---

# T14 — Backend wiring — router, bearer-auth middleware, rate-limiter, structured logging, scheduled cleanup job

## Why

Derives from [sad.md §5 platform layer](../sad.md), [sad.md §7 deployment view](../sad.md),
[sad.md §8 crosscutting concepts](../sad.md), and [ADR-0006](../adr/0006-token-based-authentication.md)
(bearer token validated at the API edge). Wiring is the composition root — it brings all modules
together into a runnable service, adds the cross-cutting concerns, and implements the scheduled job
that enforces deletion permanence (spec AC-15) and conflict-copy retention limits (data-model.md).

## What

`backend/platform/`:
- `router.go` — registers all routes from T13 under `/api/v1/`; applies middleware stack.
- `auth_middleware.go` — extracts and validates the bearer JWT on every request except the three
  `security: []` endpoints (`/auth/register`, `/auth/login`, `/auth/token/refresh`,
  `/share-links/{token}` preview). Injects `learnerID` into context. Returns 401 on missing/expired token.
- `rate_limit_middleware.go` — per-authenticated-account creation limit per minute + per-free-account
  storage cap (spec §6.1). Returns 429 `rate_limit.exceeded`.
- `logging_middleware.go` — structured logging with `module=<name>` field (sad §8). **Never log
  request body fields `content`, `password`, `sides[*].content`** (spec §6.1 confidential data).
- `error_middleware.go` — catches unhandled panics; maps unexpected errors to 500.

`backend/cmd/`:
- `main.go` — wires DI graph (repos → use-cases → handlers → router); starts HTTP server.
- `cleanup_job.go` — in-process scheduled job (sad §7): runs on a configurable interval.
  Calls `SetRepository.DeletePermanentTombstones(before)` and `ConflictCopyRepository.DeleteExpired(before)`
  where `before = now() - recovery_window`. This enforces AC-15 ("deletion stays recoverable for a
  limited window then becomes permanent") and conflict-copy purge (data-model.md `purge_after`).

## Definition of Done

- [ ] Service starts and responds to `GET /api/v1/sync/pull` with a valid bearer token
- [ ] Auth middleware returns 401 for a missing token on a protected route
- [ ] `previewSharedSet` responds 200 without a token (no-auth endpoint)
- [ ] Rate-limit middleware returns 429 after the configured creation threshold
- [ ] Cleanup job integration test: tombstones older than recovery window are deleted; newer ones kept
- [ ] No `content` or `password` field appears in structured log output
- [ ] lint + vet clean

## Notes

Blocked by T13 (all handlers must exist before wiring). AC-16 (no ads) is enforced at build time —
no ad SDK in the dependency tree (verified by `go mod graph` or equivalent). The cleanup job must not
delete conflict copies that are within `purge_after`, and must not delete tombstones within the
recovery window.
