# my-wishes

The API server and web app of My Wishes, on one host or on two. PostgreSQL is not part of the chart.

**Homepage:** <https://github.com/ostendorf-cloud/my-wishes>

## What the chart installs

- The API (`my-wishes-api`) with its Service, a Service for its metrics port and a ServiceAccount.
- The web app (`my-wishes-app`, served by static-server) with the same three resources.
- On request (`docs.enabled`): the documentation site (`my-wishes-docs`, served by static-server) with the same three resources. It is off by default.
- With `landing.enabled`, the landing page (`my-wishes-landing`) has the same three resources. Set `landing.host` to a separate host.
- A migration Job that runs `migrate` before every install and upgrade, as a Helm hook.
- NetworkPolicies for the API, the app, the docs, the landing page and the migration, on by default.
- On request: an Ingress or a Gateway API HTTPRoute, PodDisruptionBudgets and ServiceMonitors.

The chart does not install PostgreSQL, a Gateway or an ingress controller.

## Install

The chart is published as an OCI artifact, signed with keyless `cosign`. Set `CHART_VERSION` to the release version without the leading `v`. Replace the host and database URL. For an external database, supply a values file with its address range in `networkPolicyDatabaseTo`. Create both Secrets before installing the chart.

```sh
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

`database.existingSecret`, `totp.existingSecret` and `host` are required. The Secret of the database holds the connection string under the key `database.secretKey` (default `database-url`). The chart reads it as `MY_WISHES_DATABASE_URL` and never creates or logs it. The Secret of the second factor holds a key under `totp.secretKey` (default `totp-key`): the base64 of 32 random bytes, which the API reads as `MY_WISHES_TOTP_KEY`. Keep the key: when it is lost or changed, every enabled second factor stops working.

Verify the signature of the chart before you install it:

```sh
cosign verify ghcr.io/ostendorf-cloud/charts/my-wishes:"$CHART_VERSION" \
  --certificate-identity https://github.com/ostendorf-cloud/my-wishes/.github/workflows/release.yaml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## Upgrade from My Wishes 0.4.0 to shared accounts

Run this procedure from the infrastructure repository for the release that switches both the API and the browser to accounts-go. The Helm hook cannot drain old pods.

1. Confirm that every replica runs the 0.4.0 compatibility release with the writable `public.sessions` view over `public.owner_sessions`.
2. Block traffic and writes, stop jobs and drain all replicas. Keep them stopped through verification.
3. Before the upgrade, run this query in the rollout script. If it fails or returns a count above zero, stop before Helm runs. Keycloak must supply a stable subject for every identity. Keep the original links for investigation.

   ```sql
   SELECT count(*) FROM public.owner_identities WHERE btrim(subject) = '';
   ```

4. Retain the original `MY_WISHES_TOTP_KEY` as version `initial`. Back up PostgreSQL and verify that the backup restores into an isolated database.
5. Run the migration hook. Check the applied versions in `goose_db_version` and `accounts_go_version` against the release. Confirm one `owner_accounts` row in `account_imports`. Compare counts for owners and accounts, identities, sessions, API keys including revoked keys, confirmed factors and their recovery codes. Owners restart unfinished factor setups and provider sign-ins.
6. Stage the matching API and browser. Verify the import and configuration with read-only checks before starting any worker or accepting writes. A worker can write as soon as the server starts.

Before the first application write, you can stop the new release, restore the verified backup and original key, then start the compatibility API and browser together. Helm rollback alone leaves the shared sessions table in place. Never run the preparation Down migration against it.

After any application write, or if you cannot rule one out, keep the old release stopped. Preserve the current database and fix the new release in place. Restoring the earlier backup could revive revoked access or deleted accounts.

## App and API hosts

Leave `api.host` empty for one host. The app calls `/api` there. Set `api.host` to a separate host on the same site to serve the API at its root. The chart sets both `MY_WISHES_API_URL` and `STATIC_SERVER_VAR_API_URL` to its HTTPS origin. Allowed origins and hosts still name the app. The old path returns 410.

Register the new callback at `https://<api-host>/auth/oidc/callback` before switching. Provide TLS and a listener for the host. Everyone signs in again. Guests lose access to edit or delete previous reservations and comments, which stay visible.

The Ingress and the HTTPRoute both put the API path before `/`. If you route the host yourself, do the same, and end TLS in front of the Services.

Set `api.clientIpHeader` (for example `CF-Connecting-IP`) when a trusted proxy sits in front: the rate limits of the sign-in and of the guest writes count per client address.

## Who gets an account

Sign-up with an email address and a password is closed by default. With `api.signupEnabled=false` the app shows no sign-up and the API refuses it. Accounts that exist still sign in with their password.

With the provider of `oidc` set, a first sign-in creates an account. Set `oidc.requiredValue` to admit only accounts with a group, for example `Wishes`. The claim `groups` of the **ID token** must hold the value, or the claim that `oidc.requiredClaim` names. The comparison is exact. The API asks for the scopes `openid email`, and for `profile` when the provider lists it. The provider must put the claim into the ID token without another scope. In Keycloak, add a mapper of the type "Group Membership" with the claim name `groups` and "Add to ID token" on. With "Full group path" on, the value is `/Wishes`, not `Wishes`.

The group is checked at each sign-in through the provider. An account that lost it cannot sign in again. A running session lasts until `api.sessionTtl` ends (30 days by default), and API keys work until the owner deletes them.

To make the first account of an installation without a provider:

1. Open sign-up:

   ```sh
   helm upgrade my-wishes oci://ghcr.io/ostendorf-cloud/charts/my-wishes \
     --namespace my-wishes --version "$CHART_VERSION" --reuse-values --set api.signupEnabled=true
   ```

2. Create the account in the app.
3. Close sign-up again with the same command and `--set api.signupEnabled=false`.

Anyone who reaches the address can sign up between steps 1 and 3, so do this before the address is public.

## Pictures

The pictures of wishes live in an S3 compatible object store. The chart does not install one and does not create its Secret. Set `objectStore.endpoint`, `objectStore.bucket` and `objectStore.existingSecret` (keys `access-key` and `secret-key` by default) to turn them on. The bucket must exist. Without `objectStore.endpoint` pictures are off and every picture request answers `503`. The migration does not use the store.

## Documentation site

With `docs.enabled` the chart runs the image `my-wishes-docs`, the user documentation in English and German with the API reference. The docs live on a host of their own, `docs.host`, for example `docs.example.com`. The cookies of the app do not reach it. It sets cookies of its own only to remember a choice in the API reference. An empty `docs.host` creates no Ingress and no HTTPRoute, and the pod gets no public address.

- `ingress.enabled`, `ingress.className`, `httpRoute.enabled` and `httpRoute.parentRefs` apply to the docs too. The annotations and the TLS blocks of the docs Ingress are `docs.ingress.annotations` and `docs.ingress.tls`.
- `docs.path` serves the site below a path, for example `/docs`. No route rewrites it.
- `legal.imprintUrl` and `legal.privacyUrl` are the footer links of the docs too.
- The footer of the app links the docs in the language of the page. With `docs.enabled` and `docs.host` it links these docs. `app.docsUrl` names another address and wins.
- `docs.apiUrl` is the origin the "try it" page of the API reference may call. It is empty by default, so the content security policy of the docs allows no API origin. The CORS rules of the API allow only the origin of the app, so a call from the docs host fails in the browser even with the value set.

```sh
helm upgrade my-wishes oci://ghcr.io/ostendorf-cloud/charts/my-wishes \
  --namespace my-wishes \
  --version "$CHART_VERSION" \
  --reuse-values \
  --set docs.enabled=true \
  --set docs.host=docs.example.com
```

## Legal pages

The landing page has an imprint at `/imprint` and a privacy policy at `/privacy`. `legal.imprintUrl` and `legal.privacyUrl` are the addresses that the app, the docs and the landing page link. Empty means no link.

The text of the two pages describes the sites of their author. When you run My Wishes yourself, set the two addresses to pages of your own and leave `legal.operator` empty. The pages then show their title and no text.

With the values of `legal.operator` the two pages show their text. It needs `name`, `street`, `postalCode`, `city` and `email`. The switches `legal.privacySelfHosting`, `legal.privacyHetznerHosting`, `legal.privacyCloudflare` and `legal.privacyHetznerMail` choose what the privacy page says about the server, the proxy and the mail. These values reach the landing page only.

The privacy page shows how long Hetzner keeps database backups (`legal.privacyHetznerDatabaseBackupDays`) and copies of wish pictures that expire (`legal.privacyHetznerFileBackupDays`), and how long it locks copies of pictures (`legal.privacyHetznerFileLockDays`). Set each value in whole days or leave it at `0` to omit that text.

## Network policies

With `networkPolicyEnabled` (default `true`) the API, the app, the docs and the landing page accept connections on their HTTP port from the pod of `helm test` and from `networkPolicyHttpFrom` (every source when empty). Their metrics ports accept only `networkPolicyMetricsFrom`. The API and the migration may connect to the name server and to port 5432 of `networkPolicyDatabaseTo`, by default every pod of the cluster. Name the namespace of your PostgreSQL, or an `ipBlock` for a database outside the cluster. With `objectStore.endpoint` set, the API may also connect to the port of the endpoint on `networkPolicyObjectStoreTo`, by default every pod of the cluster. Name the namespace of the store, or an `ipBlock` for a store outside the cluster. The API may also connect to ports 80 and 443 of `networkPolicyPreviewTo`, by default every address, to read the shop page of a wish link and to download a picture link. The API refuses internal addresses itself. An empty list removes the preview rule. Other egress rules can still allow traffic on those ports. When OIDC is enabled, the API can reach `networkPolicyOidcTo` on TCP port 443. With `smtp.host` set, it can reach any destination on `smtp.port`.

## Test

`helm test <release>` starts a pod that requests `/healthz` through the app Service and through each enabled docs and landing Service. It also requests `/me` on `api.host` or `/api/me` on the shared host through the API Service. The API answers `401` without a session, which shows that the request reached it.

## Source Code

* <https://github.com/ostendorf-cloud/my-wishes>

## Requirements

Kubernetes: `>=1.30.0-0`

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| api.affinity | object | `{}` | Affinity of the API pods. |
| api.authAttempts | string | `""` | Signups and logins one client may try in `authWindow` (`MY_WISHES_AUTH_ATTEMPTS`). Empty uses the default of the server. |
| api.authWindow | string | `""` | Window of `authAttempts` (`MY_WISHES_AUTH_WINDOW`), for example `15m`. Empty uses the default of the server. |
| api.clientIpHeader | string | `""` | Header a trusted proxy sets to the client address, for example `CF-Connecting-IP` (`MY_WISHES_CLIENT_IP_HEADER`). The rate limits of the sign-in and of the guest writes key on the client address, so set it when a proxy sits in front. Empty uses the address of the connection. |
| api.databaseWait | string | `""` | How long a start waits for the database (`MY_WISHES_DATABASE_WAIT`), for example `60s`. Empty uses the default of the server. |
| api.extraEnv | list | `[]` | More environment variables of the API container, in the form of a container `env` list. An entry may use `valueFrom`. |
| api.guestWindow | string | `""` | Window of `guestWrites` (`MY_WISHES_GUEST_WINDOW`), for example `10m`. Empty uses the default of the server. |
| api.guestWrites | string | `""` | Writes one guest address may make on one list in `guestWindow` (`MY_WISHES_GUEST_WRITES`). Behind a proxy without `clientIpHeader`, all guests share the address of the proxy and so one budget per list. Empty uses the default of the server. |
| api.hardeningEnabled | bool | `true` | Harden the API pod and container: non-root user 65532, read-only root file system, no privilege escalation, all capabilities dropped, seccomp `RuntimeDefault`. With `false` the chart sets only `podSecurityContext` and `securityContext`. The migration Job and the test pod follow it. |
| api.host | string | `""` | Optional API host on the same site as the app for SameSite=Lax cookies. Empty serves the API below /api on the app host. |
| api.image.digest | string | `""` | Digest of the API image, for example `sha256:...`. It replaces the tag. |
| api.image.pullPolicy | string | `"IfNotPresent"` | Pull policy of the API image. |
| api.image.repository | string | `"ghcr.io/ostendorf-cloud/my-wishes-api"` | Repository of the API image. |
| api.image.tag | string | `""` | Tag of the API image. Empty means the `appVersion` of the chart. |
| api.ingress.annotations | object | `{}` | Annotations for the API Ingress. |
| api.ingress.tls | list | `[]` | TLS entries for the API Ingress. |
| api.logLevel | string | `"info"` | Log level: `debug`, `info`, `warn` or `error` (`MY_WISHES_LOG_LEVEL`). |
| api.nodeSelector | object | `{}` | Node selector of the API pods. |
| api.pdb | object | `{"enabled":false,"maxUnavailable":1}` | PodDisruptionBudget of the API. |
| api.pdb.enabled | bool | `false` | Create a PodDisruptionBudget. |
| api.pdb.maxUnavailable | int | `1` | Pods that may be unavailable during a voluntary disruption. |
| api.podAnnotations | object | `{}` | Annotations of the API pods. |
| api.podLabels | object | `{}` | Labels of the API pods. |
| api.podSecurityContext | object | `{}` | Security context of the API pod. Used only with `hardeningEnabled: false`. |
| api.replicaCount | int | `1` | Number of API pods. The server keeps its state in PostgreSQL, but the rate limits of the sign-in and of the guest writes count per pod. |
| api.resources | object | `{}` | Resources of the API container. Empty by default. Example: `{requests: {cpu: 100m, memory: 128Mi}, limits: {memory: 512Mi}}`, because turning a large photo needs the memory. A `GOMEMLIMIT` of `450MiB` in `extraEnv` makes Go free memory before this limit is reached. |
| api.securityContext | object | `{}` | Security context of the API container. Used only with `hardeningEnabled: false`. |
| api.serviceAccount | object | `{"annotations":{},"create":true,"name":""}` | Create a ServiceAccount for the API. |
| api.serviceAccount.annotations | object | `{}` | Annotations of the ServiceAccount. |
| api.serviceAccount.create | bool | `true` | Create the ServiceAccount. |
| api.serviceAccount.name | string | `""` | Name of the ServiceAccount. Empty means the name of the component. |
| api.sessionTtl | string | `""` | Lifetime of a session (`MY_WISHES_SESSION_TTL`), for example `720h`. Empty uses the default of the server. |
| api.shutdownDrainDelay | int | `5` | Seconds the server waits between failing `/readyz` and closing the listener (`MY_WISHES_SHUTDOWN_DRAIN_DELAY`), 0 to 60. The pod gets this plus 30 seconds to stop. |
| api.signupEnabled | bool | `false` | Let anyone who reaches the app create an account with an email address and a password (`MY_WISHES_SIGNUP_ENABLED`). With `false` the app shows no sign-up and the API refuses it. |
| api.tolerations | list | `[]` | Tolerations of the API pods. |
| apiPath | string | `"/api"` | Path routed to the API on the app host. With api.host set, this path returns 410. |
| app.affinity | object | `{}` | Affinity of the app pods. |
| app.behindTlsProxy | bool | `true` | Tell the server that a proxy ends TLS in front of it, so it sends `Strict-Transport-Security` (`STATIC_SERVER_BEHIND_TLS_PROXY`). |
| app.docsUrl | string | `""` | Address of the documentation that the footer of the app links, an absolute `https` or `http` address (`STATIC_SERVER_VAR_DOCS_URL`). The app appends the language of the page. Empty means the docs of this chart when `docs.enabled` is on and `docs.host` is set, else no link. |
| app.extraEnv | list | `[]` | More environment variables of the app container, in the form of a container `env` list. An entry may use `valueFrom`. |
| app.hardeningEnabled | bool | `true` | Harden the app pod and container: non-root user 65532, read-only root file system, no privilege escalation, all capabilities dropped, seccomp `RuntimeDefault`. With `false` the chart sets only `podSecurityContext` and `securityContext`. The test pod follows it. |
| app.image.digest | string | `""` | Digest of the app image, for example `sha256:...`. It replaces the tag. |
| app.image.pullPolicy | string | `"IfNotPresent"` | Pull policy of the app image. |
| app.image.repository | string | `"ghcr.io/ostendorf-cloud/my-wishes-app"` | Repository of the app image. |
| app.image.tag | string | `""` | Tag of the app image. Empty means the `appVersion` of the chart. |
| app.logLevel | string | `"info"` | Log level: `debug`, `info`, `warn` or `error` (`STATIC_SERVER_LOG_LEVEL`). |
| app.nodeSelector | object | `{}` | Node selector of the app pods. |
| app.pdb | object | `{"enabled":false,"maxUnavailable":1}` | PodDisruptionBudget of the app. |
| app.pdb.enabled | bool | `false` | Create a PodDisruptionBudget. |
| app.pdb.maxUnavailable | int | `1` | Pods that may be unavailable during a voluntary disruption. |
| app.podAnnotations | object | `{}` | Annotations of the app pods. |
| app.podLabels | object | `{}` | Labels of the app pods. |
| app.podSecurityContext | object | `{}` | Security context of the app pod. Used only with `hardeningEnabled: false`. |
| app.replicaCount | int | `1` | Number of app pods. The app is stateless. |
| app.resources | object | `{}` | Resources of the app container. Empty by default. Example: `{requests: {cpu: 20m, memory: 32Mi}, limits: {memory: 64Mi}}`. |
| app.securityContext | object | `{}` | Security context of the app container. Used only with `hardeningEnabled: false`. |
| app.serviceAccount | object | `{"annotations":{},"create":true,"name":""}` | Create a ServiceAccount for the app. |
| app.serviceAccount.annotations | object | `{}` | Annotations of the ServiceAccount. |
| app.serviceAccount.create | bool | `true` | Create the ServiceAccount. |
| app.serviceAccount.name | string | `""` | Name of the ServiceAccount. Empty means the name of the component. |
| app.tolerations | list | `[]` | Tolerations of the app pods. |
| database.existingSecret | string | `""` | Name of an existing Secret that holds the PostgreSQL connection string (`MY_WISHES_DATABASE_URL`). Required. The chart does not create it. |
| database.secretKey | string | `"database-url"` | Key in that Secret. |
| docs.affinity | object | `{}` | Affinity of the docs pods. |
| docs.apiUrl | string | `""` | Public origin of the API as the browser reaches it (`STATIC_SERVER_VAR_API_URL`), for example `https://wishes.example.com`. The "try it" page of the API reference calls it, so the content security policy of the docs allows it. Empty means no API origin in the policy. The API allows only the origin of the app in its CORS rules, so a call from the docs host fails in the browser even when this is set. |
| docs.behindTlsProxy | bool | `true` | Tell the server that a proxy ends TLS in front of it, so it sends `Strict-Transport-Security` (`STATIC_SERVER_BEHIND_TLS_PROXY`). |
| docs.enabled | bool | `false` | Deploy the documentation site. It is the docs image, built on static-server. Off by default. |
| docs.extraEnv | list | `[]` | More environment variables of the docs container, in the form of a container `env` list. An entry may use `valueFrom`. |
| docs.hardeningEnabled | bool | `true` | Harden the docs pod and container: non-root user 65532, read-only root file system, no privilege escalation, all capabilities dropped, seccomp `RuntimeDefault`. With `false` the chart sets only `podSecurityContext` and `securityContext`. The test pod follows it. |
| docs.host | string | `""` | Host of the docs Ingress and HTTPRoute, for example `docs.example.com`. The docs live on a host of their own, not on `host`. Empty creates no Ingress and no HTTPRoute, and the docs pod gets no public address. |
| docs.image.digest | string | `""` | Digest of the docs image, for example `sha256:...`. It replaces the tag. |
| docs.image.pullPolicy | string | `"IfNotPresent"` | Pull policy of the docs image. |
| docs.image.repository | string | `"ghcr.io/ostendorf-cloud/my-wishes-docs"` | Repository of the docs image. |
| docs.image.tag | string | `""` | Tag of the docs image. Empty means the `appVersion` of the chart. |
| docs.ingress.annotations | object | `{}` | Annotations of the docs Ingress. |
| docs.ingress.tls | list | `[]` | TLS blocks of the docs Ingress, for example `[{secretName: docs-tls, hosts: [docs.example.com]}]`. Empty adds none. |
| docs.logLevel | string | `"info"` | Log level: `debug`, `info`, `warn` or `error` (`STATIC_SERVER_LOG_LEVEL`). |
| docs.nodeSelector | object | `{}` | Node selector of the docs pods. |
| docs.path | string | `""` | Path prefix of the docs on their host, for example `/docs`. Empty means the root. The site serves itself below this path, so no route rewrites it. |
| docs.pdb | object | `{"enabled":false,"maxUnavailable":1}` | PodDisruptionBudget of the docs. |
| docs.pdb.enabled | bool | `false` | Create a PodDisruptionBudget. |
| docs.pdb.maxUnavailable | int | `1` | Pods that may be unavailable during a voluntary disruption. |
| docs.podAnnotations | object | `{}` | Annotations of the docs pods. |
| docs.podLabels | object | `{}` | Labels of the docs pods. |
| docs.podSecurityContext | object | `{}` | Security context of the docs pod. Used only with `hardeningEnabled: false`. |
| docs.replicaCount | int | `1` | Number of docs pods. The site is stateless. |
| docs.resources | object | `{}` | Resources of the docs container. Empty by default. Example: `{requests: {cpu: 20m, memory: 32Mi}, limits: {memory: 64Mi}}`. |
| docs.securityContext | object | `{}` | Security context of the docs container. Used only with `hardeningEnabled: false`. |
| docs.serviceAccount | object | `{"annotations":{},"create":true,"name":""}` | Create a ServiceAccount for the docs. |
| docs.serviceAccount.annotations | object | `{}` | Annotations of the ServiceAccount. |
| docs.serviceAccount.create | bool | `true` | Create the ServiceAccount. |
| docs.serviceAccount.name | string | `""` | Name of the ServiceAccount. Empty means the name of the component. |
| docs.tolerations | list | `[]` | Tolerations of the docs pods. |
| fullnameOverride | string | `""` | Replaces the whole resource name prefix. |
| host | string | `""` | HTTPS host of the app, for example `wishes.example.com`. |
| httpRoute.annotations | object | `{}` | Annotations of the HTTPRoute. |
| httpRoute.enabled | bool | `false` | Create a Gateway API HTTPRoute for the host: `apiPath` goes to the API, `/` to the app. It also creates the HTTPRoute of `docs.host` when the docs are on. With the landing page enabled, a second HTTPRoute sends `/` on `landing.host` to the landing page. The chart does not create the Gateway. |
| httpRoute.parentRefs | list | `[]` | Parent references of the HTTPRoute, for example `[{name: gateway, namespace: infra}]`. |
| imagePullSecrets | list | `[]` | Names of existing image pull Secrets, for example `[{name: registry-pull}]`. |
| ingress.annotations | object | `{}` | Annotations of the Ingress. |
| ingress.className | string | `""` | Ingress class, for example `nginx` or `traefik`. Empty uses the default class. |
| ingress.enabled | bool | `false` | Create an Ingress for the host: `apiPath` goes to the API, `/` to the app. It also creates the Ingress of `docs.host` when the docs are on. With the landing page enabled, a second rule sends `/` on `landing.host` to the landing page. |
| ingress.tls | list | `[]` | TLS blocks of the Ingress, for example `[{secretName: my-wishes-tls, hosts: [wishes.example.com]}]`. Empty adds none. |
| landing.affinity | object | `{}` | Affinity of the landing pods. |
| landing.appUrl | string | `""` | Address the buttons of the landing page open, for example `https://app.my-wishes.de` (`STATIC_SERVER_VAR_APP_URL`). Empty means `https://` plus `host` when `host` is set, else the default of the image. |
| landing.behindTlsProxy | bool | `true` | Tell the server that a proxy ends TLS in front of it, so it sends `Strict-Transport-Security` (`STATIC_SERVER_BEHIND_TLS_PROXY`). |
| landing.enabled | bool | `false` | Run the landing page of the product, a static site on its own host. It needs `host` of its own, `landing.host`. |
| landing.extraEnv | list | `[]` | More environment variables of the landing container, in the form of a container `env` list. An entry may use `valueFrom`. |
| landing.hardeningEnabled | bool | `true` | Harden the landing pod and container: non-root user 65532, read-only root file system, no privilege escalation, all capabilities dropped, seccomp `RuntimeDefault`. With `false` the chart sets only `podSecurityContext` and `securityContext`. |
| landing.host | string | `""` | The own host name of the landing page, for example `my-wishes.de` (`STATIC_SERVER_PUBLIC_URL` is `https://` plus this host). The landing page is never served on `host`, the `__Host-` cookies of the app belong to that host. Required when the landing page is enabled, and it must differ from `host`. |
| landing.image.digest | string | `""` | Digest of the landing image, for example `sha256:...`. It replaces the tag. |
| landing.image.pullPolicy | string | `"IfNotPresent"` | Pull policy of the landing image. |
| landing.image.repository | string | `"ghcr.io/ostendorf-cloud/my-wishes-landing"` | Repository of the landing image. |
| landing.image.tag | string | `""` | Tag of the landing image. Empty means the `appVersion` of the chart. |
| landing.logLevel | string | `"info"` | Log level: `debug`, `info`, `warn` or `error` (`STATIC_SERVER_LOG_LEVEL`). |
| landing.nodeSelector | object | `{}` | Node selector of the landing pods. |
| landing.pdb | object | `{"enabled":false,"maxUnavailable":1}` | PodDisruptionBudget of the landing page. |
| landing.pdb.enabled | bool | `false` | Create a PodDisruptionBudget. |
| landing.pdb.maxUnavailable | int | `1` | Pods that may be unavailable during a voluntary disruption. |
| landing.podAnnotations | object | `{}` | Annotations of the landing pods. |
| landing.podLabels | object | `{}` | Labels of the landing pods. |
| landing.podSecurityContext | object | `{}` | Security context of the landing pod. Used only with `hardeningEnabled: false`. |
| landing.replicaCount | int | `1` | Number of landing pods. The landing page is stateless. |
| landing.repositoryUrl | string | `""` | Address of the source repository (`STATIC_SERVER_VAR_REPOSITORY_URL`). Empty keeps the default of the image. |
| landing.resources | object | `{}` | Resources of the landing container. Empty by default. Example: `{requests: {cpu: 20m, memory: 32Mi}, limits: {memory: 64Mi}}`. |
| landing.securityContext | object | `{}` | Security context of the landing container. Used only with `hardeningEnabled: false`. |
| landing.serviceAccount | object | `{"annotations":{},"create":true,"name":""}` | Create a ServiceAccount for the landing page. |
| landing.serviceAccount.annotations | object | `{}` | Annotations of the ServiceAccount. |
| landing.serviceAccount.create | bool | `true` | Create the ServiceAccount. |
| landing.serviceAccount.name | string | `""` | Name of the ServiceAccount. Empty means the name of the component. |
| landing.tolerations | list | `[]` | Tolerations of the landing pods. |
| legal.imprintUrl | string | `""` | Address of the imprint, an absolute `https` or `http` address (`STATIC_SERVER_VAR_IMPRINT_URL`). Empty means no link. The landing page has this page itself at `/imprint`. |
| legal.operator.city | string | `""` | City. |
| legal.operator.contentResponsible | string | `""` | Person responsible for the content in the sense of Section 18(2) MStV, when it is not the operator. Optional: an empty value removes the line. |
| legal.operator.country | string | `""` | Country. Optional: an empty value removes the line. The German text shows no country. |
| legal.operator.dataProtection | string | `""` | Contact for questions about data protection, shown in the privacy policy. Optional: an empty value removes the line. |
| legal.operator.email | string | `""` | Email address. The imprint links it. |
| legal.operator.name | string | `""` | Name of the operator. |
| legal.operator.phone | string | `""` | Phone number. Optional: an empty value removes the line. |
| legal.operator.postalCode | string | `""` | Postal code. |
| legal.operator.register | string | `""` | Register entry. Optional: an empty value removes the section. |
| legal.operator.representative | string | `""` | Representative. Optional: an empty value removes the line. |
| legal.operator.street | string | `""` | Street and number. |
| legal.operator.vatId | string | `""` | VAT identification number. Optional: an empty value removes the section. |
| legal.privacyCloudflare | bool | `false` | The privacy page names Cloudflare. Set it to `true` when the host name goes through the proxy of Cloudflare and Cloudflare connects to the server with TLS. Leave it `false` when Cloudflare only answers DNS queries. |
| legal.privacyHetznerDatabaseBackupDays | int | `0` | Maximum days a deleted record stays in database backups at Hetzner Online GmbH in Germany. Add the interval between backups to the retention period. 0 shows no text. |
| legal.privacyHetznerFileBackupDays | int | `0` | Maximum days a deleted or replaced wish picture stays in copies that expire automatically at Hetzner Online GmbH in Germany. Add the interval between backups to the retention period. 0 shows no text. |
| legal.privacyHetznerFileLockDays | int | `0` | Days each copy of a wish picture at Hetzner Online GmbH in Germany is locked, counted from the time of copying. Use this when copies stay until someone deletes them. 0 shows no text. |
| legal.privacyHetznerHosting | bool | `false` | The privacy page says that the site runs on a server that you rent. Set it to `true` for a server rented in the European Union. |
| legal.privacyHetznerMail | bool | `false` | The privacy page says where mail to you is processed. Set it to `true` when you run your mail server on a server rented from Hetzner. |
| legal.privacySelfHosting | bool | `false` | The privacy page of the landing page says that the site runs on your own hardware. Set it to `true` for own hardware in Germany. With `privacyHetznerHosting` on too, that one wins. |
| legal.privacyUrl | string | `""` | Address of the privacy policy, an absolute `https` or `http` address (`STATIC_SERVER_VAR_PRIVACY_URL`). Empty means no link. The landing page has this page itself at `/privacy`. |
| migrate.activeDeadlineSeconds | int | `240` |  |
| migrate.backoffLimit | int | `2` | Times the migration Job retries before it fails. |
| migrate.resources | object | `{}` | Resources of the migration container. Empty by default. Example: `{requests: {cpu: 50m, memory: 64Mi}, limits: {memory: 128Mi}}`. |
| nameOverride | string | `""` | Replaces the chart name in resource names. |
| networkPolicyDatabaseTo | list | `[{"namespaceSelector":{}}]` | Peers the API and the migration may reach on port 5432, in the form of `NetworkPolicy` `to` entries, for example the namespace of PostgreSQL or an `ipBlock` for a database outside the cluster. The default is every pod of the cluster. DNS is always allowed. |
| networkPolicyEnabled | bool | `true` | Create a NetworkPolicy for the API, the app, the docs, the landing page and the migration. The policies of the app, the docs and the landing page limit ingress. The policies of the API and the migration limit ingress and egress. |
| networkPolicyHttpFrom | list | `[]` | Peers that may reach the HTTP ports, in the form of `NetworkPolicy` `from` entries, for example the namespace of the ingress controller. Empty allows every source. |
| networkPolicyMetricsFrom | list | `[]` | Peers that may reach the metrics ports, in the form of `NetworkPolicy` `from` entries. Empty creates no rule for the ports, so no source may reach them. |
| networkPolicyObjectStoreTo | list | `[{"namespaceSelector":{}}]` | Peers the API may reach on the port of `objectStore.endpoint`, in the form of `NetworkPolicy` `to` entries, for example the namespace of the store or an `ipBlock` for a store outside the cluster. The default is every pod of the cluster. Used only when the endpoint is set. |
| networkPolicyOidcTo | list | `[]` | Peers the API may reach on port 443 for the provider of `oidc`, in the form of `NetworkPolicy` `to` entries, for example an `ipBlock`. Used only with `oidc` set. The default is every destination, because the address of a provider is rarely stable. |
| networkPolicyPreviewTo | list | `[{"ipBlock":{"cidr":"0.0.0.0/0"}},{"ipBlock":{"cidr":"::/0"}}]` | Peers the API may reach on ports 80 and 443 to read a shop page for the preview of a wish and to download a picture link, in the form of `NetworkPolicy` `to` entries. The default is every address. The API refuses internal addresses itself. An empty list removes this rule. Other rules can still allow these ports. |
| objectStore.accessKeyKey | string | `"access-key"` | Key of the access key in that Secret. |
| objectStore.bucket | string | `""` | Bucket of the pictures (`MY_WISHES_OBJECT_STORE_BUCKET`). Required with an endpoint. It must exist. |
| objectStore.endpoint | string | `""` | Address of the S3 compatible object store of the wish pictures (`MY_WISHES_OBJECT_STORE_ENDPOINT`), an `http` or `https` URL such as `http://seaweedfs:8333`. Empty turns pictures off: every picture request answers 503. The chart does not install a store. |
| objectStore.existingSecret | string | `""` | Name of an existing Secret that holds the access key and the secret key of the store (`MY_WISHES_OBJECT_STORE_ACCESS_KEY`, `MY_WISHES_OBJECT_STORE_SECRET_KEY`). Required with an endpoint. The chart does not create it. |
| objectStore.region | string | `""` | Region of the store (`MY_WISHES_OBJECT_STORE_REGION`). Empty uses the server default `us-east-1`. |
| objectStore.secretKeyKey | string | `"secret-key"` | Key of the secret key in that Secret. |
| oidc.clientId | string | `""` | Client ID the provider gave to the API (`MY_WISHES_OIDC_CLIENT_ID`). |
| oidc.existingSecret | string | `""` | Name of an existing Secret that holds the client secret (`MY_WISHES_OIDC_CLIENT_SECRET`). The chart does not create it. |
| oidc.icon | string | `""` | Set `MY_WISHES_OIDC_ICON` to `keycloak` to show the Keycloak logo. Google and Microsoft use the issuer host. |
| oidc.issuer | string | `""` | URL of one OpenID Connect issuer, for example `https://id.example.com/realms/main` (`MY_WISHES_OIDC_ISSUER`). Set `issuer`, `clientId` and `existingSecret` together to let owners sign in through the provider. A first sign-in creates an account, also while `api.signupEnabled` is `false`. The chart refuses a partial setting. Register the redirect URL at the provider: `https://<host><apiPath>/auth/oidc/callback`, or `https://<api.host>/auth/oidc/callback` when `api.host` is set. `helm install` prints it. A new Keycloak identity needs verified email. If an account already uses the address, its owner signs in and links the provider under Your account, Linked sign-ins. Require fresh authentication with `auth_time` for provider changes. Name the provider and the cookie `__Host-wishlist_oidc` in the privacy policy behind `legal.privacyUrl`. |
| oidc.name | string | `""` | Name on the sign-in button (`MY_WISHES_OIDC_NAME`). Empty uses the host of the issuer. |
| oidc.requiredClaim | string | `""` | Name of the claim of the ID token that holds `requiredValue` (`MY_WISHES_OIDC_REQUIRED_CLAIM`). Empty means `groups`. Set it only with `requiredValue`. |
| oidc.requiredValue | string | `""` | Group, or other value, that the claim `requiredClaim` of the ID token must hold for every sign-in through the provider (`MY_WISHES_OIDC_REQUIRED_VALUE`). The comparison is exact, with upper and lower case. Empty means no limit. Needs the provider. |
| oidc.secretKey | string | `"client-secret"` | Key in that Secret. |
| service.type | string | `"ClusterIP"` | Service type of the two Services that carry the HTTP ports. The metrics ports have Services of their own, always of type ClusterIP. |
| serviceMonitorEnabled | bool | `false` | Create a ServiceMonitor for the API, the app, the docs and the landing page. It needs the CRD of the Prometheus Operator. |
| serviceMonitorInterval | string | `"30s"` | Scrape interval. |
| serviceMonitorLabels | object | `{}` | Extra labels of the ServiceMonitors, for example the release label the operator selects on. |
| smtp.existingSecret | string | `""` | Existing Secret with keys `user` and `password`. Empty disables authentication. |
| smtp.from | string | `""` | Sender mailbox. Required with a host. A bare address uses the name My Wishes. |
| smtp.host | string | `""` | SMTP hostname for email verification and account deletion. Empty disables mail. Change mail settings with all API pods stopped. |
| smtp.port | int | `587` | TCP port for SMTP. |
| smtp.tls | string | `"starttls"` | Require STARTTLS (`starttls`) or use TLS from the start (`tls`). |
| testImage.digest | string | `"sha256:7e4453d5b75226300a567e6b7b865d8c0da503d1550bbf5cd57849d69c8d9d4c"` | Digest of the test image. The default pins the tag. Renovate keeps all three values current. |
| testImage.repository | string | `"curlimages/curl"` | Repository of the image of `helm test`, a small image with `curl`. The test requests the app and the API through their Services. |
| testImage.tag | string | `"8.24.0"` | Tag of the test image. |
| totp.existingSecret | string | `""` | Name of an existing Secret that holds the key of the second factor secrets (`MY_WISHES_TOTP_KEY`): the base64 of 32 random bytes, for example from `openssl rand -base64 32`. Required. The chart does not create it. The API and migration job use the same bytes as version `initial`. Losing or changing the key makes every enabled second factor unusable. |
| totp.secretKey | string | `"totp-key"` | Key in that Secret. |
