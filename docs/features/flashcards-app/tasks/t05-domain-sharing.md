---
id: T05
title: "Backend sharing domain — capability-token generator + copy-on-accept fork + revoke semantics"
layer: "domain"
deps: []
acs: ["AC-09", "AC-10", "AC-11", "AC-11b"]
files_hint:
  - "backend/sharing/domain/"
owner: "Backend Lead"
estimate: "S"
status: "todo"
---

# T05 — Backend sharing domain — capability-token generator + copy-on-accept fork + revoke semantics

## Why

Derives from [ADR-0009](../adr/0009-unguessable-capability-tokens-for-share-links.md) and
[spec §5 AC-09–AC-11b](../spec.md). The sharing domain owns three behaviours: generating an
unguessable capability token (only the SHA-256 hash stored), the copy-on-accept fork invariant
(Recipient gets an independent set — changes never reach the Owner's source), and revoke semantics
(revoked link → 404 without revealing existence, existing Recipient copies unaffected).

## What

Create `backend/sharing/domain/`:

- `token.go` — `GenerateCapabilityToken() (plain string, hash string, error)`.
  Generates 32 cryptographically random bytes, returns base64url plain token and its SHA-256 hex
  hash. **The plain token is never stored** (ADR-0009 hard rule).
- `share_link.go` — ShareLink entity: `id`, `setID`, `ownerLearnerID`, `tokenHash`, `status`,
  `revokedAt *time.Time`. `IsActive() bool`. `Revoke() error` — sets status to `"revoked"` and
  records `revokedAt`; returns `ErrAlreadyRevoked` if already revoked.
- `fork.go` — `ForkSpec` value object: describes the deep-copy instruction (source Set + Cards +
  Sides → new IDs for Recipient's copy). The actual DB writes happen in T08 (infra). Domain
  responsibility here: ensure `ForkSpec` carries new server-generated UUIDs for the forked Cards
  and Sides (server acts as the offline client for this online-only operation, per openapi.yaml notes).
- `errors.go` — `ErrTokenNotFound`, `ErrAlreadyRevoked`, `ErrShareLinkRevoked` (used by
  T13 handlers to return 404 without existence signal per AC-11b).

## Definition of Done

- [ ] `GenerateCapabilityToken` returns different tokens on each call; SHA-256 hash matches `plain`
- [ ] `ShareLink.Revoke()` returns `ErrAlreadyRevoked` on a second call
- [ ] `ForkSpec` assigns server-generated UUIDs distinct from the source IDs
- [ ] Unit tests; lint + vet clean; plain token not stored anywhere in domain objects

## Notes

Pure domain. Parallel-start with T02, T03, T04, T15. Hard rule: plain token must never appear in
any struct field that could be logged — only the hash is carried post-generation.
