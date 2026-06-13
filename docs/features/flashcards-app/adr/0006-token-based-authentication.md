---
status: Accepted
owner: "Architect / Tech Lead"
reviewers: ["Tech Lead", "Security Lead"]
updated_at: "2026-06-13"
feature_size: "XL"
ticket: "flashcards-app"
---

# 0006 — Use token-based authentication (bearer access + refresh)

- **Status:** Accepted
- **Date:** 2026-06-13
- **Deciders:** Architect + Owner (during the design Socratic walk)

## Context

The feature introduces the first authentication/authorization boundary (spec §6.1): every backend
request must be bound to a Learner, and every Set/Card read scoped to that Learner. The client is a
multi-device offline-first mobile app. The auth model changes the shape of every request, so it is
fixed here.

## Decision drivers

- First authorization boundary; cross-account isolation (spec §6.1, §1 quality goal 3).
- Multi-device, intermittently-offline mobile client.
- Backend should scale without server-side session affinity.

## Considered options

1. **Token-based** — a short-lived bearer access token (JWT or opaque) on each request, plus a
   long-lived refresh token to renew it.
2. **Server sessions** — the server stores session state; the client carries a session id.

## Decision outcome

**Chosen:** Option 1 — token-based. It is stateless on the server (easier to scale), natural for
multi-device mobile clients, and tolerates intermittent offline use. Immediate revocation is harder
(access tokens live until expiry) and is mitigated with short access-token lifetimes plus
refresh-token revocation.

## Consequences

**Positive**
- Stateless server; multi-device friendly; tolerates offline gaps.

**Negative**
- Access tokens cannot be revoked instantly — short lifetimes + refresh-token revocation mitigate.

**Neutral**
- Tokens must be stored in platform secure storage (iOS Keychain / Android Keystore) — a §8
  crosscutting concern.

## Links

- Spec: [[../spec.md]]
- SAD: [[../sad.md]] §4
- Related ADR: [[0001-split-into-mobile-app-and-backend-service]]
