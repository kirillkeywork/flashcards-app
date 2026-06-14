---
id: T09
title: "Backend app — accounts use-cases (register, login, refresh, logout, guest-import)"
layer: "app"
deps: ["T06", "T07", "T08"]
acs: ["AC-12", "AC-13", "AC-13b"]
files_hint:
  - "backend/accounts/app/"
owner: "Backend Lead"
estimate: "M"
status: "todo"
---

# T09 — Backend app — accounts use-cases (register, login, refresh, logout, guest-import)

## Why

Derives from [sad.md §5](../sad.md) (accounts module, app layer), [ADR-0006](../adr/0006-token-based-authentication.md),
and [spec §5 AC-12, AC-13, AC-13b](../spec.md). The accounts app layer orchestrates registration,
authentication, token lifecycle, and — critically — the guest-import flow where locally-created Guest
Sets and Cards are merged into a new Learner account on registration (AC-13b).

## What

Create `backend/accounts/app/`:

- `register.go` — `RegisterUseCase.Execute(ctx, email, password string) (AuthTokens, error)`:
  hash password → `LearnerRepository.Create` → issue access token (JWT) + refresh token → `RefreshTokenRepository.Create`.
  Returns `ErrEmailAlreadyRegistered` on duplicate. Rate-limited at the ports layer (T13).
- `login.go` — `LoginUseCase.Execute(ctx, email, password string) (AuthTokens, error)`:
  `FindByEmail` → `CheckPassword` → issue token pair. Returns `ErrInvalidCredentials` on any mismatch
  (no email-existence signal).
- `refresh.go` — `RefreshUseCase.Execute(ctx, refreshToken string) (AuthTokens, error)`:
  SHA-256 hash the token → `FindByHash` → check `IsValid()` → issue new access token. Does NOT
  rotate the refresh token (short-lived JWT is the primary security gate; refresh TTL is long).
- `logout.go` — `LogoutUseCase.Execute(ctx, refreshToken string) error`:
  SHA-256 hash → `RevokeByHash`.
- `guest_import.go` — `GuestImportUseCase.Execute(ctx, learnerID UUID, mutations []Mutation) error`:
  Called immediately after registration (two-step flow per openapi.yaml `registerLearner` description).
  Passes the Guest's queued mutations through the sync/push processor (T10) under the new learner ID.
  Depends on the sync app layer — import this via interface to avoid a circular package dep.

## Definition of Done

- [ ] Integration test: `Register` → `Login` → `Refresh` → `Logout` round-trip; token is invalid after logout
- [ ] `Login` returns `ErrInvalidCredentials` for both wrong email and wrong password (no existence signal)
- [ ] `Register` returns `ErrEmailAlreadyRegistered` on duplicate email
- [ ] `GuestImport` integration test: local Set + Card mutations uploaded → Set visible in Learner's library
- [ ] No password or Card/Set text logged at any point
- [ ] lint + vet clean

## Notes

Blocked by T06, T07 (SetRepository needed for GuestImport), T08 (sync infra for mutation queue drain).
The guest-import path (AC-13b) is the highest-risk accounts flow — local data loss here is
unrecoverable from the user's perspective.
