---
id: T06
title: "Backend infra — accounts repos (learners + refresh_tokens)"
layer: "infra"
deps: ["T01", "T02"]
acs: ["AC-12", "AC-13b"]
files_hint:
  - "backend/accounts/infra/"
owner: "Backend Lead"
estimate: "S"
status: "todo"
---

# T06 — Backend infra — accounts repos (learners + refresh_tokens)

## Why

Derives from [sad.md §5](../sad.md) (accounts module, infra layer) and [data-model.md](../data-model.md)
(`learners` + `refresh_tokens` tables). The accounts infra layer provides the repository interfaces
the app-layer use-cases (T09) call, backed by PostgreSQL queries against the schema promoted in T01.

## What

Create `backend/accounts/infra/`:

- `learner_repo.go` — `LearnerRepository` interface + PostgreSQL implementation:
  - `Create(ctx, learner) error` — inserts with server-generated UUID
  - `FindByEmail(ctx, email) (Learner, error)` — uses `learners_email_uq` index
  - `FindByID(ctx, id) (Learner, error)`
- `refresh_token_repo.go` — `RefreshTokenRepository` interface + PostgreSQL implementation:
  - `Create(ctx, token) error`
  - `FindByHash(ctx, hash) (RefreshToken, error)` — uses `refresh_tokens_token_hash_uq` index
  - `RevokeByHash(ctx, hash) error` — sets `revoked_at = now()`
  - `RevokeAllForLearner(ctx, learnerID) error` — uses `idx_refresh_tokens_learner_id`

## Definition of Done

- [ ] SQL round-trip test: `Create` + `FindByEmail` returns the same learner
- [ ] SQL round-trip test: token `Create` + `FindByHash` + `RevokeByHash` — `IsValid()` false after revoke
- [ ] `RevokeAllForLearner` revokes all tokens for a learner; tokens for other learners unaffected
- [ ] Tests use `@example.test` email fixture (`NewLearner` helper from data-model.md §Test fixtures)
- [ ] lint + vet clean

## Notes

Blocked by T01 (schema) and T02 (domain types). Tests require a live PostgreSQL test database
(per project convention — no mocks; sad §11 risk: "mocked tests masked prod migration failure").
