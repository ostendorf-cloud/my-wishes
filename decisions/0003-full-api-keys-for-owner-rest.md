---
status: accepted
date: 2026-12-29
---

# Full API keys for owner REST

## Context

The command line needs owner access, including sharing and deleting lists.
Owners already entrust assistants with more limited keys.

## Options

Extending existing scopes would give assistants new powers without the owner's
consent. A separate scope lets the owner grant access explicitly.

## Decision

Only a browser session with fresh authentication can issue a `full` key.
It opens owner REST for identity, lists, wishes, previews, pictures and comments.
Account operations, key management and refusal history still require a session.
Authorization selects bearer authentication exclusively on enabled routes.
Cookie writes require Origin and CSRF proof. Bearer clients may omit Origin.
Any Origin they send must be allowed.

Keep the stateless Go MCP SDK and existing owner services and blindness guards.
Only `read` and `write` work on MCP. Both can read lists and wishes. Only
`write` can create or update them and delete wishes. Neither can delete or
share lists or see share tokens. Keep refused tool calls for valid keys for
90 days without arguments. Log, count and rate limit invalid credentials.

## Consequences

All keys retain the `wl_` prefix, 32 random bytes, one-time display, SHA-256
storage, manual revocation without expiry and a limit of 20 active keys.
A leaked full key can expose guest links and delete lists. No owner credential
reveals reservations or pledges.
