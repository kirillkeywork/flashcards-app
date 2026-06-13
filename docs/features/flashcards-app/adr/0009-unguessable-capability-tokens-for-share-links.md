---
status: Accepted
owner: "Architect / Tech Lead"
reviewers: ["Tech Lead", "Security Lead"]
updated_at: "2026-06-13"
feature_size: "XL"
ticket: "flashcards-app"
---

# 0009 — Use unguessable revocable capability tokens for share links

- **Status:** Accepted
- **Date:** 2026-06-13
- **Deciders:** Architect + Owner (during the design Socratic walk)

## Context

An Owner shares a Set via a single link; a Recipient opens it and receives an independent
copy-on-accept (glossary, spec US-05). The spec (AC-11b, §6.1) requires the link to be unguessable,
reusable by more than one Recipient, non-expiring on its own, revocable, and — when invalid or
revoked — refused without revealing whether the Set exists.

## Decision drivers

- Share-link guessing/enumeration must fail (spec §6.1 abuse case).
- Reusable, non-expiring, revocable lifecycle (spec AC-11b).
- Revocation must take effect immediately (spec AC-11b).
- A leaked link must grant only copy-on-accept of the one Set, never source edit or account access
  (spec §6.1).

## Considered options

1. **Unguessable random capability token** — a high-entropy random token (≥128 bits); its hash is
   stored in `share_links` with a `revoked` flag; possession grants copy-on-accept.
2. **Signed URL / JWT link** — a signed token embedding `set_id`, verified statelessly by signature.

## Decision outcome

**Chosen:** Option 1 — a random capability token. It is simple, naturally reusable, trivially
revocable (set the flag), and supports refuse-without-revealing (a uniform not-found response). A
signed/JWT link is hard to revoke (valid until the signature expires), which contradicts the spec's
immediate-revoke requirement and would need a server-side revocation list anyway — negating its
stateless advantage.

## Consequences

**Positive**
- Reusable, immediately revocable, enumeration-resistant; uniform not-found hides existence.

**Negative**
- Anyone who obtains the link can accept a copy — hence the high entropy requirement.

**Neutral**
- Tokens are stored hashed; the raw token lives only in the shared link.

## Links

- Spec: [[../spec.md]]
- SAD: [[../sad.md]] §8
- Related ADR: [[0006-token-based-authentication]]
