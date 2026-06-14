---
status: Draft
owner: "Backend Lead"
reviewers: ["Tech Lead", "Security Lead"]
updated_at: "2026-06-14"
feature_size: XL
---

# API sync report — flashcards-app

Contract: `contracts/openapi.yaml` v0.1.0  
Sources: `data-model.md` · `sad.md` §6 · `spec.md` §4/§5

> Size M+ (full surface). No `.size` file found; `sad.md` frontmatter `feature_size: XL` used.
> Run `/sdd:classify-size flashcards-app` to create `.size` and formally record the classification.

---

## Section A — field-origins table

One row per `(operation, schema_field)` pair. Every field must trace to a source.

| schema_path | origin | confidence |
|---|---|---|
| `RegisterRequest.email` | `data-model.md → learners.email (VARCHAR 255, UNIQUE)` | high |
| `RegisterRequest.password` | `data-model.md → learners.password_hash` (plain → bcrypt); maxLength 72 = bcrypt limit | high |
| `LoginRequest.email` | `data-model.md → learners.email` | high |
| `AuthTokens.access_token` | `sad.md §4 ADR-0006 (bearer JWT)` | high |
| `AuthTokens.refresh_token` | `data-model.md → refresh_tokens.token_hash` (opaque plain form) | high |
| `AuthTokens.access_token_expires_at` | `data-model.md → refresh_tokens.expires_at` | high |
| `RefreshRequest.refresh_token` | `data-model.md → refresh_tokens.token_hash` | high |
| `LogoutRequest.refresh_token` | `data-model.md → refresh_tokens.token_hash` | high |
| `SyncPushRequest.mutations` | `sad.md §6 sync reconciliation + offline delete propagation flows` | high |
| `SyncPushRequest.acknowledged_conflict_ids` | `data-model.md → conflict_copies.id`; no §6 sequence for acknowledgement — **sequence gap** (see Section B, point 4) | medium |
| `Mutation.id` | `data-model.md → processed_mutations.id (PK, client-gen)` | high |
| `Mutation.type` | `spec.md §4 US-01/02/03/07 + sad.md §6 sequences (set/card/mark flows)` | high |
| `Mutation.occurred_at` | `sad.md §6 (offline flows — client-local timestamp)`; no data-model column — informational field | medium |
| `SetCreatePayload.set_id` | `data-model.md → sets.id (client-generated, ADR-0008)` | high |
| `SetCreatePayload.name` | `data-model.md → sets.name (VARCHAR 255)` | high |
| `SetCreatePayload.version` | `data-model.md → sets.version (BIGINT)` | high |
| `SetDeletePayload.set_id` | `data-model.md → sets.id` | high |
| `SetDeletePayload.version` | `data-model.md → sets.version` | high |
| `CardCreatePayload.card_id` | `data-model.md → cards.id (client-generated, ADR-0008)` | high |
| `CardCreatePayload.set_id` | `data-model.md → cards.set_id (FK → sets)` | high |
| `CardCreatePayload.position` | `data-model.md → cards.position (INT)` | high |
| `CardCreatePayload.version` | `data-model.md → cards.version (BIGINT)` | high |
| `CardCreatePayload.sides` | `data-model.md → sides (1–2 sides per card; AC-02 ≥1 non-blank)` | high |
| `CardDeletePayload.set_id` | `data-model.md → cards.set_id`; included for ownership check without extra join — not strictly a data field but a derivation of the ownership index `idx_cards_learner_id` | medium |
| `ReviewMarkCreatePayload.mark_id` | `data-model.md → review_marks.id (client-generated)` | high |
| `ReviewMarkCreatePayload.card_id` | `data-model.md → review_marks.card_id` | high |
| `ReviewMarkCreatePayload.known` | `data-model.md → review_marks.known (BOOLEAN, AC-05)` | high |
| `SideInput.id` | `data-model.md → sides.id (client-generated)` | high |
| `SideInput.position` | `data-model.md → sides.position (SMALLINT, enum 1/2)` | high |
| `SideInput.content` | `data-model.md → sides.content (TEXT)` | high |
| `MutationResult.status` | `sad.md §6 reconciliation/tombstone/ownership/validation alt-branches` | high |
| `MutationResult.validation_error` | `sad.md §6 Card creation / Set creation alt-branch (blank sides / blank name)` | high |
| `SyncPullResponse.sets` | `data-model.md → sets; sad.md §6 initial sync (AC-08)` | high |
| `SyncPullResponse.cards` | `data-model.md → cards` | high |
| `SyncPullResponse.sides` | `data-model.md → sides` | high |
| `SyncPullResponse.conflict_copies` | `data-model.md → conflict_copies; AC-07` | high |
| `SyncPullResponse.synced_at` | `Derived (sync checkpoint convention)`; no data-model column | medium |
| `Set.deleted_at` | `data-model.md → sets.deleted_at (TIMESTAMPTZ, nullable, ADR-0010)` | high |
| `Card.deleted_at` | `data-model.md → cards.deleted_at (TIMESTAMPTZ, nullable, ADR-0010)` | high |
| `Card.learner_id` | `data-model.md → cards.learner_id (denormalized FK)` | high |
| `ConflictCopy.snapshot` | `data-model.md → conflict_copies.snapshot (JSONB)` | high |
| `ConflictCopy.purge_after` | `data-model.md → conflict_copies.purge_after` | high |
| `ReviewMark.created_at` | `data-model.md → review_marks.created_at — serves as mark timestamp (append-only)` | high |
| `ShareLinkCreated.token` | `ADR-0009 (plain capability token; hash stored in share_links.token_hash)` | high |
| `ShareLink.status` | `data-model.md → share_links.status (VARCHAR 10, enum active/revoked)` | high |
| `ShareLink.revoked_at` | `data-model.md → share_links.revoked_at (TIMESTAMPTZ, nullable)` | high |
| `ShareLinkPreview.set_name` | `data-model.md → sets.name via share_links.set_id FK` | high |
| `ShareLinkPreview.card_count` | `Derived — COUNT of live cards for the Set; no data-model column` | medium |
| `AcceptShareRequest.recipient_set_id` | `data-model.md → sets.id (client-generated, ADR-0008); forked Set identifier` | high |
| `AcceptShareResponse.set` | `data-model.md → sets (deep-copied under recipient learner_id)` | high |
| `AcceptShareResponse.cards` | `data-model.md → cards (deep-copied under recipient learner_id)` | high |
| `AcceptShareResponse.cards[].id` | `Server-generated UUID for fork (ADR-0008 covers client-gen for normal offline creates; fork is an online server-side operation — server generates here)` | medium |

---

## Section B — drift findings (4-point checklist)

### 1. Endpoint ↔ data-model *(core)* — ✓

Every endpoint reads or writes ≥1 entity in `data-model.md`:

| Endpoint | Entities touched |
|---|---|
| `POST /auth/register` | `learners`, `refresh_tokens` |
| `POST /auth/login` | `learners` (verify), `refresh_tokens` (create) |
| `POST /auth/token/refresh` | `refresh_tokens` |
| `POST /auth/logout` | `refresh_tokens` (revoke) |
| `POST /sync/push` | `processed_mutations`, `sets`, `cards`, `sides`, `review_marks`, `conflict_copies` |
| `GET /sync/pull` | `sets`, `cards`, `sides`, `conflict_copies` |
| `POST /sets/{set_id}/share-links` | `share_links`, `sets` (ownership check) |
| `GET /sets/{set_id}/share-links` | `share_links`, `sets` (ownership check) |
| `DELETE /sets/{set_id}/share-links/{link_id}` | `share_links` |
| `GET /share-links/{token}` | `share_links`, `sets` (preview name + card count) |
| `POST /share-links/{token}/accept` | `share_links` (validate), `sets`, `cards`, `sides` (fork) |

### 2. Error code ↔ repo error definitions *(core)* — Note (not a failure)

No error registry exists yet — this is a greenfield repo. Error codes in the contract are the
**proposal**; reconcile them against the repo's error-definition form (constants file, sentinel
module, or generated table) once it is established. Proposed codes:

| Code | Endpoint(s) | Source |
|---|---|---|
| `auth.email_already_registered` | `POST /auth/register` | 409 branch in register flow |
| `auth.invalid_input` | `POST /auth/register` | 422 validation branch |
| `auth.invalid_credentials` | `POST /auth/login` | alt-branch: wrong email/password |
| `auth.refresh_token_invalid` | `POST /auth/token/refresh` | refresh token expired/revoked/not-found |
| `auth.token_expired` | All authenticated endpoints (401) | ADR-0006 short-lived tokens |
| `rate_limit.exceeded` | All write endpoints (429) | spec §6.1 per-account rate limit |
| `sync.invalid_mutation` | `POST /sync/push` | Malformed request body |
| `set.not_found` | `/sets/{set_id}/share-links`, sync/push ownership | AC-14 existence hidden |
| `card.not_found` | sync/push ownership rejection | AC-14 existence hidden |
| `share.not_found` | `DELETE /sets/{set_id}/share-links/{link_id}` | Link not found or not owned |
| `share.already_revoked` | `DELETE` revoke | Idempotency: already revoked |
| `share.token_not_found` | `GET /share-links/{token}`, `POST /accept` | AC-11b: invalid or revoked, no distinction |
| `share.idempotency_conflict` | `POST /accept` 409 | Idempotency-Key reuse with different body |

### 3. Validation ↔ constraint *(core)* — ✓

| Field | Contract | Data model | Match? |
|---|---|---|---|
| `learners.email` | `maxLength: 255, format: email` | `VARCHAR(255) NOT NULL UNIQUE` | ✓ |
| `learners.password_hash` (input: password) | `minLength: 8, maxLength: 72` | `VARCHAR(255) NOT NULL` — 72 = bcrypt input limit | ✓ |
| `sets.name` | `maxLength: 255` | `VARCHAR(255) NOT NULL` | ✓ |
| `sets.version` | `format: int64` | `BIGINT` | ✓ |
| `cards.version` | `format: int64` | `BIGINT` | ✓ |
| `cards.position` | `integer, minimum: 0` | `INT NOT NULL DEFAULT 0` | ✓ |
| `sides.position` | `enum: [1, 2]` | `SMALLINT NOT NULL; UNIQUE(card_id, position)` | ✓ |
| `sides.content` | `type: string` (no maxLength) | `TEXT NOT NULL` — no length cap in model | ✓ |
| `share_links.status` | `enum: [active, revoked]` | `VARCHAR(10) NOT NULL DEFAULT 'active'; app-layer enum` | ✓ |
| `share_links.token_hash` | Not exposed (server hashes internally) | `VARCHAR(255) NOT NULL UNIQUE` | ✓ |
| `refresh_tokens.token_hash` | Not exposed (server hashes internally) | `VARCHAR(255) NOT NULL UNIQUE` | ✓ |
| `review_marks.known` | `type: boolean` | `BOOLEAN NOT NULL` | ✓ |

### 4. OpenAPI ↔ sequence *(supporting)* — ✓ with one gap flagged

Every `sad.md` §6 `alt`/`else` branch has a corresponding response:

| Flow | alt-branch | Contract response |
|---|---|---|
| Card creation | `alt all Sides are blank (AC-02)` | `MutationResult.status = rejected_validation` + `validation_error.code` |
| Set creation | `alt name is blank or only whitespace (AC-04)` | `MutationResult.status = rejected_validation` + `validation_error.code` |
| Sync reconciliation | `alt no concurrent edit` | `MutationResult.status = applied` |
| Sync reconciliation | `else concurrent edit` | `MutationResult.status = applied` + `conflict_copies[]` populated (AC-07) |
| Offline delete propagation | `alt tombstone is newer (AC-08b)` | `MutationResult.status = skipped_tombstone_wins` |
| Offline delete propagation | `else stale mutation newer` | `MutationResult.status = applied` |
| Idempotency check | implicit (processed_mutations PK lookup) | `MutationResult.status = skipped_duplicate` |
| Edit/delete own content | `alt requesting learner-id does not match (AC-14)` | `MutationResult.status = rejected_not_owned` |
| Edit/delete own content | `else ownership confirmed → edit` | `MutationResult.status = applied` |
| Edit/delete own content | `else ownership confirmed → delete (tombstone)` | `MutationResult.status = applied` |
| Accept shared Set | `token valid` | `201 AcceptShareResponse` |
| Accept shared Set | `token revoked (AC-11b)` | `404 share.token_not_found` |
| Accept shared Set | `Recipient edits their copy (AC-10)` | Subsequent `card.update` mutation in sync/push — handled by ownership check confirming the Recipient's learner_id owns the forked Card |
| Share link lifecycle | `create link (AC-11b)` | `201 ShareLinkCreated` |
| Share link lifecycle | `revoke link` | `204` |
| Share link lifecycle | `revoked link opened (AC-11b)` | `404 share.token_not_found` |
| Initial sync on second device | authenticate | `POST /auth/login → 200 AuthTokens` |
| Initial sync on second device | full snapshot (AC-08) | `GET /sync/pull → 200 SyncPullResponse` |
| Guest blocked | `alt Guest triggers sync/share (AC-13)` | `401 auth.token_expired` on sync/push or share endpoints |
| Guest registration | import local data (AC-13b) | `POST /auth/register → 201` then `POST /sync/push` with queued mutations |

**Sequence gap — `acknowledged_conflict_ids` / conflict copy dismissal (owner: `sequences`):**  
`SyncPushRequest.acknowledged_conflict_ids` has no corresponding §6 flow. The `sad.md` §6 flows
show conflict copies being *created* and *delivered* (AC-07), but no flow shows the Learner
dismissing a conflict notice after reviewing it. Without a dismissal mechanism, conflict copies
would re-appear on every sync/pull indefinitely. This gap belongs to the `sequences` stage.
**Resolution: Save-as-OQ, owner: sequences, due before tasks.**

**Local-only ACs (no backend endpoint required):**

| AC | Reason |
|---|---|
| AC-06 (empty Set in review) | Client-side guard; empty Set is a valid server state |
| AC-06b (single-sided Card) | Encoded in `sides` array length ≤ 2; no backend response variant |
| AC-12 (Guest creates locally) | No network call; Guest mutations stay in local store until registration |
| AC-16 (no ads in study flow) | Build-time constraint; no runtime branch to model |

---

## Open questions

| # | Question | Owner | Due | Status |
|---|---|---|---|---|
| OQ-1 | Confirm server-generated Card/Side IDs in the accept fork are acceptable given ADR-0008 (which covers offline creates). Should the Recipient pre-generate all forked IDs in the `AcceptShareRequest`? | Tech Lead | before tasks | Open |
| OQ-2 | Add a §6 sequence for conflict-copy acknowledgement/dismissal (gap identified in Section B point 4). | sequences | before tasks | Open |
| OQ-3 | Establish an error-code registry in the repo; reconcile codes above once the form (constants file, sentinel module, etc.) is decided. | Backend Lead | before implement | Open |
| OQ-4 | Confirm `GET /sync/pull?since=` checkpoint strategy: using `server_received_at` vs `updated_at` for the delta filter. `server_received_at` is only on `sets` and `cards`; `sides` use `updated_at`. Need a consistent strategy. | Backend Lead | before tasks | Open |
