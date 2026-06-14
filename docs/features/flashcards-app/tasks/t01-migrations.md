---
id: T01
title: "Promote all 9 staged backend DB migrations"
layer: "migration"
deps: []
acs: ["AC-01", "AC-03", "AC-04", "AC-05", "AC-07", "AC-08", "AC-08b", "AC-09", "AC-11b", "AC-12", "AC-13b", "AC-15"]
files_hint:
  - "docs/features/flashcards-app/migrations/"
  - "migrations/"
owner: "Backend Lead"
estimate: "S"
status: "todo"
---

# T01 — Promote all 9 staged backend DB migrations

## Why

All 9 staged migration pairs create the complete relational schema described in
[data-model.md](../data-model.md): `learners`, `refresh_tokens`, `sets`, `cards`, `sides`,
`share_links`, `conflict_copies`, `review_marks`, `processed_mutations` — including all indexes and
constraints required by the LWW reconciler (ADR-0004), tombstone model (ADR-0010), and capability-token
uniqueness (ADR-0009). No backend task can touch the database until these migrations land.

## What

Move the 9 staged `up.sql / down.sql` pairs from `docs/features/flashcards-app/migrations/`
into the live `migrations/` directory (golang-migrate sequential naming convention, per data-model.md):

```
migrations/
  000001_create_learners.up.sql   / .down.sql
  000002_create_refresh_tokens.up.sql / .down.sql
  000003_create_sets.up.sql       / .down.sql
  000004_create_cards.up.sql      / .down.sql
  000005_create_sides.up.sql      / .down.sql
  000006_create_share_links.up.sql / .down.sql
  000007_create_conflict_copies.up.sql / .down.sql
  000008_create_review_marks.up.sql / .down.sql
  000009_create_processed_mutations.up.sql / .down.sql
```

No SQL edits — promote as-is; any schema correction must be a new numbered migration.

## Definition of Done

- [ ] All 9 `up.sql` files apply cleanly against a fresh PostgreSQL instance (`migrate up`)
- [ ] All 9 `down.sql` files revert cleanly in reverse order (`migrate down 9`)
- [ ] CI migration smoke-test passes
- [ ] Staged files removed from `docs/features/flashcards-app/migrations/`

## Notes

This task is serialized first because every other backend infra task (T06–T09) depends on the schema
existing. Shares no `files_hint` with other tasks — it is the only migration-layer task.
