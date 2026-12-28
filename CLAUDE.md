# my-wishes

A Go API (`cmd/server`, `internal/`) and a Nuxt app (`apps/app`) for wish lists that guests can take wishes from. The rules of the checks, the commits and the skills are in the plugin `ostendorf-cloud-skills` (`.claude/settings.json`). This file holds only what is specific to this repository.

## The owner never sees a reservation or a pledge

- The owner API, the owner queries and the owner views must not read or send what a guest took. Only `internal/db/queries/guest.sql` may name the tables `reservations` and `pledges`, and only `internal/guest` may use its queries.
- `internal/blindness` holds four guards and their broken fixtures. A change that breaks the rule fails `task check:go-test`. Do not loosen a guard to make a change pass. A new operation is an owner operation unless its tag in `api/openapi.yaml` is `guest`.
- Guest wishes carry `available`, `mine`, `pledges` and `pledged_cents`. Owner wishes never do.
- Owner queries never read `guest_key_hash`, and comments never join `reservations` or `pledges`. The owner sees the name a guest typed for a comment, nothing else about the author. The guard checks both.

## Layout

- `api/openapi.yaml` is the contract. `internal/api/gen` and `packages/api-client/src/schema.d.ts` come from `task generate`. The Go overlay `api/preparation.yaml` leaves /v1 to accounts-go and keeps the previous handlers available to preparation tests. Only the public contract feeds the browser and docs.
- `internal/db/migrations` (goose) and `internal/db/queries` (sqlc, output in `internal/db/sqlcgen`). A new migration is named `YYYYMMDDHHMMSS_name.sql` (UTC), existing files keep their names. Migrations are applied out of order, so a new one must not rely on an unmerged one.
- Run `/server migrate` before starting the API. Under one lock it applies app migrations, removes the validated preparation view, runs accounts-go migrations and imports once. Live credentials and sessions use accounts-go. Never fall back to `owner_sessions`. Keep the original factor key as version `initial`. Follow CONTRIBUTING.md before upgrading.
- `internal/objectstore` is the S3 client for the wish pictures, `internal/picture` checks an upload from its bytes, removes its metadata, applies its orientation and decides the answer for a picture request. Neither may reach the database or name a reservation. The picture of a shared wish comes from the wish and its list alone.
- `internal/preview` makes the only outbound requests for shop pages and picture links, behind one guard. `internal/picture` checks a linked picture like an upload.
- `internal/auth` sign-up (closed unless `MY_WISHES_SIGNUP_ENABLED` is set), login, sign-in through OIDC, sessions, CSRF. `internal/owner`, `internal/guest` the two sides. `internal/mcp` the MCP endpoint `/api/mcp` behind API tokens (owner side, calls `internal/owner`). `internal/httpserver` the middleware and the routing.
- TOTP secrets are encrypted with `MY_WISHES_TOTP_KEY` (AES-256-GCM) and recovery codes are stored only as hashes.
- `apps/docs` is the Nuxt site of the user documentation (duxt), `docs/` holds its pages in English and `docs/de/` in German, and `build/docs` is its image. The API reference is built from `api/openapi.yaml`. `task check:docs-*` are its checks.
- `apps/landing` is the public landing page of My Wishes, a prerendered Nuxt site, and `build/landing` is its image on static-server. Its locales are `en-US` and `de-DE`. It sets no cookie and keeps a chosen language under `ui-locale` in the local storage. Besides the start page it has the pages `imprint` and `privacy`. Its own legal text is in `apps/landing/app/legal`: a change of what the app stores, shows or deletes changes that text in both languages. It links to the app and knows no path of it: `/s/<token>` answers 404 there. Its pictures in `public/screenshots` and `public/og` are made by `task landing:screenshots` and `task landing:og-images`.
- `charts/my-wishes` is the Helm chart of the API, the app and, when enabled, the docs (`docs.enabled`) and the landing page (`landing.enabled`, on its own host). Its `README.md` is generated: `task generate` runs helm-docs. The checks are `task check:chart-lint`, `check:chart-unittest`, `check:chart-kubeconform`, `check:chart-docs` and `check:chart-install` (a k3s cluster in a container, with the images from `task image`). `task release:chart` packages and publishes it with the images.
- Cookies are `__Host-wishlist_session`, `__Host-wishlist_csrf`, `__Host-wishlist_guest` and `__Host-wishlist_oidc`. Only hashes of tokens are stored.
- The product is My Wishes, `my-wishes` in technical names, and `task check:name` keeps the old name out. The cookies and the prefix `wl_` of the API tokens keep it: new ones would sign everybody out, take guests their reservations and pledges and end every token.
- Go tests run against real PostgreSQL. Set `MY_WISHES_TEST_POSTGRES_URL` to use one that is already running, otherwise Compose starts one.
- The app has the locales `de-DE` and `en-US`, and so has the landing page. Every text is a message key in `apps/app/i18n/locales` or `apps/landing/i18n/locales`. Colors live only in `packages/theme/tokens.css`, which the app, the docs and the landing page import, and the favicons repeat the accent.

## Commands

- `task dev` runs PostgreSQL and SeaweedFS (the object store of the pictures), the API with reload, the app with reload and the landing page with reload (`task dev:landing`). `task up` runs the built images.
- `task check` runs every check, `task check:<name>` one.
