<div align="center">

<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/wordmark-dark.svg">
    <img src=".github/assets/wordmark.svg" alt="My Wishes" height="48">
  </picture>
</h1>

**With My Wishes, you share a wish list by link. Guests can take a wish without spoiling the surprise.**

[![License](https://img.shields.io/badge/license-Apache--2.0-00656e?style=flat-square&labelColor=24292f)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/ostendorf-cloud/my-wishes/check.yaml?label=CI&style=flat-square&labelColor=24292f)](https://github.com/ostendorf-cloud/my-wishes/actions/workflows/check.yaml)
[![Scorecard](https://img.shields.io/ossf-scorecard/github.com/ostendorf-cloud/my-wishes?label=scorecard&style=flat-square&labelColor=24292f&color=00656e)](https://scorecard.dev/viewer/?uri=github.com/ostendorf-cloud/my-wishes)

**[📚 Documentation](https://docs.my-wishes.de)** · **[🤝 Contributing](CONTRIBUTING.md)** · **[🔒 Security](SECURITY.md)**

</div>

---

## ✨ What it is

As the owner you make a list for an occasion and add wishes to it. You get your account through the OpenID Connect provider of the operator, or you sign up with an email address and a password when the operator opened sign-up. You turn on a guest link and send it to family and friends. A guest opens the link without an account, sees what is still open and takes a wish. A guest can give it back, change how many pieces they take and add a name of their choice.

A guest can also leave a comment on a wish. Only you read it, and you answer only that guest. Other guests see neither the comment nor the answer. A guest can delete their own comments, and you can delete any comment on your lists.

You never see what the guests took. The API does not send it to you, the database queries of your side do not read it, and tests fail when a change breaks that. So a gift stays a surprise.

- A wish can have one picture: JPEG, PNG, GIF or WebP, up to 5 MiB and 6000 pixels on a side. The API keeps it in an S3 compatible object store and serves it to you and to the guests of your list. The browser never talks to the store, and a picture says nothing about what a guest took. The server removes the place, the device and the time from a file that you upload. Instead of a file you can give a link to a picture: the server fetches it once, checks it like an upload and does not store the address. Each owner may upload 30 pictures in 10 minutes. A file or a picture link replaces the picture that came from a product link.
- Two languages, German and English, and a light, a dark and a system theme.
- A guest link is a secret. Revoke it or replace it and the old one stops working.
- A guest is known by a cookie in their browser. The server sets it with the first wish they take, pledge for or comment on, and opening a list sets none. It stores only a hash of the cookie's key.
- Guests can pool money for a wish with a price and one piece. Each guest pledges an amount, the pledges stop at the price, and the owner sees none of it.
- Passwords are hashed with Argon2id. Sessions live in PostgreSQL.
- Paste the link of a product page into the wish form to fill the wish. The server fetches the page, reads the title, the shop, the price and the picture, and stores the picture. You check the fields and save. Guests see the picture.
- In Your account, turn on the second factor, scan the QR code with an authenticator app, enter a code from it and save your recovery codes. My Wishes then asks for a code after password and provider sign-in.
- A password change ends all sessions. API keys stay valid.
- With mail delivery and a verified address, choose Send link under Your account → Delete account. Your account stays active until you confirm deletion within 30 minutes. You can withdraw the request while it is pending. Without either prerequisite, Delete account closes the account immediately. Once the account closes, all sessions and API keys stop working. The server retries cleanup in the background.

The app is a rebuild of an earlier app on a Go API and a Nuxt app.

## 📋 What you need

- A container engine with Compose, Podman or Docker.
- [mise](https://mise.jdx.dev) for the tools and [Task](https://taskfile.dev), which mise installs.

## 🚀 Quick start

```sh
mise install
# For Docker, run export COMPOSE="docker compose" first.
task up
```

Open <http://localhost:3000>, sign up (Compose opens sign-up), make a list and a wish, and create the guest link. The landing page of the product runs next to it at <http://localhost:3001>. Open the link in a private window to take the wish as a guest. Then look at your own view: it shows nothing of it. `curl localhost:9090/metrics | grep my_wishes_` lists the counters of the server.

`task down` stops it. Set `COMPOSE="docker compose"` when you use Docker.

To change the code, run `task dev` instead. It starts PostgreSQL and the object store (SeaweedFS) through Compose, the API with reload, the app with reload and the landing page with reload, and they open at the same addresses. `task dev:landing` starts only the landing page.

By default Compose binds these ports to 127.0.0.1: PostgreSQL 5432, the object store 8333, the API 8080, the metrics 9090, the app 3000, the landing page 3001 and the documentation at <http://localhost:3100>.

## 🔌 API keys and MCP

An AI assistant or a script can read your lists and wishes through the Model Context Protocol. Open "Your account" in the account menu, choose "API keys" and "New key" and enter a name. Enter `read` or `write` for the scope. Confirm your identity when asked. The app shows the key once, with the endpoint. Connect the client to `https://api.my-wishes.de/mcp` and send the key as `Authorization: Bearer <key>`.

A read key lists lists and reads a list with its wishes. A read and write key also creates and changes lists and wishes and deletes wishes. No MCP key deletes a list, shares it or shows what guests took. Calls the server refuses for a valid key show under "Refused calls" for 90 days. [`skills/my-wishes-mcp`](skills/my-wishes-mcp/SKILL.md) tells an agent how to connect, and [the decision record](decisions/0003-full-api-keys-for-owner-rest.md) gives the reasons.

## 💻 Command line

Install with `brew install ostendorf-cloud/tap/my-wishes` or download an archive from [Releases](https://github.com/ostendorf-cloud/my-wishes/releases). Choose Linux, macOS (darwin) or Windows and amd64 or arm64. Windows uses zip, the other systems use tar.gz.

For Linux amd64, set `version` to the release number without the leading `v`. Run each step in an empty directory with GitHub CLI and cosign 3. Check that the signature succeeds and the selected archive reports `OK` before unpacking it into your PATH. The last command checks provenance when available. A failed attestation does not stop publication.

```sh
repo=ostendorf-cloud/my-wishes
archive=my-wishes_linux_amd64.tar.gz
sums="my-wishes_${version}_checksums.txt"
gh release download "v$version" --repo "$repo" -p "$archive" -p "$sums" -p "$sums.sigstore.json"
cosign verify-blob "$sums" --bundle "$sums.sigstore.json" \
  --certificate-identity "https://github.com/$repo/.github/workflows/release.yaml@refs/heads/main" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
sha256sum --ignore-missing -c "$sums"
gh attestation verify "$archive" --repo "$repo"
```

Create a `full` key under Your account → API keys in the browser. It can share and delete lists. Run `my-wishes context create home` and paste the key at the prompt. For your own server add `--server` with the full API base, for example `https://wishes.example.com/api`. See the [command line reference](https://docs.my-wishes.de/en-US/reference/command-line).

## ⚙️ Configuration

The API reads its settings from environment variables. Invalid settings stop startup. Check the server log for configuration errors.

| Variable | Default | Meaning |
| --- | --- | --- |
| `MY_WISHES_DATABASE_URL` | required | PostgreSQL connection string. `MY_WISHES_DATABASE_URL_FILE` reads it from a file. |
| `MY_WISHES_TOTP_KEY` | required | The key that encrypts the second factor secrets in the database: the base64 of exactly 32 bytes, made with `openssl rand -base64 32`. `MY_WISHES_TOTP_KEY_FILE` reads it from a file. There is one key and no key rotation: when the key is lost or changed, every enabled second factor stops working and its owner can no longer sign in. The operator lets such an owner back in with `reset-password --remove-second-factor`. |
| `MY_WISHES_LISTEN_ADDR` | `:8080` | Address of the API. |
| `MY_WISHES_METRICS_ADDR` | `:9090` | Address of `/healthz`, `/readyz` and `/metrics`. It must differ from the API address. |
| `MY_WISHES_ALLOWED_ORIGINS` | required to serve | Origins of the app, for example `https://wishes.example.com`. A change from another origin is refused. |
| `MY_WISHES_API_URL` | empty | Optional HTTPS origin of the API, such as `https://api.my-wishes.de`. HTTP works on localhost. |
| `MY_WISHES_ALLOWED_HOSTS` | required to serve | App host names, with the API host allowed automatically, for example `wishes.example.com`. |
| `MY_WISHES_INSECURE_COOKIES` | `false` | Plain http on localhost only: drops `Secure` and the `__Host-` prefix of the cookies. The server refuses it for any other origin. |
| `MY_WISHES_SESSION_TTL` | `720h` | How long a session lives. |
| `MY_WISHES_SIGNUP_ENABLED` | `false` | Anyone may create an account with an email address and a password, see [Who gets an account](#-who-gets-an-account). |
| `MY_WISHES_AUTH_ATTEMPTS` | `10` | Signups and logins one client may try in the window. |
| `MY_WISHES_AUTH_WINDOW` | `15m` | The window of the attempts. |
| `MY_WISHES_GUEST_WRITES` | `30` | Writes (comments, reservations, pledges and their removal) one client address may make on one shared list in the window. |
| `MY_WISHES_GUEST_WINDOW` | `10m` | The window of the guest writes. |
| `MY_WISHES_CLIENT_IP_HEADER` | none | Header of a trusted proxy with the address of the client, for the limits above. |
| `MY_WISHES_DATABASE_WAIT` | `60s` | How long a command waits for the database at start. |
| `MY_WISHES_SHUTDOWN_DRAIN_DELAY` | `0s` | How long the server fails readiness before it closes the listener. |
| `MY_WISHES_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`. |
| `MY_WISHES_OBJECT_STORE_ENDPOINT` | none | Address of the S3 compatible object store for the pictures, for example `http://seaweedfs:8333`. Empty turns pictures off: every picture request answers `503` and no wish has a picture. |
| `MY_WISHES_OBJECT_STORE_REGION` | `us-east-1` | Region of the store. It is part of the signature of every request. |
| `MY_WISHES_OBJECT_STORE_BUCKET` | required with an endpoint | The bucket of the pictures. It must exist. |
| `MY_WISHES_OBJECT_STORE_ACCESS_KEY` | required with an endpoint | Access key. `MY_WISHES_OBJECT_STORE_ACCESS_KEY_FILE` reads it from a file. |
| `MY_WISHES_OBJECT_STORE_SECRET_KEY` | required with an endpoint | Secret key. `MY_WISHES_OBJECT_STORE_SECRET_KEY_FILE` reads it from a file. |
| `MY_WISHES_OIDC_ISSUER` | none | URL of the OpenID Connect issuer. Sign-in through a provider is on when this, the client ID, the secret and the redirect URL are set. A partial setting stops the start. The URL is `https`, or `http` for localhost. |
| `MY_WISHES_OIDC_CLIENT_ID` | none | Client ID the provider gave to the API. |
| `MY_WISHES_OIDC_CLIENT_SECRET` | none | Client secret. `MY_WISHES_OIDC_CLIENT_SECRET_FILE` reads it from a file. |
| `MY_WISHES_OIDC_REDIRECT_URL` | none | The callback the provider returns the browser to: `https://api.my-wishes.de/auth/oidc/callback` or `https://<host>/api/auth/oidc/callback`. |
| `MY_WISHES_SMTP_HOST` | empty | Enable [account mail](docs/04.reference/3.account-mail.md) with a host and `MY_WISHES_SMTP_FROM`. Stop all API replicas before changing mail settings. |
| `MY_WISHES_OIDC_ICON` | empty | Set `keycloak` for the Keycloak logo. Google and Microsoft use the issuer host. Other issuers show a key. |
| `MY_WISHES_OIDC_NAME` | host of the issuer | Name on the button "Sign in with …". |
| `MY_WISHES_OIDC_REQUIRED_VALUE` | none | The group, or other value, that the claim must hold at each sign-in through the provider, for example `Wishes`. Empty means no limit. A value without a provider stops the start. |
| `MY_WISHES_OIDC_REQUIRED_CLAIM` | `groups` | Name of the claim in the ID token that holds the required value. A claim without a value or without a provider stops the start. |

The app image is [static-server](https://github.com/ostendorf-cloud/static-server) with the built app. It reads these variables:

| Variable | Meaning |
| --- | --- |
| `STATIC_SERVER_VAR_API_URL` | Full API base, such as `https://api.my-wishes.de`. Empty uses `/api` on the app host. |
| `STATIC_SERVER_VAR_IMPRINT_URL` | Address of the imprint. The footer shows no link while it is empty. |
| `STATIC_SERVER_VAR_PRIVACY_URL` | Address of the privacy policy. The footer shows no link while it is empty. |
| `STATIC_SERVER_VAR_DOCS_URL` | Address of the documentation. The footer links it in the language of the page and shows no link while it is empty. |
| `STATIC_SERVER_PUBLIC_URL` | Public address, when the app runs below a path. |

## 👤 Who gets an account

Sign-up with an email address and a password is closed unless `MY_WISHES_SIGNUP_ENABLED` is `true` (chart: `api.signupEnabled`). While it is closed, the app shows no sign-up and the API answers `403 forbidden`. Accounts that exist still sign in with their password. New accounts come through the [OpenID Connect provider](#-sign-in-with-oidc), and `MY_WISHES_OIDC_REQUIRED_VALUE` limits them to a group.

To make the first account of an installation without a provider:

1. Set `MY_WISHES_SIGNUP_ENABLED=true` (chart: `api.signupEnabled=true`) and restart or upgrade.
2. Create the account in the app.
3. Set it back to `false` and restart or upgrade again.

Anyone who reaches the address can sign up between steps 1 and 3, so do this before the address is public.

### 🔑 Sign in with OIDC

An operator can set one OpenID Connect provider. Owners then sign in through it, and a first sign-in creates an account, also while sign-up is closed. The flow is the authorization code flow with PKCE, `state` and `nonce`, and the scopes are `openid email`. A sign-in also asks for `profile` when the metadata of the provider lists that scope.

- Register the redirect URL at the provider: `https://api.my-wishes.de/auth/oidc/callback` or `https://<host>/api/auth/oidc/callback`, and for `task dev` `http://localhost:3000/api/auth/oidc/callback`. `helm install` prints it too.
- An owner is identified by the issuer and the subject of the provider, not by the email address.
- Set `MY_WISHES_OIDC_NAME` for the button and `MY_WISHES_OIDC_ICON=keycloak` for Keycloak.
- A new identity needs a verified address. If an account already uses it, sign in to that account and choose Connect under Your account → Linked sign-ins. My Wishes never links by email. A linked account still requires its second factor.
- Keycloak returns the browser to the app through the registered callback. Keep the same tab open. Connecting or disconnecting a provider requires fresh proof. Keycloak must return `auth_time` when asked to authenticate again.
- With `MY_WISHES_OIDC_REQUIRED_VALUE` set, every sign-in needs the value in the claim of the **ID token**: a text equal to it, or a list that has it, with the same upper and lower case. Otherwise nothing is signed in, linked or created. My Wishes requests no extra scope for the claim, so the provider must send it without one.
- In Keycloak, add a mapper of the type "Group Membership" with the claim name `groups` and "Add to ID token" on. With "Full group path" on, the value is `/Name`, not `Name`.
- Losing the group stops the next sign-in. A running session lasts until `MY_WISHES_SESSION_TTL` ends (30 days by default), and API keys work until they are revoked.
- Signing out ends only the session of My Wishes, not the one at the provider.
- The footer links the privacy policy that `STATIC_SERVER_VAR_PRIVACY_URL` (`legal.privacyUrl` in the chart) names: the page of the landing page or any other address. The button on the sign-in page names the provider, and the privacy policy says what it receives and names the cookie `__Host-wishlist_oidc` that holds the state of a sign-in for at most five minutes.

### 🛟 Let a locked-out owner back in

An owner who forgot the password, or lost the second factor with all recovery codes, gets a new password from the operator. `/server reset-password <email>` in the container of the API sets one and prints it once. It ends every session and revokes every API key of the account. `--remove-second-factor` before the address also removes the second factor. See [the command](https://docs.my-wishes.de/en-US/reference/reset-password-command).

The landing page of the product, `apps/landing`, is a prerendered Nuxt site in English and German with its own image on static-server. It links to the app and describes what the product does. Old guest links of the form `/s/<token>` are not redirected there: the landing page answers them with its 404 page. Its image reads these variables:

| Variable | Default | Meaning |
| --- | --- | --- |
| `STATIC_SERVER_PUBLIC_URL` | `https://my-wishes.de` | Public address of the landing page. |
| `STATIC_SERVER_VAR_APP_URL` | `https://app.my-wishes.de` | Address that the buttons "Open the app" open. It is only a link. |
| `STATIC_SERVER_VAR_REPOSITORY_URL` | `https://github.com/ostendorf-cloud/my-wishes` | Address of the source code in the footer. |
| `STATIC_SERVER_VAR_IMPRINT_URL` | none | Address of the imprint. The footer shows no link while it is empty. |
| `STATIC_SERVER_VAR_PRIVACY_URL` | none | Address of the privacy policy. The footer shows no link while it is empty. |
| `STATIC_SERVER_VAR_OPERATOR_NAME`, `_STREET`, `_POSTAL_CODE`, `_CITY`, `_EMAIL` | none | The operator on `/imprint` and `/privacy`. The pages show their text only when all five are set. ASCII only. |
| `STATIC_SERVER_VAR_OPERATOR_COUNTRY`, `_PHONE`, `_REPRESENTATIVE`, `_REGISTER`, `_VAT_ID`, `_CONTENT_RESPONSIBLE`, `_DATA_PROTECTION` | none | Further lines of the operator. Each one shows when it is set. |
| `STATIC_SERVER_VAR_PRIVACY_SELF_HOSTING`, `_HETZNER_HOSTING`, `_CLOUDFLARE`, `_HETZNER_MAIL` | none | Blocks of the privacy page: hosting on own hardware in Germany, hosting on a rented server in the European Union, Cloudflare in front of the site, a mail server at Hetzner. Any value turns a block on, also `false`. |
| `STATIC_SERVER_VAR_PRIVACY_HETZNER_DATABASE_BACKUP_DAYS` | none | Maximum days a deleted record stays in database backups at Hetzner Online GmbH in Germany. Add the interval between backups to the retention period. Use whole days. Leave empty to omit the text. `0` shows “0 days”. |
| `STATIC_SERVER_VAR_PRIVACY_HETZNER_FILE_BACKUP_DAYS` | none | Maximum days a deleted or replaced wish picture stays in copies that expire automatically at Hetzner Online GmbH in Germany. Add the interval between backups to the retention period. Use whole days. Leave empty to omit the text. `0` shows “0 days”. |
| `STATIC_SERVER_VAR_PRIVACY_HETZNER_FILE_LOCK_DAYS` | none | Days each copy of a wish picture at Hetzner Online GmbH in Germany is locked, counted from the time of copying. Use this when copies stay until someone deletes them. Use whole days. Leave empty to omit the text. `0` shows “0 days”. |

The landing page has its own imprint under `/imprint` and its own privacy page under `/privacy`. To link them, set the two addresses to them, for example `https://example.com/imprint`. The texts describe the sites of their author. If you run an installation of your own, set `STATIC_SERVER_VAR_IMPRINT_URL` and `STATIC_SERVER_VAR_PRIVACY_URL` to pages of your own and leave the operator empty. The legal texts are not part of the Apache license, see [NOTICE](NOTICE).

The pictures of the hero come from the real app. `task landing:screenshots` builds the app, starts its mock API and takes the pictures in both languages and themes at 1280 and 2560 pixels into `apps/landing/public/screenshots`. It also takes the picture of the tiles for the documentation into `apps/docs/public/pictures`. `task landing:og-images` cuts the pictures for link previews from the screenshots into `apps/landing/public/og`. All pictures are committed, so run both tasks again when the look of the app changes.

The API fetches shop pages and picture links, so it needs outbound access on the ports 80 and 443. Without it, filling a wish from a link answers `preview_failed`, a picture link answers `picture_link_failed` and the API cannot reach an HTTPS sign-in provider on port 443.

The metrics endpoint exposes these application counters alongside HTTP and Go metrics.

| Counter | What it counts |
| --- | --- |
| `my_wishes_accounts_created_total` | Accounts created by sign-up or a first sign-in through the provider |
| `my_wishes_lists_created_total` | Lists created |
| `my_wishes_wishes_created_total` | Wishes created |
| `my_wishes_share_tokens_set_total` | Guest links created or replaced |
| `my_wishes_wishes_reserved_total` | Reservations that guests made, without later changes to them |
| `my_wishes_wish_previews_total` | Shop previews by `result` (`ok`, `unreadable`, `invalid`, `failed` or `limited`) |
| `my_wishes_api_tokens_created_total` | API keys created |
| `my_wishes_mcp_refusals_total` | MCP calls refused for a valid key |
| `my_wishes_mcp_auth_failures_total` | MCP requests with a missing, unknown or revoked key |

Only the preview counter has a label. The server exports all preview results at zero on startup.

## ☸️ Install with Helm

The chart `charts/my-wishes` installs the API, the app and a migration Job that runs before every install and upgrade. It can also run the documentation site (`docs.enabled`) and the landing page (`landing.enabled`). It does not install PostgreSQL: the connection string comes from a Secret that you create, and so does the key of the second factor secrets (`MY_WISHES_TOTP_KEY`).

The example installs the published chart 0.6.1. `CHART_VERSION` is the version of a [release](https://github.com/ostendorf-cloud/my-wishes/releases) without the leading `v`. Check the [upgrade instructions](CONTRIBUTING.md#upgrade-from-my-wishes-040-to-shared-accounts) before upgrading an existing installation. For a new installation you need Helm, kubectl, an Ingress controller, HTTPS for your host and a reachable PostgreSQL database. Replace the example host and database URL. For PostgreSQL outside the cluster, include a values file with `networkPolicyDatabaseTo` set to the database IP range using `ipBlock`. Keep the second factor key across upgrades.

```sh
CHART_VERSION=0.6.1
kubectl create namespace my-wishes
kubectl --namespace my-wishes create secret generic my-wishes-database \
  --from-literal=database-url='postgres://user:password@postgres.example.com:5432/my_wishes?sslmode=require'
kubectl --namespace my-wishes create secret generic my-wishes-totp \
  --from-literal=totp-key="$(openssl rand -base64 32)"

helm install my-wishes oci://ghcr.io/ostendorf-cloud/charts/my-wishes \
  --namespace my-wishes \
  --version "$CHART_VERSION" \
  --set host=wishes.example.com \
  --set database.existingSecret=my-wishes-database \
  --set totp.existingSecret=my-wishes-totp \
  --set ingress.enabled=true
```

Run `helm test my-wishes --namespace my-wishes` after the pods are ready. Open `https://wishes.example.com` on your chosen host and check for the sign-in page. See [Who gets an account](#-who-gets-an-account) before creating the first account.

Pictures of wishes need an S3 compatible object store with an existing bucket. The chart does not install one either. Without `objectStore.endpoint` pictures are off and every picture request answers 503. To turn them on, create a Secret with the two keys and add the three values:

```sh
kubectl --namespace my-wishes create secret generic my-wishes-object-store \
  --from-literal=access-key='...' --from-literal=secret-key='...'

  --set objectStore.endpoint=https://s3.example.com \
  --set objectStore.bucket=my-wishes-pictures \
  --set objectStore.existingSecret=my-wishes-object-store
```

Set `api.host` to serve the API at the root of a different host on the same site. The app host still routes `/api` to the API Service for a 410 response. Leave `api.host` empty to serve the API there. See the [upgrade instructions](CONTRIBUTING.md#browser-sign-in) before switching. The landing page is off by default. Turn it on with `--set landing.enabled=true --set landing.host=my-wishes.de`. It needs a host of its own and is never served on `host`, because the `__Host-` cookies of the app belong to that host. With `ingress.enabled` the Ingress gets a second rule for `landing.host`, and with `httpRoute.enabled` a second HTTPRoute. The values `landing.appUrl`, `landing.repositoryUrl` and `legal.*` set the links of the page, and the buttons open `https://` plus `host` when `landing.appUrl` is empty. Add `landing.host` to `ingress.tls` for a certificate. Values, network policies, the signature of the chart and `helm test` are in [charts/my-wishes/README.md](charts/my-wishes/README.md).

## 📚 Documentation

The user documentation is in English and German at [docs.my-wishes.de](https://docs.my-wishes.de). Its pages are the folder `docs`, and its API reference is built from `api/openapi.yaml`. The image `my-wishes-docs` is [static-server](https://github.com/ostendorf-cloud/static-server) with the built site. It reads `STATIC_SERVER_PUBLIC_URL`, `STATIC_SERVER_VAR_API_URL`, `STATIC_SERVER_VAR_IMPRINT_URL` and `STATIC_SERVER_VAR_PRIVACY_URL`, as the app image does. The chart turns it on with `docs.enabled` and `docs.host`, see [charts/my-wishes/README.md](charts/my-wishes/README.md). `task dev:docs` runs it with reload on `http://localhost:3100`.

## 🔒 Security

See [SECURITY.md](SECURITY.md) to report a vulnerability.

The server fetches the link of a shop page and the link of a picture itself. It connects to public addresses only and checks the address at the moment of the connection, so a name that resolves to an internal host, a redirect to one and a changing DNS answer are all refused. It follows at most five redirects, uses the ports 80 and 443, reads the first 4 MiB of a page, at most 2 MiB of the picture of a page and 5 MiB of a picture link, runs at most 4 previews at once, and gives up after 10 seconds. Each owner may make 20 previews and picture links together in 10 minutes, and a picture link also counts against the 30 pictures.

## 📄 License

[Apache-2.0](LICENSE). The legal texts of the landing page are content, all rights reserved, see [NOTICE](NOTICE).
