---
status: Draft
owner: "kirill.kotelenets@gmail.com"
reviewers: ["Tech Lead", "Security Lead"]
updated_at: "2026-06-13"
feature_size: "XL"
---

# Spec — flashcards-app

> **Glossary:** [CONTEXT](./CONTEXT.md)
> **Reference module / docs / channels used:** None — only the interview + CONTEXT. (Greenfield repo;
> no reference module or project docs exist yet.)

## 1. Context

Universal self-learners — people studying anything from vocabulary to exam facts on their own —
lack a flashcard app that is both simple and trustworthy. The dominant options frustrate this
segment from opposite ends: one is powerful but has a steep learning curve and a dated interface
that overwhelms casual learners, while the other is easy to start but increasingly paywalls
once-free basics and shows ads during study. The concrete problem: a self-learner wants to make a
deck of cards in seconds, flip through it to study, have it follow them across their phone and
tablet, and occasionally share it with a friend — without configuring an algorithm, hitting a
paywall on the basics, or watching ads mid-session.

Now is the moment because there is a clear, unserved wedge between "too complex" and "paywalled
basics + ads." Self-learners consistently reject heavyweight tools and resent paywall creep, and no
incumbent owns the position of a calm, no-paywall-on-basics, cross-platform flashcard app that
"just works" across devices.

The committed approach is a cross-platform (iOS + Android) app focused on four things done well:
fast text-card creation, a satisfying flip-to-reveal review mode, reliable offline-first sync across
a learner's devices, and one-link sharing of sets. Text-only cards and the absence of a
spaced-repetition algorithm are deliberate MVP cuts to keep the product simple and shippable; both
spaced repetition (the durable retention feature) and richer media belong on the near-term roadmap.

_Traceability: this section reflects the ideation pass (competitive research + a devil's-advocate
failure-mode review). Decision overrides from critic resolution, if any, are recorded below._

## 2. Goals

- Let a self-learner go from a blank screen to a reviewable set of cards in under a minute, on
  either platform.
- Make studying feel reliable and uninterrupted — every learner's sets are available on all their
  signed-in devices, online or offline, with no ads in the study flow.
- Make a set shareable to another learner with a single link, so sets spread organically without a
  marketplace.

## 3. Non-goals

- **No spaced-repetition scheduling in MVP** — it is the strongest retention feature but a large
  build; deferred to the roadmap to keep the first release simple and on time.
- **No media on cards (images / audio / video)** — text-only bounds the MVP scope and storage
  model; revisited post-MVP, especially for language learners who need audio.
- **No public marketplace or discovery of sets** — sharing is link-based only, to avoid the
  cold-start investment of a content marketplace that ships empty.
- **No real-time collaborative editing of a shared set** — a Recipient receives an independent copy,
  not a live co-edited document, to avoid multi-writer merge complexity in the MVP.

## 4. User stories

### US-01: Create a flashcard

**As a** Learner
**I want** to create a single-sided or double-sided Card with text
**So that** I can capture something I want to study

### US-02: Organize cards into sets

**As a** Learner
**I want** to group Cards into named Sets
**So that** I can study one topic at a time

### US-03: Review a set by flipping

**As a** Learner
**I want** to flip through a Set's Cards in review mode and reveal the back Side with an animation
**So that** I can test my recall and track what I know

### US-04: Sync across my devices

**As a** Learner
**I want** my Sets and Cards to sync across every device I sign in on, including after editing offline
**So that** I can study anywhere without losing or duplicating work

### US-05: Share a set via link

**As an** Owner
**I want** to share a Set with another Learner through a single link
**So that** they can study my Set without me rebuilding it for them

### US-06: Try the app before signing up

**As a** Guest
**I want** to create and review Cards on my device before registering
**So that** I can see the value before committing to an account

### US-07: Edit and delete my own content

**As an** Owner
**I want** to edit or delete my own Cards and Sets
**So that** I can keep my study material correct and current

## 5. Acceptance criteria

### AC-01 (US-01) — happy path

**Given** a signed-in Learner viewing one of their Sets
**When** the Learner creates a double-sided Card with text on the front Side and the back Side
**Then** the system saves the Card into that Set and confirms it was added

### AC-02 (US-01) — error

**Given** a signed-in Learner creating a Card
**When** the Learner tries to save the Card with every Side left blank
**Then** the system blocks the save and tells the Learner that a Card needs text on at least one Side

### AC-03 (US-02) — happy path

**Given** a signed-in Learner with no Sets yet
**When** the Learner creates a Set with a name and adds Cards to it
**Then** the system shows the new Set in the Learner's library with its Cards

### AC-04 (US-02) — domain invariant violation

**Given** a signed-in Learner creating a Set
**When** the Learner tries to create the Set leaving the name blank or only whitespace
**Then** the system blocks creation and tells the Learner that every Set must have a non-blank name
(duplicate Set names within the same library are allowed)

### AC-05 (US-03) — happy path

**Given** a signed-in Learner opening a Set that contains double-sided Cards in review mode
**When** the Learner flips the current Card
**Then** the system reveals the back Side with a rotation animation and lets the Learner mark the
Card as known or not known

### AC-06 (US-03) — domain invariant violation

**Given** a signed-in Learner who opens review mode on a Set that contains no Cards
**When** review mode starts
**Then** the system shows a "this Set has no Cards yet" message instead of an empty or broken review
screen, and offers to add Cards

### AC-06b (US-03) — edge: single-sided card

**Given** a signed-in Learner reviewing a Set whose current Card is single-sided
**When** the Learner reaches that Card
**Then** the system shows the one Side and presents no flip control, since there is no back Side to
reveal

### AC-07 (US-04) — cross-context (sync conflict)

**Given** a Learner edited the same Card on two of their devices while both were offline, and both
devices then reconnect
**When** the system reconciles the two versions
**Then** resolution is whole-Card (record-level): the version the server received most recently
becomes the active version for the entire Card, exact ties are broken deterministically so every
device converges on the same winner, the older whole-Card version is kept as a recoverable conflict
copy, and the Learner is notified that a conflict was resolved

### AC-08 (US-04) — happy path

**Given** a Learner who has Sets in their account and signs in on a second device
**When** the second device finishes syncing
**Then** the Learner sees all their Sets and Cards on the second device

### AC-08b (US-04) — cross-context (delete made offline)

**Given** a Learner who deleted a Card or Set on one device while a second device was offline and
still holds the old copy
**When** the second device reconnects and syncs
**Then** the deletion propagates to the second device and the stale local copy is removed rather than
resurrected, so the deleted content does not reappear

### AC-09 (US-05) — happy path

**Given** an Owner who has shared one of their Sets and a Recipient who opens the share link
**When** the Recipient accepts the shared Set
**Then** the system adds an independent copy of the Set to the Recipient's library

### AC-10 (US-05) — authorization

**Given** a Recipient viewing a Set they received through a share link
**When** the Recipient edits a Card in their copy
**Then** the system changes only the Recipient's own copy and never alters the Owner's source Set

### AC-11 (US-05) — cross-context (owner deletes a shared set)

**Given** an Owner who shared a Set and Recipients who already accepted copies of it
**When** the Owner deletes their source Set
**Then** the Recipients' existing copies remain intact and usable, because each copy is independent
of the Owner's source

### AC-11b (US-05) — share-link lifecycle (reuse and revoke)

**Given** an Owner who created a share link for one of their Sets
**When** other Learners open that same link over time, or the Owner later revokes it
**Then** the link is reusable by more than one Recipient and does not expire on its own; and once the
Owner revokes it, opening the revoked link is refused without revealing whether the Set exists, while
copies already accepted by earlier Recipients remain intact

### AC-12 (US-06) — happy path

**Given** a Guest who has not registered
**When** the Guest creates and reviews Cards on the device
**Then** the system lets the Guest create, review, and flip Cards locally without requiring an account

### AC-13 (US-06) — authorization / error

**Given** a Guest with locally created Cards
**When** the Guest tries to sync to other devices or share a Set
**Then** the system explains that an account is required, offers registration, and keeps the Guest's
data on the device until they register

### AC-13b (US-06) — Guest content on registration

**Given** a Guest who created Cards and Sets locally and then registers an account
**When** registration completes
**Then** the system imports the Guest's locally-created Sets and Cards into the new account's library
and begins syncing them, so no locally-created study material is lost or stranded

### AC-14 (US-07) — authorization

**Given** two Learners, where Learner B has a private Set
**When** Learner A attempts to open or edit Learner B's Set
**Then** the system does not reveal or allow access to Learner B's Set, as if it does not exist for
Learner A

### AC-15 (US-07) — happy path

**Given** an Owner viewing one of their own Sets
**When** the Owner edits a Card's text or deletes a Card or the whole Set
**Then** the system applies the change and it persists across the Owner's signed-in devices; a
deletion is confirmed by the Owner before it takes effect, a deleted Set no longer appears in the
Owner's library, and the deletion stays recoverable for a limited window before it becomes permanent

### AC-16 (US-03) — happy path (no ads in study)

**Given** a Learner in a review session
**When** the Learner flips through the Cards of a Set
**Then** the study flow shows no advertising at any point during the session

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| Flip animation smoothness | ≥ 60 fps (frame time ≤ 16 ms) during the flip | on-device frame-timing profile on a mid-tier device |
| Latency p95 — local Card save/edit | ≤ 100 ms perceived (offline-first, local write) | on-device interaction trace |
| Latency p95 — sync propagation after reconnect (Set ≤ 100 Cards) | ≤ 5 s | server reconciliation timestamp vs client reconnect |
| App cold start to usable library | ≤ 2 s on a mid-tier device | on-device startup trace |
| Offline capability | 100% of create / edit / review works with no network | offline test suite in CI |
| Sync success rate | ≥ 99.5% of reconciliations complete without data loss | server reconciliation success / total |
| Sync backend availability | 99.9% | monthly SLO window |

_"Mid-tier device" reference class for the on-device targets above: a 3-year-old phone with ~4 GB
RAM (e.g. the median device in the target market), measured on a release build._

## 6.1 Security / privacy

- **Data classification:** confidential — user-generated study content plus account credentials and
  email; a learner's Sets are private by default and visible only to that learner unless shared.
- **Personal data touched:** account email and authentication credentials (sensitive); learner
  display name if collected (low sensitivity). Card/Set content is user-generated and may contain
  arbitrary personal text.
- **AuthZ/AuthN impact:** introduces accounts and the first authorization boundary. Every read of
  Sets/Cards is scoped to the requesting Learner's own account; Recipients can only access their own
  copies of shared Sets, never the Owner's source; share links act as single-purpose access tokens
  that grant copy-on-accept, not edit, of the source.
- **Abuse cases:**
  - cross-account access (Learner A reads Learner B's private Set): deny and hide existence — A is
    told nothing about whether the Set exists.
  - share-link guessing / enumeration: share links use unguessable tokens; an invalid or revoked
    link is refused without revealing whether a Set ever existed there.
  - spam-create (scripted mass creation of Sets/Cards to exhaust storage): rate limit creation per
    account per minute (this applies to authenticated creation; a Guest's creation is local-only and
    not server-side rate-limited) and cap total storage per free account.
  - injection through Card/Set text fields: text is treated as data and escaped on render so that
    pasted markup or scripts cannot execute when a Recipient views a shared Set.
  - account-takeover via leaked share link: a share link never grants access to the Owner's account
    or other Sets — only a copy of the one shared Set.
- **Security review:** Required — new authentication/authorization boundary, new personal data
  (accounts/email), and cross-account sharing.

## 7. Metrics / KPIs

- **Activation rate** — % of new Learners who create ≥1 Set with ≥10 Cards and complete ≥1 review
  session within their first 7 days. Baseline: 0 (new product), target: ≥40% within 90 days of launch.
- **D7 retention** — % of new Learners who return and open the app on day 7. Baseline: 0, target:
  ≥25% within 90 days of launch.
- **Sync reliability** — % of sync reconciliations that complete without data loss. Baseline: TBD
  (measured from first beta via server reconciliation logs), target: ≥99.5%.
- **Share-driven signups** — number of new registrations that originate from opening a shared link.
  Baseline: 0, target: establish a measurable share→signup conversion rate within 90 days of launch.

## 8. Open questions

- [ ] What is the monetization model — fully free, or a paid tier later? Default now: fully free MVP
  with no paywall on basics (the core positioning). — owner: PM (kirill.kotelenets@gmail.com), due: before sdd:tasks
- [ ] When does spaced repetition land on the roadmap, and does its absence need an in-app "coming
  soon" signal to retain serious learners? Default now: post-MVP fast-follow, no in-app signal. —
  owner: PM, due: post-MVP roadmap planning
- [ ] Do we need bulk Card import (paste / CSV) in MVP to overcome manual-creation friction (flagged
  as a top churn risk)? Default now: out of MVP. — owner: PM, due: before sdd:tasks
- [ ] How does a Learner recover the losing version after a sync conflict is resolved? Default now:
  a notification with a "restore this version" action on the conflict copy. — owner: Tech Lead, due: before sdd:design
- [ ] How is a share-link → signup attributed end-to-end so the "Share-driven signups" KPI is
  measurable? Default now: a share link carries an attribution marker that is recorded against a
  subsequent registration. — owner: PM, due: before sdd:tasks
