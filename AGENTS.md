# My Wishes

The skills apply and are not repeated here.

Ask the user by the skill `ask-user`: through the question tool, not as text at the end of a message. A run without a person returns the question and does not guess.

## Project

My Wishes combines a Go API and a Nuxt app for shared wish lists. See [CONCEPT.md](CONCEPT.md).

## Layout

- Only `api/openapi.yaml` feeds the browser and the API reference. The Go overlay `api/preparation.yaml` leaves live /v1 routes to accounts-go and retains preparation handlers for tests.
- `task generate` updates `internal/api/gen`, `packages/api-client/src/schema.d.ts`, `internal/db/sqlcgen` and the Helm README.
- Name new goose migrations in `internal/db/migrations` with UTC `YYYYMMDDHHMMSS_name.sql`. Keep existing names. Migrations run out of order, so never depend on an unmerged migration.

## Commands

- Run `/server migrate` before serving. Follow [CONTRIBUTING.md](CONTRIBUTING.md) for upgrades.
- Set `MY_WISHES_TEST_POSTGRES_URL` for an existing test database. Otherwise Go tests use Compose.
- Run `task check:go-test` for the owner safeguards and `task check` for all checks.

## Components

- Keep shop and picture fetches behind `internal/preview`. Both linked pictures and uploads pass through `internal/picture`. Keep it and `internal/objectstore` independent of the database.
- Pair English pages in `docs` with German pages in `docs/de` for `apps/docs`. Update both locales in `apps/landing/app/legal` when data handling changes. Keep guest routes in `apps/app`.
- Edit chart prose in `charts/my-wishes/README.md.gotmpl` and values comments.

## Constraints

- Only `internal/db/queries/guest.sql` may query reservations and pledges. Only `internal/guest` may use those queries. Treat every operation as owner-facing unless tagged `guest`. Keep guest fields out of owner responses, views and MCP tools. Preserve the guards and broken fixtures in `internal/blindness`.
- Owner queries never read `guest_key_hash`. Never join comments to reservations or pledges. Only the name supplied for a comment identifies its author to the owner.
- Keep accounts-go authoritative. Never fall back to `owner_sessions`. Preserve the original factor key as `initial`. Keep cookie names and the `wl_` prefix stable to preserve sessions, guest identity and token access.
