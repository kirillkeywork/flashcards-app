# Data-model audit — flashcards-app — 2026-06-14

## Stage summary

**Status:** complete  
**Feature size:** XL  
**DB:** PostgreSQL  
**Migration tool:** golang-migrate sequential (`000001_verb_entity.up.sql / .down.sql`)  
**Mode:** greenfield (no existing `migrations/` tree, no domain layer)

---

## Staged migration files

All files are **staged under `docs/features/flashcards-app/migrations/`** — not in the live
`migrations/` tree. `implement` promotes them (assigning the real sequential number, e.g.
`000007_create_learners.up.sql`, depending on what other features have already been promoted at
that point).

**Promote-time convention hint:** repo is greenfield — next real sequential number is `000001`
today, but another feature may promote first. `implement` reads the current highest number in the
live `migrations/` folder at promotion time and assigns `current_max + 01..09` in ordinal order.

| Feature-local ordinal | Up migration | Down migration |
|---|---|---|
| 01 | `01_create_learners.up.sql` | `01_create_learners.down.sql` |
| 02 | `02_create_refresh_tokens.up.sql` | `02_create_refresh_tokens.down.sql` |
| 03 | `03_create_sets.up.sql` | `03_create_sets.down.sql` |
| 04 | `04_create_cards.up.sql` | `04_create_cards.down.sql` |
| 05 | `05_create_sides.up.sql` | `05_create_sides.down.sql` |
| 06 | `06_create_share_links.up.sql` | `06_create_share_links.down.sql` |
| 07 | `07_create_conflict_copies.up.sql` | `07_create_conflict_copies.down.sql` |
| 08 | `08_create_review_marks.up.sql` | `08_create_review_marks.down.sql` |
| 09 | `09_create_processed_mutations.up.sql` | `09_create_processed_mutations.down.sql` |

---

## Conventions confirmed (Socratic dialogue, 2026-06-14)

| Topic | Decision |
|---|---|
| DB engine | PostgreSQL |
| Migration tool + naming | golang-migrate sequential (`NN_verb_entity.up.sql / .down.sql`) |
| Audit columns | `created_at + updated_at` on all tables; `deleted_at` only on tombstone tables (`sets`, `cards`) |
| PK strategy | Confirmed from ADR-0008: client-generated UUIDs for `sets`, `cards`, `sides`, `review_marks`, `processed_mutations`; server-generated `DEFAULT gen_random_uuid()` for all other tables |

---

## 4 self-checks

| Check | Result |
|---|---|
| Naming matches the repo's convention | ✅ PostgreSQL snake_case, plural table names, constraint names follow `<table>_<col>_<type>` pattern |
| Down reversibility | ✅ Every `.up.sql` has a matching `.down.sql`; every CREATE TABLE is reversed by DROP TABLE; all indexes are dropped with the table |
| FK indexes | ✅ Every FK column has an index — see the full list below |
| Convention adherence | ✅ No convention imposed beyond what was confirmed in the Socratic dialogue |

**FK-index coverage (explicit list):**

| FK column | Index |
|---|---|
| `refresh_tokens.learner_id` | `idx_refresh_tokens_learner_id` |
| `sets.learner_id` | `idx_sets_learner_id` |
| `cards.set_id` | `idx_cards_set_id` |
| `cards.learner_id` | `idx_cards_learner_id` |
| `sides.card_id` | `sides_card_position_uq` UNIQUE `(card_id, position)` — leading column covers FK |
| `share_links.set_id` | `idx_share_links_set_id` |
| `share_links.owner_learner_id` | `idx_share_links_owner_learner_id` |
| `conflict_copies.card_id` | `idx_conflict_copies_card_id` |
| `conflict_copies.learner_id` | `idx_conflict_copies_learner_id` |
| `review_marks.learner_id` | `idx_review_marks_learner_card` composite `(learner_id, card_id)` — leading column covers FK |
| `review_marks.card_id` | `idx_review_marks_card_id` — needed separately; composite `(learner_id, card_id)` does not serve FK enforcement queries on `card_id` alone |
| `processed_mutations.learner_id` | `idx_processed_mutations_learner_id` |

---

## Convention deviations (deliberate)

| Item | Deviation | Reason |
|---|---|---|
| `deleted_at` — not on all tables | Applied only to `sets` and `cards`; other tables do not have `deleted_at` | Only `sets` and `cards` are tombstoned per ADR-0010; other entities use different lifecycle patterns (token revocation on `refresh_tokens`, status column on `share_links`, hard-delete + retention on `conflict_copies` / `processed_mutations`) |
| `updated_at` on `processed_mutations` | Table is write-once (idempotency key inserted once, never updated) | Kept for audit-column consistency across all tables; `updated_at` will always equal `created_at` here |
| No `CHECK` constraints | Domain invariants (non-blank Set name, non-empty Side content) are enforced at the app layer only | Greenfield convention not yet established; skipped rather than imposing a house style; revisit when a convention is decided |
| `share_links.status` is `VARCHAR(10)` not a PostgreSQL `ENUM` | Enum not used | Greenfield; VARCHAR + app-layer enforcement is simpler and avoids DDL for adding a new status value; flagged here for future revisit |

---

## Drift detection

**N/A** — greenfield repo, no existing domain layer or code to diff against. Drift detection is
deferred to the first brownfield `data-model` run after the domain models are implemented.

---

## TBDs / open items

| Item | Location in data-model.md | Notes |
|---|---|---|
| Recovery window duration for tombstones | `sets`, `cards` `deleted_at` — purge threshold | Duration not set in spec; "a limited window" (AC-15). `implement` should confirm the value before scheduling the cleanup job. |
| `sides` not tombstoned | Note under `sides` entity | Sides are purged together with their card during scheduled cleanup. If sides ever need independent lifecycle (e.g., multi-version history), this must be revisited. |
| `review_marks` sync | `review_marks` entity | Spec does not explicitly require server-side review marks; included in the schema to support future sync. If MVP keeps marks local-only, migration 08 can be deferred. |
| `snapshot` JSONB shape | `conflict_copies.snapshot` | Agreed shape: `{id, set_id, position, sides:[{id, position, content}]}`. Validate with the sync module implementation. |

---

**Migrations are staged — not yet in the live `migrations/` tree; `implement` promotes them.**

Next stage: `/sdd:api flashcards-app`
