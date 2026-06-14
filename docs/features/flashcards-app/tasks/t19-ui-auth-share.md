---
id: T19
title: "Mobile UI — Auth screens, share-link flow (create/accept/preview), conflict-copy notification + restore action"
layer: "ui"
deps: ["T17"]
acs: ["AC-07", "AC-09", "AC-10", "AC-11b", "AC-13", "AC-13b"]
files_hint:
  - "mobile/ui/auth/"
  - "mobile/ui/sharing/"
  - "mobile/ui/conflicts/"
owner: "Mobile Lead"
estimate: "M"
status: "todo"
---

# T19 — Mobile UI — Auth screens, share-link flow, conflict-copy notification + restore action

## Why

Derives from [sad.md §5 mobile ui layer](../sad.md) and [spec §5 AC-07, AC-09–AC-11b, AC-13, AC-13b](../spec.md).
These screens handle the second tier of mobile UI: identity (register/login) and the social
features (share and accept a Set, manage share links, recover a conflict copy). Authentication is
the gateway to sync and sharing.

## What

`mobile/ui/auth/`:
- **RegisterScreen** — email + password inputs; calls `RegisterUseCase`. On success, immediately
  calls `GuestImportUseCase` to migrate local Guest data (AC-13b). Shows progress indicator during
  import. Error states: 409 email-already-registered, 422 validation error.
- **LoginScreen** — email + password; calls `LoginUseCase`. On success triggers initial `PullUseCase`
  (sync/pull full snapshot → AC-08).
- **LogoutButton** — available from profile/settings; calls `LogoutUseCase` + clears `SecureTokenStore`.

`mobile/ui/sharing/`:
- **ShareLinkSheet** — triggered from Set detail; calls `CreateLinkUseCase` → shows share URL for
  the OS share sheet. Lists existing share links (active / revoked). "Revoke" action calls
  `RevokeLinkUseCase` with confirmation.
- **AcceptShareScreen** — opened when the app handles a share URL deep link. Calls
  `PreviewTokenUseCase` → shows Set name and card count before accepting. "Add to my library" button
  calls `AcceptForkUseCase`; on success navigates to the new Set in LibraryScreen. Shows 404 error
  without revealing Set existence for invalid or revoked links (AC-11b). Requires authentication;
  Guest sees a prompt to register first.
- The accepted Set appears as an independent copy — Recipient edits do not affect the Owner (AC-10);
  Owner's subsequent deletion of their source Set does not cascade (AC-11).

`mobile/ui/conflicts/`:
- **ConflictNotificationBanner** — appears when `ConflictNotificationService` emits a new conflict
  notice. Shows the Card ID and date. "Restore previous version" action opens the **ConflictRestoreSheet**
  showing the `snapshot` content (sides text) and a "Restore" button that calls `CreateCardUseCase`
  (or `UpdateCardUseCase`) with the snapshot content — re-enqueues a mutation with the losing-version
  content. Acknowledges the conflict copy via `acknowledgeConflict(id:)` (AC-07).

## Definition of Done

- [ ] `RegisterScreen`: successful registration with Guest data → `GuestImportUseCase` called → formerly-local Sets appear in library (AC-13b)
- [ ] `AcceptShareScreen`: valid token → preview shown → accepted Set in library as independent copy (AC-09)
- [ ] `AcceptShareScreen`: revoked or invalid token → "link no longer valid" message; no Set existence revealed (AC-11b)
- [ ] Share-link revocation from `ShareLinkSheet` → previously accepted copies unaffected (AC-11)
- [ ] Conflict notification shown after a conflicted push; restore action re-queues the losing version (AC-07)
- [ ] lint clean; deep-link routing tested with both valid and expired tokens

## Notes

Blocked by T17 (app layer). Parallel with T18 (non-overlapping `files_hint`). Deep-link routing
configuration (URL scheme / universal links) must be set up in the app manifest alongside this task.
