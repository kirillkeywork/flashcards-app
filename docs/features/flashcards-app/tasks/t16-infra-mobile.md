---
id: T16
title: "Mobile infra — local store schema + repos, API client (auth/sync/sharing), secure token storage"
layer: "infra"
deps: ["T15"]
acs: ["AC-07", "AC-08", "AC-08b", "AC-12", "AC-13"]
files_hint:
  - "mobile/infra/"
owner: "Mobile Lead"
estimate: "M"
status: "todo"
---

# T16 — Mobile infra — local store schema + repos, API client, secure token storage

## Why

Derives from [sad.md §5 mobile infra layer](../sad.md): "local store (on-device DB), backend API
client, secure token storage". The local store is the offline-first data layer — every domain write
goes here first (spec §6 NFR: local write p95 ≤100 ms). The API client serialises mutations and
handles auth headers. Secure token storage uses iOS Keychain / Android Keystore (sad §8).

## What

`mobile/infra/local_store/`:
- Schema: tables mirroring `sets`, `cards`, `sides`, `review_marks`, `mutation_queue_items`,
  `sync_checkpoint` (stores the `synced_at` timestamp from the last pull). Applied on first launch.
- `SetLocalRepo` — CRUD + soft-delete read (includes tombstones); `findAll(since:)` for UI.
- `CardLocalRepo` — CRUD + tombstone; `findBySet(setID:)`.
- `SideLocalRepo` — batch upsert per card update.
- `ReviewMarkLocalRepo` — append-only insert; `findLatest(learnerID:, cardID:)`.
- `MutationQueueRepo` — `enqueue(item)`, `dequeuePending() -> [MutationQueueItem]`,
  `markSynced(id:)`, `markFailed(id:)`.
- `SyncCheckpointRepo` — `get() -> Date?`, `set(date:)`.

`mobile/infra/api_client/`:
- `AuthAPIClient` — `register(email:password:)`, `login(email:password:)`, `refreshToken(_:)`, `logout(_:)`.
  Sends/receives `AuthTokens` shape from openapi.yaml.
- `SyncAPIClient` — `push(mutations:[Mutation], acknowledgedConflictIDs:[UUID]) async throws -> SyncPushResponse`;
  `pull(since: Date?) async throws -> SyncPullResponse`.
- `SharingAPIClient` — `createShareLink(setID:)`, `revokeShareLink(setID:linkID:)`, `listShareLinks(setID:)`,
  `previewToken(_:)`, `acceptSharedSet(token:recipientSetID:idempotencyKey:)`.
  Sends `Idempotency-Key` header on accept (openapi.yaml).

`mobile/infra/token_store/`:
- `SecureTokenStore` — stores access token + refresh token in iOS Keychain / Android Keystore.
  `save(accessToken:refreshToken:)`, `loadAccessToken() -> String?`, `loadRefreshToken() -> String?`,
  `clear()` (on logout).

## Definition of Done

- [ ] Offline round-trip: `SetLocalRepo.save` + `findAll` returns the set; tombstone included in `findAll`
- [ ] `MutationQueueRepo`: `enqueue` → `dequeuePending` returns item; `markSynced` removes it from pending
- [ ] `SyncAPIClient` serialises a `card.create` mutation to the exact JSON shape from openapi.yaml example
- [ ] `SecureTokenStore.save` followed by `loadAccessToken` returns the same token; `clear` returns nil
- [ ] Local store schema applies cleanly on fresh install; schema survives an app restart
- [ ] lint clean

## Notes

Blocked by T15 (domain types). The local store schema is independent of the backend migrations (T01)
— mobile uses whatever embedded database the ADR-0002 cross-platform framework provides (SQLite or similar).
