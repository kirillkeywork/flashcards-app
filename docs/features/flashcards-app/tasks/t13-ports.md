---
id: T13
title: "Backend ports — HTTP handlers for /auth/*, /sync/push|pull, /sets/{id}/share-links, /share-links/{token}/*"
layer: "ports"
deps: ["T09", "T10", "T11", "T12"]
acs: ["AC-01", "AC-02", "AC-03", "AC-04", "AC-07", "AC-08", "AC-08b", "AC-09", "AC-10", "AC-11", "AC-11b", "AC-12", "AC-13", "AC-13b", "AC-14", "AC-15"]
files_hint:
  - "backend/platform/ports/"
  - "backend/accounts/ports/"
  - "backend/sync/ports/"
  - "backend/sharing/ports/"
owner: "Backend Lead"
estimate: "M"
status: "todo"
---

# T13 — Backend ports — HTTP handlers for all API endpoints

## Why

Derives from [openapi.yaml](../contracts/openapi.yaml) (all 11 endpoints), [sad.md §5 ports layer](../sad.md),
and [sad.md §8 crosscutting — error handling, input handling, rate limiting](../sad.md). The ports
layer translates HTTP requests into use-case calls and maps domain errors to the JSON error envelope
defined in openapi.yaml (`Error` schema: `code`, `message`, optional `details`).

## What

One handler per `operationId` from openapi.yaml:

**Auth (`backend/accounts/ports/`):**
- `POST /api/v1/auth/register` → `RegisterUseCase`; 201/409/422/429
- `POST /api/v1/auth/login` → `LoginUseCase`; 200/401/429
- `POST /api/v1/auth/token/refresh` → `RefreshUseCase`; 200/401
- `POST /api/v1/auth/logout` → `LogoutUseCase`; 204/401

**Sync (`backend/sync/ports/`):**
- `POST /api/v1/sync/push` → `PushProcessor`; 200/401/422/429
- `GET /api/v1/sync/pull` → `PullUseCase`; 200/401 (optional `since` query param)

**Sharing (`backend/sharing/ports/`):**
- `POST /api/v1/sets/{set_id}/share-links` → `CreateLinkUseCase`; 201/401/404/429
- `GET /api/v1/sets/{set_id}/share-links` → `ListShareLinksUseCase` (cursor-paginated); 200/401/404
- `DELETE /api/v1/sets/{set_id}/share-links/{link_id}` → `RevokeLinkUseCase`; 204/401/404/409
- `GET /api/v1/share-links/{token}` → `PreviewTokenUseCase`; 200/404 (no auth)
- `POST /api/v1/share-links/{token}/accept` → `AcceptForkUseCase`; 201/401/404/409/429

**Error mapping rules** (domain error → HTTP code + `code` string):
- `ErrNotOwned` / `ErrSetNotFound` / `ErrTokenNotFound` → 404 (existence hidden, AC-14, AC-11b)
- `ErrSetNameBlank` / `ErrAllSidesBlank` → 422 `rejected_validation`
- `ErrEmailAlreadyRegistered` → 409
- `ErrAlreadyRevoked` → 409
- Unauthenticated → 401 `auth.token_expired`
- Rate-limit → 429 `rate_limit.exceeded`

**Input handling:** Card/Set text is treated as data; escape on render (not here — here it is stored
as-is per sad §8); **never log `content` or `password` fields** (spec §6.1).

## Definition of Done

- [ ] HTTP-level tests for each endpoint: correct status code and `code` field per openapi.yaml examples
- [ ] `GET /api/v1/sync/pull` without `since` returns full snapshot; with `since` returns delta
- [ ] `GET /api/v1/share-links/{token}` returns 404 for both invalid and revoked tokens (no distinction, AC-11b)
- [ ] `POST /api/v1/sync/push` with cross-account mutation returns `rejected_not_owned` (AC-14)
- [ ] `POST /api/v1/share-links/{token}/accept` is idempotent on repeated `Idempotency-Key`
- [ ] No `content` or `password` field appears in any log line
- [ ] lint + vet clean

## Notes

Blocked by all four app-layer tasks (T09–T12). The `previewSharedSet` endpoint requires `security: []`
(no bearer token) — wire accordingly in the auth middleware (T14).
