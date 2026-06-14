---
id: T12
title: "Backend app — sharing use-cases (create-link, revoke-link, preview-token, accept-fork)"
layer: "app"
deps: ["T08", "T09"]
acs: ["AC-09", "AC-10", "AC-11", "AC-11b"]
files_hint:
  - "backend/sharing/app/"
owner: "Backend Lead"
estimate: "M"
status: "todo"
---

# T12 — Backend app — sharing use-cases (create-link, revoke-link, preview-token, accept-fork)

## Why

Derives from [sad.md §6 "Accept shared Set" and "Share link lifecycle" flows](../sad.md),
[openapi.yaml sharing endpoints](../contracts/openapi.yaml), [ADR-0009](../adr/0009-unguessable-capability-tokens-for-share-links.md),
and [spec §5 AC-09–AC-11b](../spec.md). The sharing app layer orchestrates all four sharing
operations; the critical invariant is that `AcceptFork` produces an independent copy — the
Recipient's edits and the Owner's deletion must never propagate to each other (AC-10, AC-11).

## What

Create `backend/sharing/app/`:

- `create_link.go` — `CreateLinkUseCase.Execute(ctx, setID, ownerLearnerID UUID) (ShareLinkCreated, error)`:
  Verify Owner owns the Set (`SetRepository.FindByID` — returns 404 if not found or not owned, AC-14).
  `GenerateCapabilityToken()` → `ShareLinkRepository.Create(hash)`. Return plain token **once**
  (never stored). Returns `ShareLinkCreated` as per openapi.yaml schema.
- `revoke_link.go` — `RevokeLinkUseCase.Execute(ctx, setID, linkID, ownerLearnerID UUID) error`:
  `ShareLinkRepository.FindBySet` → ownership check → `Revoke`. Existing Recipient copies unaffected
  (independence guaranteed by copy-on-accept, no FK cascade from share_links to sets copies).
- `preview_token.go` — `PreviewTokenUseCase.Execute(ctx, plainToken string) (ShareLinkPreview, error)`:
  SHA-256 hash the plain token → `FindByTokenHash` → if not found or revoked → `ErrTokenNotFound`
  (same error for both cases — no existence signal per AC-11b). Count live cards on source Set.
  Returns `{set_name, card_count}`.
- `accept_fork.go` — `AcceptForkUseCase.Execute(ctx, plainToken string, recipientLearnerID UUID, recipientSetID UUID, idempotencyKey UUID) (AcceptShareResponse, error)`:
  Preview check → `ForkRepository.Execute(ForkSpec{sourceSet, cards, sides}, recipientLearnerID)`.
  Idempotency: check `ProcessedMutationRepository.HasBeenProcessed(idempotencyKey)`; if already done,
  return the stored forked data. Returns full `AcceptShareResponse` for client store hydration.

## Definition of Done

- [ ] Integration test: `CreateLink` → `PreviewToken` returns Set name + card count
- [ ] Integration test: `AcceptFork` → Recipient library contains independent copy; source Set row unchanged (AC-09, AC-10)
- [ ] Integration test: Owner deletes source Set → Recipient copy still present (AC-11)
- [ ] `RevokeLink` → `PreviewToken` returns `ErrTokenNotFound` (404 with no existence signal, AC-11b)
- [ ] `AcceptFork` idempotency: same `idempotencyKey` twice → second call returns first result, no duplicate fork
- [ ] lint + vet clean

## Notes

Blocked by T08 (sharing + sync infra) and T09 (accounts app, for the idempotency-key check path).
The `AcceptFork` idempotency guard is critical — a mobile retry on network failure must not produce
two copies of the accepted Set in the Recipient's library.
