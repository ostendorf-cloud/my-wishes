---
status: accepted
date: 2027-01-01
---

# Serve the API on its own host

## Context

The browser, command line and MCP clients need one API base. Some installations serve both the app and API on one host.

## Options

A domain cookie would expose credentials to sibling hosts. A proxy for account operations would keep two public API addresses.

## Decision

With a separate API host, serve REST at its root and MCP at `/mcp`. Keep `__Host-` cookies on the API host. Expose `X-CSRF-Token` only to an allowed app origin. The app copies this proof to a session cookie on its own host so all tabs can read it. The API still checks the origin, cookie and session proof.

Return 410 with `api_moved` on the old path. Without a separate host, keep `/api` on the app host.

## Consequences

The hosts must share a site. Register the new provider callback before switching. Everyone signs in again. Guests cannot edit or delete earlier reservations and comments. The entries stay visible.
