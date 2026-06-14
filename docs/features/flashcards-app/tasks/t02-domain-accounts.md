---
id: T02
title: "Backend accounts domain — Learner entity + token invariants"
layer: "domain"
deps: []
acs: ["AC-12", "AC-13", "AC-13b"]
files_hint:
  - "backend/accounts/domain/"
owner: "Backend Lead"
estimate: "S"
status: "todo"
---

# T02 — Backend accounts domain — Learner entity + token invariants

## Why

Derives from [sad.md §5](../sad.md) (accounts module, domain layer) and [ADR-0006](../adr/0006-token-based-authentication.md).
The accounts domain defines the Learner aggregate root, the access-token/refresh-token value objects,
and the invariants that protect authentication correctness — password hashing, token expiry, and
revocation semantics. Downstream: T06 (infra) and T09 (app) import these types.

## What

Create `backend/accounts/domain/`:

- `learner.go` — Learner entity: `id (UUID)`, `email (string)`, `passwordHash (string)`, `createdAt`, `updatedAt`.
  Factory `NewLearner(email, passwordHash)` validates non-blank email format.
- `refresh_token.go` — RefreshToken entity: `id`, `learnerID`, `tokenHash`, `expiresAt`, `revokedAt`.
  Predicate `IsValid() bool` — returns false if `expiresAt` is past or `revokedAt` is non-nil.
- `errors.go` — domain sentinel errors: `ErrEmailBlank`, `ErrEmailInvalid`, `ErrInvalidCredentials`,
  `ErrRefreshTokenExpired`, `ErrRefreshTokenRevoked`.
- `password.go` — `HashPassword(plain string) (string, error)` wrapping bcrypt/argon2;
  `CheckPassword(plain, hash string) error`. **Never log `plain`** (spec §6.1).

No imports outside the standard library and the chosen password-hash library.

## Definition of Done

- [ ] `NewLearner` rejects blank or malformed email
- [ ] `RefreshToken.IsValid()` returns false for expired and revoked tokens
- [ ] `CheckPassword` returns `ErrInvalidCredentials` on mismatch
- [ ] Unit tests cover all invariant branches; no test uses real-looking email (use `@example.test`)
- [ ] lint + vet clean; no Card/Set text or password logged

## Notes

Pure domain — no DB, no HTTP, no framework imports. Parallel-start with T03, T04, T05, T15.
