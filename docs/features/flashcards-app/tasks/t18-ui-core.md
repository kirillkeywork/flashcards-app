---
id: T18
title: "Mobile UI — Library screen, Set detail, Card editor, Review session (flip ≥60fps), empty-Set guard"
layer: "ui"
deps: ["T17"]
acs: ["AC-01", "AC-03", "AC-05", "AC-06", "AC-06b", "AC-12", "AC-13", "AC-16"]
files_hint:
  - "mobile/ui/library/"
  - "mobile/ui/review/"
  - "mobile/ui/card_editor/"
owner: "Mobile Lead"
estimate: "M"
status: "todo"
---

# T18 — Mobile UI — Library screen, Set detail, Card editor, Review session (flip ≥60fps), empty-Set guard

## Why

Derives from [sad.md §5 mobile ui layer](../sad.md) and [spec §5 AC-01, AC-03, AC-05, AC-06, AC-06b](../spec.md).
These are the four core screens a Learner uses in every session — the library, the set view, the
card editor, and the review session. The Flip animation ≥60 fps target (spec §6 NFR, sad §10 QG-2)
is the primary performance risk in the product and must be profiled on the mid-tier reference device.

## What

`mobile/ui/library/`:
- **LibraryScreen** — lists all live Sets for the authenticated Learner (observes `SetLocalRepo`).
  Empty state: "No sets yet — create your first set." Create-set action opens an inline name input
  that calls `CreateSetUseCase` (AC-03). Guest users see their local sets without signing in (AC-12).
- **SetDetailScreen** — lists Cards in a Set. Tap to open Card editor; swipe-to-delete calls
  `DeleteCardUseCase` with explicit confirmation dialog (AC-15). "Start review" button opens
  `ReviewSessionScreen`.

`mobile/ui/card_editor/`:
- **CardEditorScreen** — text inputs for front (position 1) and optionally back (position 2) side.
  Save calls `CreateCardUseCase` or `UpdateCardUseCase`; domain validation error `AllSidesBlankError`
  shown inline (AC-02). Text is treated as data — input fields do not execute markup (sad §8 injection guard).

`mobile/ui/review/`:
- **ReviewSessionScreen** — shows the current Card's front Side. Flip button (only shown when Card
  has a back Side — AC-06b) triggers a 3D rotation animation; must render at ≥60 fps on the
  mid-tier reference device (spec §6 NFR, sad §10 QG-2). After flip, "known" / "not known" buttons
  call `ReviewSession.mark(known:)`. Progress indicator shows N of total cards.
  **Empty-Set guard** (AC-06): if `ReviewSessionUseCase` returns empty, show "This Set has no Cards
  yet" with a prompt to add cards — never show an empty or broken review screen.
  **No advertising at any point during the review session** — no ad SDK in the build (AC-16).

## Definition of Done

- [ ] LibraryScreen shows a Guest's locally-created Sets without requiring sign-in (AC-12)
- [ ] Guest-initiated sync or share action surfaces the "register to sync/share" prompt (AC-13 — driven by `GuestGuard` in T17)
- [ ] `ReviewSessionScreen` empty-Set guard shown when Set has no cards (AC-06)
- [ ] Flip button absent for a single-sided Card (AC-06b)
- [ ] Flip animation profiled at ≥60 fps on the mid-tier reference device (spec §6 NFR); result recorded in PR description
- [ ] No ad SDK present in the build dependency tree (AC-16 build-time invariant)
- [ ] Card editor shows `AllSidesBlankError` inline on save attempt with all-blank inputs (AC-02)
- [ ] lint clean; accessibility labels on interactive elements

## Notes

Blocked by T17 (app layer). Flip animation is the highest-risk UI deliverable (sad §11: "60 fps
Flip may not hold on mid-tier devices with a cross-platform framework"). Profile early; simplify or
fall back the animation if needed. T18 and T19 are parallel (non-overlapping `files_hint`).
