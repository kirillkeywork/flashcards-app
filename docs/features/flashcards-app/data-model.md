---
status: Draft
owner: "Backend Lead"
reviewers: []
updated_at: "2026-06-14"
feature_size: "XL"
---

# Data model — flashcards-app

> **Conventions (confirmed, greenfield):** PostgreSQL · golang-migrate sequential
> (`000001_verb_entity.up.sql / .down.sql`) · audit columns `created_at + updated_at` on all
> tables · `deleted_at` only on tombstone tables (`sets`, `cards`) · client-generated UUIDs for
> `sets`, `cards`, `sides`, `review_marks`, `processed_mutations` (ADR-0008) · server-generated
> UUIDs for `learners`, `refresh_tokens`, `share_links`, `conflict_copies`.

## ER diagram

```mermaid
erDiagram
    learners ||--o{ refresh_tokens : "issues"
    learners ||--o{ sets : "owns"
    learners ||--o{ share_links : "creates"
    learners ||--o{ conflict_copies : "has"
    learners ||--o{ review_marks : "records"
    learners ||--o{ processed_mutations : "sent"
    sets ||--o{ cards : "contains"
    sets ||--o{ share_links : "shared via"
    cards ||--o{ sides : "has"
    cards ||--o{ conflict_copies : "conflicted as"
    cards ||--o{ review_marks : "marked in"

    learners {
        uuid id PK
        varchar email
        varchar password_hash
        varchar display_name
        timestamptz created_at
        timestamptz updated_at
    }

    refresh_tokens {
        uuid id PK
        uuid learner_id FK
        varchar token_hash
        timestamptz expires_at
        timestamptz revoked_at
        timestamptz created_at
        timestamptz updated_at
    }

    sets {
        uuid id PK
        uuid learner_id FK
        varchar name
        bigint version
        timestamptz server_received_at
        timestamptz deleted_at
        timestamptz created_at
        timestamptz updated_at
    }

    cards {
        uuid id PK
        uuid set_id FK
        uuid learner_id FK
        int position
        bigint version
        timestamptz server_received_at
        timestamptz deleted_at
        timestamptz created_at
        timestamptz updated_at
    }

    sides {
        uuid id PK
        uuid card_id FK
        smallint position
        text content
        timestamptz created_at
        timestamptz updated_at
    }

    share_links {
        uuid id PK
        uuid set_id FK
        uuid owner_learner_id FK
        varchar token_hash
        varchar status
        timestamptz revoked_at
        timestamptz created_at
        timestamptz updated_at
    }

    conflict_copies {
        uuid id PK
        uuid card_id FK
        uuid learner_id FK
        bigint card_version
        jsonb snapshot
        timestamptz purge_after
        timestamptz created_at
        timestamptz updated_at
    }

    review_marks {
        uuid id PK
        uuid learner_id FK
        uuid card_id FK
        boolean known
        timestamptz created_at
        timestamptz updated_at
    }

    processed_mutations {
        uuid id PK
        uuid learner_id FK
        timestamptz created_at
        timestamptz updated_at
    }
```

## Entities

### `learners` — aggregate root

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | UUID | PK, `DEFAULT gen_random_uuid()` | server-generated |
| `email` | VARCHAR(255) | NOT NULL, UNIQUE | login credential; uniqueness enforced at DB |
| `password_hash` | VARCHAR(255) | NOT NULL | bcrypt/argon2 hash; never log (spec §6.1) |
| `display_name` | VARCHAR(100) | NULL | optional; not collected in MVP per spec §6.1 |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |
| `updated_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |

**Aggregate root:** root.  
**Access patterns:** login by email → `UNIQUE (email)` (covers the FK lookup + login query).  
**Constraints:** UNIQUE on `email`.

---

### `refresh_tokens` — child of learners

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | UUID | PK, `DEFAULT gen_random_uuid()` | server-generated |
| `learner_id` | UUID | NOT NULL, FK → `learners(id)` | indexed below |
| `token_hash` | VARCHAR(255) | NOT NULL, UNIQUE | SHA-256 hash of the opaque refresh token; UNIQUE covers the validation lookup |
| `expires_at` | TIMESTAMPTZ | NOT NULL | hard expiry; token is invalid after this |
| `revoked_at` | TIMESTAMPTZ | NULL | set on explicit revocation (logout / account action) |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |
| `updated_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |

**Aggregate root:** `learners`.  
**Access patterns:**  
- validate token on request → UNIQUE `token_hash` index (constraint-backed)  
- revoke all tokens for a learner → `idx_refresh_tokens_learner_id` on `learner_id`  
**Constraints:** UNIQUE on `token_hash`; FK → `learners(id)`.

---

### `sets` — aggregate root

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | UUID | PK | client-generated (ADR-0008); no DEFAULT |
| `learner_id` | UUID | NOT NULL, FK → `learners(id)` | the owner; indexed below |
| `name` | VARCHAR(255) | NOT NULL | non-blank enforced at app layer (AC-04) |
| `version` | BIGINT | NOT NULL DEFAULT 0 | client-incremented on each mutation; used by LWW (ADR-0004) |
| `server_received_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | timestamp server received this version; primary LWW comparator (ADR-0004) |
| `deleted_at` | TIMESTAMPTZ | NULL | tombstone: NULL = live; non-NULL = soft-deleted (ADR-0010) |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |
| `updated_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |

**Aggregate root:** root.  
**Access patterns:**  
- fetch Learner's library → `idx_sets_learner_id` on `learner_id` (initial sync, AC-08)  
- ownership check before edit/delete → same index  
**Constraints:** FK → `learners(id)`.  
**Tombstone:** `deleted_at IS NULL` filter in all live-data queries; scheduled cleanup purges rows where `deleted_at < now() - recovery_window` (§7).

---

### `cards` — child of sets

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | UUID | PK | client-generated (ADR-0008); no DEFAULT |
| `set_id` | UUID | NOT NULL, FK → `sets(id)` | indexed below |
| `learner_id` | UUID | NOT NULL, FK → `learners(id)` | denormalized for fast ownership check without joining through sets; indexed below |
| `position` | INT | NOT NULL DEFAULT 0 | display order within the set; ties broken by `created_at` |
| `version` | BIGINT | NOT NULL DEFAULT 0 | client-incremented; LWW unit (ADR-0004) |
| `server_received_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | LWW comparator — latest server-receipt wins (ADR-0004) |
| `deleted_at` | TIMESTAMPTZ | NULL | tombstone; NULL = live; propagates delete to other devices (ADR-0010, AC-08b) |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |
| `updated_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |

**Aggregate root:** `sets`.  
**Access patterns:**  
- fetch Cards for a Set (review, library view) → `idx_cards_set_id` on `set_id`  
- fetch all Cards for a Learner (full sync, AC-08) → `idx_cards_learner_id` on `learner_id`  
- ownership check → `idx_cards_learner_id` (same)  
**Constraints:** FK → `sets(id)`, FK → `learners(id)`.

---

### `sides` — child of cards

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | UUID | PK | client-generated; no DEFAULT |
| `card_id` | UUID | NOT NULL, FK → `cards(id)` | indexed below |
| `position` | SMALLINT | NOT NULL | 1 = front, 2 = back; single-sided card has only position 1 (AC-06b) |
| `content` | TEXT | NOT NULL | text of this side; non-blank enforced at app layer (AC-02) |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |
| `updated_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |

**Aggregate root:** `cards`.  
**Access patterns:** fetch Sides for a Card → `UNIQUE (card_id, position)` index (also enforces at most one front and one back per card).  
**Constraints:** UNIQUE on `(card_id, position)`; FK → `cards(id)`.  
**No `deleted_at`:** sides are logically deleted when their card is tombstoned; they are purged together with the card row during the scheduled cleanup.

---

### `share_links` — aggregate root

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | UUID | PK, `DEFAULT gen_random_uuid()` | server-generated |
| `set_id` | UUID | NOT NULL, FK → `sets(id)` | the source set; indexed below |
| `owner_learner_id` | UUID | NOT NULL, FK → `learners(id)` | denormalized for fast authorization; indexed below |
| `token_hash` | VARCHAR(255) | NOT NULL, UNIQUE | SHA-256 hash of the capability token (ADR-0009); plain token never stored |
| `status` | VARCHAR(10) | NOT NULL DEFAULT 'active' | 'active' or 'revoked'; app layer enforces the value set |
| `revoked_at` | TIMESTAMPTZ | NULL | set when Owner revokes the link (AC-11b) |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |
| `updated_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |

**Aggregate root:** root (sharing module).  
**Access patterns:**  
- validate token on link-open → UNIQUE `token_hash` (constraint-backed)  
- list share links for a Set → `idx_share_links_set_id` on `set_id`  
- authorization check (is the requester the owner?) → `idx_share_links_owner_learner_id` on `owner_learner_id`  
**Constraints:** UNIQUE on `token_hash`; FK → `sets(id)`, FK → `learners(id)`.  
**Revoke, not delete:** when revoked, `status = 'revoked'` and `revoked_at` is set; the row is never removed so the validation query can return "link revoked" rather than "not found".

---

### `conflict_copies` — child of cards

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | UUID | PK, `DEFAULT gen_random_uuid()` | server-generated |
| `card_id` | UUID | NOT NULL, FK → `cards(id)` | the winning card version that displaced this copy; indexed below |
| `learner_id` | UUID | NOT NULL, FK → `learners(id)` | for per-learner scoping and notification; indexed below |
| `card_version` | BIGINT | NOT NULL | the `version` value of the losing card snapshot |
| `snapshot` | JSONB | NOT NULL | full losing card + sides as JSON: `{id, set_id, position, sides:[{id,position,content}]}` |
| `purge_after` | TIMESTAMPTZ | NOT NULL | scheduled cleanup removes the row after this time; indexed below |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |
| `updated_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |

**Aggregate root:** `cards` (sync module).  
**Access patterns:**  
- fetch conflict copies for a Card (notify learner, restore action) → `idx_conflict_copies_card_id` on `card_id`  
- fetch conflict copies for a Learner → `idx_conflict_copies_learner_id` on `learner_id`  
- scheduled purge job → `idx_conflict_copies_purge_after` on `purge_after`  
**Constraints:** FK → `cards(id)`, FK → `learners(id)`.

---

### `review_marks` — leaf

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | UUID | PK | client-generated; no DEFAULT |
| `learner_id` | UUID | NOT NULL, FK → `learners(id)` | indexed below |
| `card_id` | UUID | NOT NULL, FK → `cards(id)` | indexed below |
| `known` | BOOLEAN | NOT NULL | true = Learner marked the card as known (AC-05) |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | serves as the mark timestamp |
| `updated_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |

**Aggregate root:** `learners` (library module).  
**Access patterns:**  
- fetch latest mark per card for a Learner (progress view) → `idx_review_marks_learner_card` on `(learner_id, card_id)`  
**Constraints:** FK → `learners(id)`, FK → `cards(id)`.  
**Append-only:** each tap "known / not known" inserts a new row; latest row per `(learner_id, card_id)` ORDER BY `created_at DESC` gives the current mark.

---

### `processed_mutations` — leaf

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | UUID | PK | the client-provided idempotency key (ADR-0003); no DEFAULT |
| `learner_id` | UUID | NOT NULL, FK → `learners(id)` | for per-learner cleanup; indexed below |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | when the mutation was first processed |
| `updated_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | |

**Aggregate root:** sync module.  
**Access patterns:**  
- duplicate-mutation check → PK lookup on `id` (covered by PK index)  
- cleanup old entries per learner → `idx_processed_mutations_learner_id` on `learner_id`  
**Constraints:** FK → `learners(id)`.

---

## Indexes

| Index | Table | Columns | Query it serves |
|---|---|---|---|
| `learners_email_uq` | `learners` | `(email)` | login credential lookup + UNIQUE enforcement |
| `idx_refresh_tokens_learner_id` | `refresh_tokens` | `(learner_id)` | revoke all tokens for a Learner (logout / account delete) |
| `refresh_tokens_token_hash_uq` | `refresh_tokens` | `(token_hash)` | validate token on every authenticated request |
| `idx_sets_learner_id` | `sets` | `(learner_id)` | fetch Learner's full library (initial sync AC-08, library view AC-03) |
| `idx_cards_set_id` | `cards` | `(set_id)` | fetch Cards for a Set (review session AC-05, Set view AC-01) |
| `idx_cards_learner_id` | `cards` | `(learner_id)` | full-library sync per Learner (AC-08) + ownership check (AC-14) |
| `sides_card_id_position_uq` | `sides` | `(card_id, position)` | fetch Sides for a Card; enforces at most one front / one back per Card (AC-06b) |
| `share_links_token_hash_uq` | `share_links` | `(token_hash)` | validate share-link token on every link-open (AC-09, AC-11b) |
| `idx_share_links_set_id` | `share_links` | `(set_id)` | list share links for a Set (Owner share-link management AC-11b) |
| `idx_share_links_owner_learner_id` | `share_links` | `(owner_learner_id)` | authorization check — verify requester is the link owner |
| `idx_conflict_copies_card_id` | `conflict_copies` | `(card_id)` | notify Learner of conflict copy on the winning Card (AC-07) |
| `idx_conflict_copies_learner_id` | `conflict_copies` | `(learner_id)` | list all conflict copies for a Learner (restore-action inbox) |
| `idx_conflict_copies_purge_after` | `conflict_copies` | `(purge_after)` | scheduled cleanup job — find copies past recovery window (§7) |
| `idx_review_marks_learner_card` | `review_marks` | `(learner_id, card_id)` | latest-mark lookup per Learner+Card (progress view, ORDER BY created_at DESC) |
| `idx_review_marks_card_id` | `review_marks` | `(card_id)` | FK enforcement — PostgreSQL scans this when a Card row is deleted to check referential integrity |
| `idx_processed_mutations_learner_id` | `processed_mutations` | `(learner_id)` | periodic cleanup of old processed-mutation records per Learner |

## Test fixtures

<!-- PII guard: all emails use example.test — no real-looking addresses. -->

- `NewLearner(id, email, passwordHash)` — builds a `learners` row; email must end in `@example.test`.
- `NewRefreshToken(id, learnerID, tokenHash, expiresAt)` — builds an active refresh token for a learner.
- `NewSet(id, learnerID, name)` — builds a live `sets` row (client-generated id, `deleted_at NULL`).
- `NewCard(id, setID, learnerID, position)` — builds a live `cards` row; add Sides separately.
- `NewSide(id, cardID, position, content)` — builds one side; call twice for a double-sided Card.
- `NewShareLink(id, setID, ownerLearnerID, tokenHash)` — builds an active share link (`status = 'active'`).
- `NewConflictCopy(id, cardID, learnerID, cardVersion, snapshot, purgeAfter)` — builds a conflict copy for restore-action tests.
- `NewReviewMark(id, learnerID, cardID, known)` — builds one mark row.
- `NewProcessedMutation(id, learnerID)` — builds an idempotency-key record.
