# CONTEXT — flashcards-app

Canonical roles and domain terms for the flashcards-app feature. Any spec, design, or test
artifact must use these exact terms — no invented `user`/`admin`.

## Glossary

### Roles

- **Learner** — the primary actor: a universal self-learner with a registered account. Creates,
  organizes, and reviews cards on one or more of their own devices. The default authenticated role.
- **Owner** — a Learner in relation to a Set they created. Only the Owner may edit or delete the
  source of that Set.
- **Recipient** — a Learner who opens a Set shared by another Learner via a share link. A Recipient
  is not the Owner of that Set's source.
- **Guest** — an unauthenticated visitor using the app before signing in. May create cards locally
  on the device; must register to sync or share.

### Domain objects & terms

- **Card** (a.k.a. **Flashcard**) — a single study item. Holds one or two **Sides**. Text-only in
  this scope (no images/audio/video).
- **Side** — one face of a Card, containing text. A **single-sided Card** has one Side; a
  **double-sided Card** has a front Side and a back Side.
- **Flip** — the rotation animation that reveals the back Side of a double-sided Card during review.
- **Set** (a.k.a. **Deck**) — a named, ordered collection of Cards owned by a Learner. The unit of
  organization, review, and sharing.
- **Library** — the collection of all Sets a given Learner owns or has accepted, as seen on their
  device. A Learner's home view.
- **Review session** — flipping through the Cards of a Set in review mode, optionally marking each
  Card as "known" or "not known". No spaced-repetition scheduling in this scope.
- **Private Set** — the default state of every Set: visible only to its Owner. There is no "public"
  or discoverable state in this scope. The only way another Learner gains access is a share link,
  which grants copy-on-accept (see **Shared Set**), never visibility into the Owner's source. A Set
  remains private even after it has been shared — sharing distributes independent copies, it does not
  make the source publicly listed.
- **Shared Set** (a.k.a. **Published Set**) — a Set its Owner has made available to other Learners
  via a share link. Opening a Shared Set creates an independent **copy** in the Recipient's account
  (a fork); the Recipient's copy does not track later edits to the Owner's source.
- **Sync** — propagation of a Learner's Sets and Cards across all their signed-in devices via their
  account. Offline-first: edits made offline are queued and reconciled on reconnect.
- **Sync conflict** — the state where the same Card or Set was edited on two devices while offline
  and both reach the server. Resolved by last-writer-wins at the whole-Card (record) level: the
  version the server received most recently wins, with exact ties broken deterministically so all
  devices converge on the same winner. The losing whole-Card version is preserved as a recoverable
  **conflict copy**.
