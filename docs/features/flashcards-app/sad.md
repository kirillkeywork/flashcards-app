---
status: Draft
owner: "Architect / Tech Lead"
reviewers: ["Tech Lead", "Security Lead"]
updated_at: "2026-06-13"
feature_size: "XL"
target_surfaces: [mobile-app, backend-service]  # read (never re-derived) by api/sequences/tasks/plan-tests/review → _shared/surfaces.md
---

# Software Architecture Document — flashcards-app

<!-- 12 Arc42 sections. Empty section → N/A: <one-line reason>. -->
<!-- C4 Context (L1) lives inline in §3. C4 Container (L2) lives inline in §5. -->
<!-- Numbers in §10 come VERBATIM from spec.md §6 NFR — no inventing, no rounding. -->

## 1. Introduction and goals

**Intent.** flashcards-app is a cross-platform (iOS + Android) study app for universal self-learners.
It does four things well: fast text-card creation, a satisfying flip-to-reveal review mode,
offline-first sync across a Learner's devices, and one-link sharing of Sets — deliberately without
spaced-repetition configuration, paywalls on the basics, or ads in the study flow. Text-only Cards
and the absence of a spaced-repetition algorithm are deliberate MVP cuts to keep the product simple
and shippable.

**Top-3 quality goals (1-liners; full scenarios in §10):**

1. **Offline-first data integrity** — every create/edit/review works fully offline, and sync
   reconciles across a Learner's devices with no lost or duplicated work.
2. **Responsive study experience** — the Flip animation runs smoothly, local writes feel instant,
   and the app is usable seconds after launch.
3. **Cross-account privacy & isolation** — a Learner's Private Sets are visible only to them, and
   share links are unguessable single-purpose tokens that grant copy-on-accept, never source access.

**Stakeholders.**

| Role | Interest | Sign-off owner? |
|---|---|---|
| Learner | Creates, organizes, and reviews Cards across their own devices | No |
| Owner | Edits, deletes, and shares the source of their own Sets | No |
| Recipient | Receives and studies an independent copy of a shared Set | No |
| Guest | Tries the app locally before registering | No |
| Tech Lead | SAD approval | Yes |
| PM | Quality goals (§10) + risk severities (§11) | No |
| Security Lead | Auth boundary + cross-account isolation review | No |

<!-- Decision overrides (¶4) — populated by the critic resolution loop, empty otherwise. -->

## 2. Constraints

Greenfield repo — §2 records only what is **already fixed** by the spec. The technology stack itself
is an open decision, deliberately deferred to §4 (Solution strategy) where it is gated by ADRs.

**Technical.**
- Target platforms: **iOS + Android** — fixed by spec §1 (committed cross-platform approach).
- **Offline-first**: 100% of create / edit / review must work with no network (spec §6 NFR).
- **Text-only** Cards in MVP — no images / audio / video (spec §3 non-goal).
- A server-mediated **backend** is required — Sync, accounts, and Set sharing cannot be purely
  local (spec §6.1).
- Language / framework / datastore / mobile-delivery (native vs cross-platform): **not yet fixed** —
  decided in §4. No existing repo conventions to inherit.

**Organisational.**
- Effort budget: **TBD by PM** (not quoted in spec) — tracked in §11.
- Deadline: no hard date. KPI targets reference "within 90 days of launch" (spec §7) — soft, not a
  build deadline.
- Team composition: TBD.

**Conventions.**
- Greenfield — **no convention file exists yet.** Naming, ID strategy, and error-handling patterns
  are established as part of this feature and recorded in §8 (Crosscutting concepts).

**Regulatory / external.**
- Data classification **confidential** — user-generated study content + account email + auth
  credentials; a Learner's Sets are private by default (spec §6.1).
- **Security review required** — new authentication/authorization boundary and cross-account
  sharing (spec §6.1).
- Deletion behaviour: a deleted Set/Card stays recoverable for a limited window, then becomes
  permanent (spec AC-15).

## 3. Context and scope

flashcards-app lets self-learners create text Cards, study them by flipping, and keep their Sets in
Sync across their own devices — online or offline. An Owner can share a Set via a single link; the
Recipient receives an independent copy. The system spans mobile apps plus a backend Sync service,
but at L1 it is one black box; the internal split lives in §5.

<!-- brownfield: N/A — greenfield repo -->

**Trust boundary.** Everything inside flashcards-app's backend is trusted; data crossing in from a
device (Card/Set text, share-link tokens, auth credentials) is untrusted and validated/escaped at
the boundary. A Guest's data never leaves the device until they register.

**External systems (in / out):**

| Actor or system | Type | Interaction |
|---|---|---|
| Learner | Person | Creates/organizes/reviews Cards; syncs across devices; shares Sets (as Owner) and accepts shared Sets (as Recipient) |
| Guest | Person | Creates/reviews Cards locally; cannot sync or share until registered |
| External services | System | **None in v1** (deliberate): first-party auth, in-app notifications, no third-party identity/email/analytics in the MVP trust zone |

**C4 Context (L1):**

```mermaid
C4Context
    title flashcards-app — System Context

    Person(learner, "Learner", "Registered self-learner; creates, reviews, syncs, and shares Sets across own devices. Owner/Recipient are Learner sub-roles.")
    Person(guest, "Guest", "Unauthenticated visitor; creates and reviews Cards locally on one device only.")

    System(app, "flashcards-app", "Cross-platform study app: text-Card creation, flip-to-review, offline-first cross-device sync, and one-link Set sharing.")

    Rel(learner, app, "Creates/reviews Cards, syncs across devices, shares/accepts Sets", "HTTPS")
    Rel(guest, app, "Creates/reviews Cards locally", "on-device")
```

## 4. Solution strategy

**Target surfaces:** `mobile-app` + `backend-service` (frontmatter `target_surfaces`). The product is a
cross-platform mobile client backed by a server that owns sync, accounts, and sharing. There is no
web surface in v1.

**Top strategic choices (the seeds for ADRs):**

1. **Two surfaces — a mobile-app client and a backend-service** (ADR-0001). The Learner-facing
   product is mobile (iOS + Android, spec §1); Sync, accounts, and Set sharing are inherently
   server-mediated (spec §6.1), so the system splits into a device client and a backend. Multi-surface
   is irreversible and multi-module, hence an ADR.
2. **Cross-platform mobile delivery — one codebase** (ADR-0002). A single cross-platform codebase
   serves both platforms, matching the spec's "simple and shippable" positioning and a small team.
   The ≥60 fps Flip and offline-first targets are achievable on a modern cross-platform framework but
   must be profiled on a mid-tier device (§10, §11).
3. **In-house offline-first sync engine over our own backend** (ADR-0003). Each device holds a local
   store and a mutation queue; changes replicate to the backend and out to the Learner's other
   devices. Built in-house (not a managed BaaS) to retain full control over the exact conflict model
   the spec dictates and to keep confidential data first-party — this is why §3 lists no external
   systems. This is the feature's defining, most-irreversible decision.
4. **Last-writer-wins conflict resolution at the whole-Card (record) level, with conflict copies**
   (ADR-0004). The version the server receives most recently wins for the entire Card; exact ties
   break deterministically so every device converges; the losing whole-Card version is kept as a
   recoverable conflict copy (spec AC-07, glossary). Drives the data shape across client and server.
5. **Single relational backend store** (ADR-0005). Clear entities with relationships
   (Learner → Set → Card → Side, plus share links and sync versions) and transactional reconciliation
   favour one relational database; the row version maps cleanly onto the record-level LWW of ADR-0004.
6. **Token-based authentication** (ADR-0006). A short-lived bearer access token plus a refresh token
   on each request — stateless on the server, natural for a multi-device offline-first mobile client.
   This is the first authorization boundary (spec §6.1); every Set/Card read is scoped to the
   requesting Learner.

Each tactical decision in later sections traces to one of these seeds. Tactical decisions that
*contradict* a strategic choice are surfaced in §11.

## 5. Building block view

The backend is a **modular monolith** (ADR-0007) structured with **clean/hexagonal** layering: each
module isolates `domain` (entities + invariants) from `app` (use cases), `infra` (repositories), and
`ports` (handlers + DTOs), so the domain stays independent of the database and framework. The mobile
app mirrors the same idea — `domain` / `app` (sync queue + use cases) / `infra` (local store + API
client) / `ui`. Two surfaces are declared: the cross-platform mobile app and the backend service.

**Internal decomposition:**

```
mobile/
├── domain/      Card, Set, Side entities + invariants (non-blank Side, non-blank Set name)
├── app/         use cases; offline mutation queue; review session
├── infra/       local store (on-device DB), backend API client, secure token storage
└── ui/          screens, Flip animation, library/review/share views

backend/  (modular monolith)
├── accounts/    domain · app · infra · ports — registration, tokens, Guest→account import
├── library/     domain · app · infra · ports — Sets, Cards, Sides CRUD + review
├── sync/        domain · app · infra · ports — mutation intake, reconciliation, conflict copies
├── sharing/     domain · app · infra · ports — share-link tokens, copy-on-accept fork
└── platform/    API edge: routing, auth-token validation, error mapping (crosscutting)
```

**C4 Container (L2):**

```mermaid
C4Container
    title flashcards-app — Containers

    Person(learner, "Learner")
    Person(guest, "Guest")

    Container_Boundary(device, "Learner's device") {
        Container(mobile, "Mobile app", "Cross-platform (one codebase)", "UI, offline-first local-first logic, mutation queue")
        ContainerDb(localstore, "Local store", "On-device database", "Cards/Sets + queued offline mutations")
    }

    Container_Boundary(backend, "flashcards-app backend (modular monolith)") {
        Container(api, "API edge", "Backend service", "REST + sync endpoint; validates auth tokens; routes to modules")
        Container(accounts, "Accounts module", "Backend module", "Registration, tokens, Guest to account import")
        Container(library, "Library module", "Backend module", "Sets/Cards/Sides CRUD + review")
        Container(sync, "Sync module", "Backend module", "Mutation intake, reconciliation, conflict copies")
        Container(sharing, "Sharing module", "Backend module", "Share-link tokens, copy-on-accept fork")
    }

    ContainerDb(db, "Backend store", "Relational database", "learners, sets, cards, sides, share_links, sync versions")

    Rel(learner, mobile, "Creates/reviews/syncs/shares", "HTTPS")
    Rel(guest, mobile, "Creates/reviews locally", "on-device")
    Rel(mobile, localstore, "Reads/writes offline", "local")
    Rel(mobile, api, "Syncs mutations, fetches updates", "JSON/HTTPS")
    Rel(api, accounts, "routes to")
    Rel(api, library, "routes to")
    Rel(api, sync, "routes to")
    Rel(api, sharing, "routes to")
    Rel(accounts, db, "reads/writes", "SQL")
    Rel(library, db, "reads/writes", "SQL")
    Rel(sync, db, "reads/writes", "SQL")
    Rel(sharing, db, "reads/writes", "SQL")
```

## 6. Runtime view

Two seed flows below establish the offline-write and the sync-reconciliation behaviour. The
`sequences` stage expands coverage to every §5 acceptance criterion.

**Critical flow 1: offline Card creation (local-first write)**

```mermaid
sequenceDiagram
    actor Learner
    participant Mobile as Mobile app
    participant Local as Local store
    Learner->>Mobile: creates a double-sided Card
    Mobile->>Local: saves Card and enqueues a mutation
    Local-->>Mobile: ok
    Mobile-->>Learner: confirms the Card was added
```

**Critical flow 2: sync reconciliation with a whole-Card conflict**

```mermaid
sequenceDiagram
    actor Learner
    participant Mobile as Mobile app
    participant API as API edge
    participant Sync as Sync module
    participant Store as Backend store
    Mobile->>API: sends queued mutations on reconnect
    API->>Sync: hands off authenticated mutations
    Sync->>Store: looks up the current Card version
    alt no concurrent edit
        Sync->>Store: applies the mutation as the new version
    else concurrent edit detected
        Sync->>Store: keeps the latest-received whole Card as the winner
        Sync->>Store: stores the losing version as a conflict copy
    end
    Store-->>Sync: ok
    Sync-->>API: reconciled result with any conflict notice
    API-->>Mobile: updated Cards and conflict notice
    Mobile-->>Learner: shows synced state; notifies if a conflict was resolved
```

## 7. Deployment view

The backend modular monolith runs as a **stateless service with ≥2 replicas behind a load balancer**,
autoscaling on CPU/latency. Persistence is a **single relational primary**, with a **read replica**
added as read load grows. Mobile apps ship via the **App Store / Play Store**; because the client is
offline-first, transient backend downtime does not block create/edit/review. A **scheduled in-process
job** handles permanent deletion after the recovery window and conflict-copy retention — no separate
worker surface in v1 (revisit if cleanup volume grows, §11).

**Monitoring:**
- Metrics: sync reconciliation success rate, sync propagation p95, API latency p95, conflict rate,
  error rate.
- Alerts: sync success < 99.5% → page on-call; backend availability < 99.9% monthly SLO → page;
  sync propagation p95 > 5 s → warn.
- Tracing: spans on the sync request boundary (mutation intake → reconciliation → response).

**Scaling thresholds:**
- One database comfortable up to ~10M Cards / low-thousands concurrent syncs.
- Add a read replica above sustained read load; partition the `cards` table by `learner_id` beyond
  ~50M rows.

## 8. Crosscutting concepts

Greenfield — this section establishes the project conventions. Two cross the blast-radius gate
(ID strategy, share-link tokens) and have ADRs; the rest are convention-level.

| Concept | Convention | Where defined |
|---|---|---|
| ID strategy | Client-generated UUIDs so offline-created entities have stable final IDs before sync; server validates ownership | ADR-0008 |
| Share-link tokens | Unguessable random capability tokens (hash stored), reusable, no auto-expiry, revocable; invalid/revoked → refuse without revealing existence | ADR-0009 |
| Authentication | Bearer access token validated at the API edge (ADR-0006); tokens stored in iOS Keychain / Android Keystore | ADR-0006, here |
| Logging | Structured, field `module=<name>`; **never log Card/Set text** (confidential, spec §6.1) | here |
| Error handling | Domain sentinel error → ports mapping → JSON error body; client maps to user-facing messages | here |
| Input handling | Card/Set text treated as data, escaped on render so pasted markup/scripts cannot execute (injection abuse case, spec §6.1) | here |
| Rate limiting | Per-account creation limit per minute + per-free-account storage cap (spec §6.1); Guest creation is local-only, not server-side rate-limited | here |
| Observability | Tracing spans on the sync request boundary; sync success / propagation metrics (§7) | here |
| Internationalisation | Single UI language in v1; Card text is arbitrary user data (any language) | here |

## 9. Architecture decisions

| # | Title | Status | Section |
|---|---|---|---|
| 0001 | Split into a mobile-app surface and a backend-service surface | Accepted | §4 |
| 0002 | Build the mobile client as a single cross-platform codebase | Accepted | §4 |
| 0003 | Build an in-house offline-first sync engine over our own backend | Accepted | §4 |
| 0004 | Resolve sync conflicts by record-level last-writer-wins with conflict copies | Accepted | §4 |
| 0005 | Use a single relational backend store | Accepted | §4 |
| 0006 | Use token-based authentication (bearer access + refresh) | Accepted | §4 |
| 0007 | Deploy the backend as a single modular-monolith service | Accepted | §5 |
| 0008 | Use client-generated UUIDs for Cards and Sets | Accepted | §8 |
| 0009 | Use unguessable revocable capability tokens for share links | Accepted | §8 |
| 0010 | Represent deletes as soft-delete tombstones within sync | Accepted | §6 |

ADR files live under `docs/features/flashcards-app/adr/NNNN-<title>.md`.

## 10. Quality requirements

Each top-3 goal from §1 expanded into a full scenario. Numbers are verbatim from spec §6 NFR.

**QG-1. Offline-first data integrity**
- **When:** a Learner creates/edits/reviews with no network; later two devices reconcile after offline
  edits.
- **Then:** 100% of create / edit / review works with no network; ≥99.5% of reconciliations complete
  without data loss; sync propagation p95 ≤5 s for a Set ≤100 Cards.
- **How verify:** offline test suite in CI (offline capability); server reconciliation success / total
  (sync success rate); server reconciliation timestamp vs client reconnect (propagation p95).

**QG-2. Responsive study experience**
- **When:** the Learner flips a Card, saves locally, and cold-starts the app on a mid-tier device
  (~4 GB RAM, 3-year-old phone, release build).
- **Then:** Flip animation ≥60 fps (frame time ≤16 ms) during the flip; local Card save/edit p95
  ≤100 ms perceived; app cold start to usable library ≤2 s.
- **How verify:** on-device frame-timing profile; on-device interaction trace; on-device startup trace.

**QG-3. Cross-account privacy & isolation**
- **When:** Learner A attempts to open or edit Learner B's private Set; an invalid or revoked share
  link is opened.
- **Then:** access is denied and existence is hidden (as if the Set does not exist for A); a revoked
  link is refused without revealing whether the Set exists.
- **How verify:** authorization test suite covering cross-account access (AC-14) and share-link
  enumeration/revocation (AC-11b); part of the required security review (spec §6.1).

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| In-house sync engine is complex; sync bugs risk data loss | High | Extensive sync/conflict test suite; conflict copies + tombstones as safety nets; ≥99.5% success SLO alert | Backend Lead |
| 60 fps Flip may not hold on mid-tier devices with a cross-platform framework | Medium | Profile on a mid-tier reference device each release; simplify/fallback animation if needed (QG-2) | Mobile Lead |
| Effort budget + deadline undefined (§2) | Medium | PM sets budget/timeline before `tasks` | PM |
| Manual card-creation friction (top churn risk); no bulk import in MVP | Medium | Monitor activation KPI; bulk import on roadmap (spec §8) | PM |
| Tombstone + conflict-copy storage growth | Low | Scheduled cleanup after recovery window (§7); per-free-account storage cap | Backend Lead |

**Accepted debt (acceptable in v1, plan to fix later):**
- No spaced-repetition scheduling in v1 (deliberate MVP cut, spec §3).
- Single database, no sharding/partitioning until the §7 thresholds (~10M / ~50M Cards).
- Access-token revocation is not instant — mitigated by short access-token TTL + refresh-token
  revocation (ADR-0006).
- Single UI language in v1 (Card text remains arbitrary user data).

_Note: the spec §8 open question on recovering the losing conflict version (due before design) is
resolved by ADR-0004 + ADR-0010 — the losing whole-Card version is kept as a recoverable conflict
copy with a restore action, within the tombstone recovery window. Remaining spec §8 open questions
(monetization, spaced-repetition timing, bulk import, share→signup attribution) stay PM-owned per the
spec with their stated due dates._

## 12. Glossary

Domain terms are canonical from [CONTEXT.md](./CONTEXT.md); technical terms below were introduced
during this design.

| Term | Meaning |
|---|---|
| Learner / Owner / Recipient / Guest | The roles, per CONTEXT.md — authenticated user; Set source owner; holder of a shared copy; unauthenticated local-only visitor |
| Card / Side / Flip | A study item with one or two Sides; the rotation that reveals a back Side |
| Set / Library | A named ordered collection of Cards; the collection of all a Learner's Sets |
| Sync / Sync conflict / conflict copy | Cross-device propagation; the offline-double-edit state; the preserved losing whole-Card version |
| Private Set / Shared Set | Owner-only by default; a Set made available by a share link as an independent copy-on-accept |
| Target surface | A separately runnable C4 container the feature owns — here `mobile-app` + `backend-service` |
| Modular monolith | One deployable backend process containing the four modules with enforced internal boundaries (ADR-0007) |
| Mutation queue | The on-device queue of offline edits awaiting sync to the backend |
| LWW (last-writer-wins) | Conflict rule: the latest-server-received whole Card wins, ties broken deterministically (ADR-0004) |
| Tombstone | A versioned `deleted=true` record that lets a delete win over a stale offline edit and stay recoverable for a window (ADR-0010) |
| Capability token | An unguessable random share-link token; possession grants copy-on-accept of one Set (ADR-0009) |
