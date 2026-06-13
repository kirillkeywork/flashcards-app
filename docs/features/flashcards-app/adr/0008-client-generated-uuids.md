---
status: Accepted
owner: "Architect / Tech Lead"
reviewers: ["Tech Lead"]
updated_at: "2026-06-13"
feature_size: "XL"
ticket: "flashcards-app"
---

# 0008 — Use client-generated UUIDs for Cards and Sets

- **Status:** Accepted
- **Date:** 2026-06-13
- **Deciders:** Architect + Owner (during the design Socratic walk)

## Context

In an offline-first app (ADR-0003) a Learner creates Cards and Sets with no network. Each entity needs
a stable identifier the moment it is created — before it ever reaches the server — and that identifier
must survive sync without being rewritten. The ID scheme is read by both client and server and is
expensive to change later (a backfill rewriting every row).

## Decision drivers

- Offline create/edit must work with no network (spec §6 NFR; ADR-0003).
- Sync and record-level conflict resolution (ADR-0004) are simpler when an entity's ID is stable.
- Avoid post-sync ID remapping and the risk of dangling references.

## Considered options

1. **Client-generated UUIDs** — the device mints a UUID (optionally UUIDv7 for time-sortability) at
   creation time.
2. **Server-assigned IDs** — the server assigns an ID on first sync; the client holds a temporary
   local ID and remaps after sync.

## Decision outcome

**Chosen:** Option 1 — client-generated UUIDs. Offline-created entities get their final ID
immediately, no remapping is needed, and the stable ID makes sync/conflict handling simpler.
Server-assigned IDs would require post-sync remapping that directly complicates offline-first.

## Consequences

**Positive**
- Offline entities are addressable immediately; no remapping; stable references.

**Negative**
- UUIDs are larger than integer keys and not chronologically sortable (mitigated by UUIDv7 if needed).

**Neutral**
- The server must validate that a client did not forge an ID belonging to another Learner.

## Links

- Spec: [[../spec.md]]
- SAD: [[../sad.md]] §8
- Related ADR: [[0003-in-house-offline-first-sync-engine]], [[0004-record-level-last-writer-wins-conflict-resolution]]
