# Contributing

## Set up

```sh
mise install
git config core.hooksPath hooks/git
```

The commit hook needs `python3` on the path.

## Run it locally

You need a container engine with Compose. PostgreSQL runs through it.

```sh
task up      # build the images and run the API, app, docs, landing page, PostgreSQL and SeaweedFS
task down    # stop
```

Open the app at <http://localhost:3000>, the landing page at <http://localhost:3001> and the docs at <http://localhost:3100>. The API listens on `http://localhost:8080` and the metrics on `http://localhost:9090`. Use `localhost` for the app and the API, so the browser treats them as one site. Set `COMPOSE="docker compose"` when you use Docker.

To change code with reload, run:

```sh
task dev     # PostgreSQL and SeaweedFS through Compose, the API with reload, the app and the landing page with reload
```

Run `task dev:docs` separately for the docs with reload at <http://localhost:3100>.

The settings of the API are in the table in the [README](README.md).

## Browser sign-in

Compose serves the API at `http://localhost:8080`. With `task dev` the Nuxt proxy serves it at `http://localhost:3000/api`. Browser sign-in uses `/v1` below this base. Keep the app origin in `MY_WISHES_ALLOWED_ORIGINS`. The provider returns to the API, which redirects to `/account/return` on the app.

Before setting `api.host`, prepare DNS, TLS and the Gateway listener, then register `https://<api-host>/auth/oidc/callback` in Keycloak. With one host keep `https://<host>/api/auth/oidc/callback`. Upgrade the app and API together. Everyone must sign in again after the move. Guests lose access to change or delete earlier reservations and comments. The entries stay visible. Recreate CLI contexts with the full API base and point MCP clients at its `/mcp` path.

The generated API reference lists the request bodies. These routes replace the preparation endpoints under `/api`.

| Previous operation | Current operation |
|---|---|
| POST /auth/signup | POST /v1/accounts |
| POST /auth/login | POST /v1/sessions, then POST /v1/sessions/complete on a challenge |
| POST /auth/logout | DELETE /v1/sessions/current |
| GET /auth/oidc/login | POST /v1/sessions/oidc/start, then POST /v1/oidc/results after the callback |
| POST /me/totp/setup or /me/totp/confirm | POST /v1/accounts/current/totp-enrollments or POST /v1/accounts/current/totp-enrollments/confirm |
| POST /me/totp/disable | POST /v1/accounts/current/totp/disable |
| POST /me/password or /me/delete | POST /v1/accounts/current/password or POST /v1/accounts/current/deletion |
| GET /tokens | GET /v1/accounts/current/api-keys |
| POST /tokens | POST /v1/accounts/current/api-keys |
| DELETE /tokens/{token_id} | DELETE /v1/accounts/current/api-keys/{id} |

GET /me, the signup and provider settings reads and GET /mcp/refusals remain available. Deletion returns 202. The worker retries picture removal before deleting the owner and erasing credentials.

Before upgrading the shared accounts library, stop deletion traffic, stop all API pods, run `/server migrate` and upgrade all workers and replicas together. My Wishes runs migrations in `public`. For the upgrade from accounts-go v0.3.0 to v0.6.0, reserve all seven schemas in rows 1 through 7 of the [Rollback for public column](https://github.com/ostendorf-cloud/accounts-go/blob/v0.6.0/docs/design.md#L356-L364). The deletion links migration uses `accounts_go_deletion_links_rollback`.

For accounts-go v0.9.0 and UI 0.19.0, drain traffic and stop all replicas and workers. Back up PostgreSQL and reserve `accounts_go_mobile_rollback` and `accounts_go_profile_seed_rollback` in addition to the earlier schemas. Run `/server migrate` once under the existing cutover lock. Verify version `20261229211020` in `accounts_go_version` and check account IDs, linked identities, display names and private picture versions before restarting. Keep the original factor key as `initial`. Restart the API and browser together. Existing browser sessions remain valid. Restart any interrupted provider sign-in. My Wishes issues no mobile credentials. The shared mobile approval change does not affect browser sign-in.

During SMTP changes, keep the API stopped until all replicas have the same configuration. A request to send a link can otherwise delete the account immediately.

## Upgrade from My Wishes 0.4.0 to shared accounts

Run this procedure from the infrastructure repository for the release that switches both the API and the browser to accounts-go. The Helm hook cannot drain old pods.

1. Confirm that every replica runs the 0.4.0 compatibility release with the writable `public.sessions` view over `public.owner_sessions`.
2. Block traffic and writes, stop jobs and drain all replicas. Keep them stopped through verification.
3. Before the upgrade, run this query in the rollout script. If it fails or returns a count above zero, stop before Helm runs. Keycloak must supply a stable subject for every identity. Keep the original links for investigation.

   ```sql
   SELECT count(*) FROM public.owner_identities WHERE btrim(subject) = '';
   ```

4. Retain the original `MY_WISHES_TOTP_KEY` as version `initial`. Back up PostgreSQL and verify that the backup restores into an isolated database.
5. Run the migration hook. Check the applied versions in `goose_db_version` and `accounts_go_version` against the release. Confirm one `owner_accounts` row in `account_imports`. Compare counts for owners and accounts, identities, sessions, API tokens including revoked tokens, confirmed factors and their recovery codes. Owners restart unfinished factor setups and provider sign-ins.
6. Stage the matching API and browser. Verify the import and configuration with read-only checks before starting any worker or accepting writes. A worker can write as soon as the server starts.

Before the first application write, you can stop the new release, restore the verified backup and original key, then start the compatibility API and browser together. Helm rollback alone leaves the shared sessions table in place. Never run the preparation Down migration against it.

After any application write, or if you cannot rule one out, keep the old release stopped. Preserve the current database and fix the new release in place. Restoring the earlier backup could revive revoked access or deleted accounts.

## Checks

```sh
task check
```

Each check is its own task named `check:<name>`. CI runs one job per check, named like the check. Each job is a required status of `main`.

- `check:go-test` needs PostgreSQL. It starts one through Compose. Set `MY_WISHES_TEST_POSTGRES_URL` to a database that is already running to skip that. It also runs the guards of the blind owner view in `internal/blindness`.
- `check:web-i18n` and `check:landing-i18n` use the shared UI checker for both locales, template text and product spelling. `apps/app/i18n-check.mjs` requires the exact app name and checks API error and field error messages against the generated enums, including both unknown fallbacks. `apps/landing/i18n-check.mjs` also rejects developer instructions.
- `check:web-e2e` runs the static build in Chromium against a mock API in `apps/app/e2e/mock-api.ts`, with axe and a phone width. `task install:web-browsers` installs the browser.
- `check:landing-e2e` runs the static build of the landing page in Chromium, with axe and a phone width. `task landing:screenshots` and `task landing:og-images` make its pictures again when the app changes its look.
- `check:image-run` starts the built images as they ship and loads the app, the docs and the landing page in Chromium under their content security policy. With the default `VERSION=dev` the check builds `1.2.3-rc.1` so a missing build argument fails the release link check. To check a specific release, run `task check:image-run VERSION=1.2.3-rc.1`. To check the unlinked local build, run `task install:web-browsers` and then `python scripts/image_run.py "podman compose" --dev`. Substitute `docker compose` if needed.
- `check:docs-links` builds the documentation site and runs `duxt report` on it. `check:docs-i18n` fails when `docs/` and `docs/de/` differ in pages, front matter, headings, code blocks or links. A change that alters what a user sees changes the pages in both languages.
- `check:generate` and `check:web-generate` fail when the generated code is stale. `task generate` writes it again.
- `check:gitignore` fails when the `.gitignore` differs from the stacks in its managed region. `task gitignore:sync` renders the region again. Add own lines below the region, with a comment that says why.

## Commits and pull requests

- Conventional Commit: `type(scope): subject`, at most 72 characters.
- Every commit is signed and has a `Signed-off-by` line: `git commit -s`.
- Three checks guard this: `commit-subjects`, `commit-signoff` and `commit-signatures`.
- One feature per pull request, with its tests and its documentation.
- Pull requests are squash merged.

## Releases

Releases are cut with `release-me`. It keeps one release pull request open with the next version and the changelog. Merging that pull request tags the commit and creates the release as a draft. The workflow `release` builds four images in GHCR: `my-wishes-api`, `my-wishes-app`, `my-wishes-docs` and `my-wishes-landing`. Each image has native jobs for `linux/amd64` on `ubuntu-latest` and `linux/arm64` on `ubuntu-24.04-arm`. The shared workflow checks both platform manifests and their attestations before publishing and signing the version index. The index includes an SBOM per platform. After GitHub makes a stable release public, the promotion job moves `latest` to its signed index if that release is still current. `task release:next` shows the next version.

The `native-images` pull request workflow runs all eight builds with a read-only token. Check both jobs for each image in the pull request. The workflow publishes no images.

The release passes the version without the leading `v` as `VERSION` to each image build. Nuxt writes it into the app, documentation and landing page during generation. The footer displays the tag and links to its public GitHub release notes. Local builds with an unset, blank or `dev` value show `dev` without a link.

To verify a container image, set `image` to its GHCR reference including the index digest. Use the full `common-image.yaml` pin from the release workflow that published it.

```sh
cosign verify --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity https://github.com/ostendorf-cloud/workflows/.github/workflows/common-image.yaml@276a8791650b0023834d02d721ac3f2cc8f06e9b \
  --certificate-github-workflow-repository ostendorf-cloud/my-wishes \
  --certificate-github-workflow-ref refs/heads/main "$image"
```

For images published before the shared workflow, use `https://github.com/ostendorf-cloud/my-wishes/.github/workflows/release.yaml@refs/heads/main` as the certificate identity. The Helm chart and CLI archives continue to use that identity.

The workflow needs the variable `GH_APP_RELEASE_CLIENT_ID` and the secret `GH_APP_RELEASE_PRIVATE_KEY` of a GitHub App with write access to contents, pull requests and issues. Until they exist the release job is skipped. After the first release make the packages `my-wishes-api`, `my-wishes-app`, `my-wishes-docs` and `my-wishes-landing` public in the package settings.

If a release job fails, use **Re-run failed jobs** on the original run while its platform digest artifacts are available. If those artifacts expire, cut a new patch release.

## Command line releases

Run `task build:cli`, `task check:goreleaser` and `task check:release-build`.
The last command writes six unsigned snapshot archives and checksums to `dist/`.

The release workflow supplies `RELEASE_TAG`, `GITHUB_REPOSITORY`, `GH_TOKEN` and a temporary
`ATTEST_DIR` to `task release:assets`. The release App needs contents write
access to the release repository and a separate installation on
`ostendorf-cloud/homebrew-tap`. Configure `GH_APP_RELEASE_CLIENT_ID` and
`GH_APP_RELEASE_PRIVATE_KEY`. Only the tap job requests a tap token.
The release repository must be public for keyless signing.

The draft waits for images, chart, all archives, checksums and the signature
bundle. Provenance and the tap update can be retried independently. After
publication, `task release:highest` checks all public stable versions before
the pinned tap script publishes the formula.
