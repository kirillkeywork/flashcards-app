# Changelog — flashcards-app

## flashcards-app — a calm, no-paywall, offline-first cross-platform flashcard app

**What:** A cross-platform (iOS + Android) flashcard app plus its sync/sharing
backend. Learners can create single- or double-sided text Cards, group them into
named Sets, review a Set with a flip-to-reveal animation and known/not-known
marking, use the app as a Guest before registering, sync their library across all
signed-in devices (offline-first), and share a Set with one reusable link that
gives Recipients an independent copy. No ads in the study flow; no paywall on the
basics.

**Why:** Self-learners are stuck between tools that are powerful-but-complex and
easy-but-paywalled-with-ads. This fills the unserved wedge: simple, trustworthy,
cross-device, no-ads-in-study. See [spec](./spec.md) §1/§2. Load-bearing
decisions: [ADR-0008](./adr/) (client-generated UUIDs so offline creates sync
without server round-trips), record-level **last-write-wins** sync with
deterministic tie-break and recoverable conflict copies (AC-07), and
copy-on-accept sharing (Recipients get an independent fork, never live access to
the Owner's source).

**How to use:**
- **Mobile:** launch the app → it opens into the Library (Guest mode, no account
  needed). Create a Set, add Cards, tap a Set → Review to flip and mark. Register
  to sync across devices; local Guest content is imported on registration.
- **Backend API** (see [openapi.yaml](./contracts/openapi.yaml)): `POST /auth/register`
  → `POST /auth/login` → bearer token. Library changes flow through
  `POST /sync/push` as typed mutations (`set.create`, `card.create`, …) and
  `GET /sync/pull` returns the snapshot/delta. Sharing: `POST /shares` →
  `GET /shares/{token}` (preview) → `POST /shares/{token}/accept` (fork into the
  Recipient's library). Example push:
  `POST /sync/push {"mutations":[{"id":"<uuid>","type":"set.create","payload":{...}}]}`.

**Operational notes:**
- **Migrations:** applies `000001`–`000009` (golang-migrate, sequential) on
  deploy — creates `learners`, `refresh_tokens`, `sets`, `cards`, `sides`,
  `share_links`, `conflict_copies`, `review_marks`, `processed_mutations`. Each
  has a paired `.down.sql`; reverts cleanly with `migrate down`.
- **Config:** server requires `DATABASE_URL` (Postgres) and `JWT_SECRET`; it
  pings the DB on boot and exits if unreachable.
- **Rate limiting:** token-bucket per-account/IP on the 5 creation/contract
  endpoints (returns `429` per the contract).
- **Rollback:** `migrate down` to revert schema + redeploy the prior server
  build. Client is offline-first and degrades to local-only if the backend is
  unavailable.

**Acceptance criteria delivered:** AC-01–AC-16 (incl. AC-06b/08b/11b/13b):
text-card create with at-least-one-non-blank-side invariant (AC-01/02),
named Sets with non-blank-name invariant (AC-03/04), flip-to-reveal review with
empty-set and single-sided handling (AC-05/06/06b), offline-first cross-device
sync with record-level LWW conflict resolution + recoverable conflict copies +
tombstone-wins deletes (AC-07/08/08b), one-link copy-on-accept sharing with
reuse/revoke and Owner-delete isolation (AC-09/10/11/11b), Guest mode + account-
required guard + Guest-import-on-registration (AC-12/13/13b), cross-account
access denial (AC-14), Owner edit/delete with confirm + recovery window (AC-15),
and no ads in study (AC-16).

> **Verification note:** unit/domain tiers (backend + 47 mobile tests) are green
> and the critical AC outcomes (AC-07, AC-14, AC-02/04) are asserted with real
> business checks. The **Docker-backed integration tier and mobile device-farm
> e2e were not run in this environment** (no Docker/Postgres; `golang-migrate`
> and `testcontainers` are not yet in `go.mod`) — they are required CI gates
> before production deploy. See the PR's Verification section.
