// Generated from api/openapi.yaml by `task generate:web-client`. Do not edit.

export interface paths {
    "/v1/sign-in-methods": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Show available sign-in methods
         * @description Ignore credentials. List usable providers by ID. Password signup requires both password and signup.
         */
        get: operations["SignInMethods"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/sign-in-methods": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Inspect your sign-in methods
         * @description Page through linked identities in attachment order. Removal still requires fresh authentication.
         */
        get: operations["AccountSignInMethods"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/deletion": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read the deletion state
         * @description Tells before a request whether deletion needs an email link and whether a live link is waiting.
         */
        get: operations["GetDeletion"];
        put?: never;
        /**
         * Request account deletion
         * @description Supply the current password or a deletion challenge and any required second factor. With mail and a confirmed address the account stays usable until the person opens the emailed link and confirms within 30 minutes. A new request replaces the link. Otherwise the account is disabled at once. A 429 can also mean that the mail queue is full. Nothing is disabled then and the person can try again.
         */
        post: operations["DeleteAccount"];
        /**
         * Withdraw a deletion request
         * @description Invalidate the emailed link. Repeating the call or calling it without a live link also returns 204. An accepted deletion cannot be withdrawn.
         */
        delete: operations["WithdrawDeletion"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/account-deletions/preview": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Check a deletion link
         * @description Name the account behind the link without spending it. Needs no session. Wrong, expired, withdrawn, replaced and spent links all return 400.
         */
        post: operations["PreviewDeletion"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/account-deletions/confirm": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Confirm account deletion
         * @description Post after an explicit click and never on page load. Disables the account behind the link, whatever session the browser holds. Unusable links return 400. After 409 the link stays valid until it expires.
         */
        post: operations["ConfirmDeletion"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/email-confirmation": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Request address confirmation
         * @description Use only the current session address. Send an empty body.
         */
        post: operations["RequestEmailConfirmation"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/email-confirmations/confirm": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Confirm a mailbox
         * @description Consume a confirmation link without a session. Invalid links return 400.
         */
        post: operations["ConfirmEmail"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/deletion/oidc/start": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Reauthenticate for deletion
         * @description Choose a linked provider and navigate to the returned authorization URL.
         *
         *     In redirect mode the callback returns 303. POST /v1/oidc/results returns 202 with the challenge.
         */
        post: operations["StartDeletionOIDC"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/credential-changes/oidc/start": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Reauthenticate for a credential change
         * @description Choose a linked provider and navigate to the returned authorization URL.
         *
         *     In redirect mode the callback returns 303. POST /v1/oidc/results returns 202 with the challenge.
         */
        post: operations["StartCredentialOIDC"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/totp/recovery-codes": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Replace recovery codes
         * @description Replace all codes for an active enrollment.
         */
        post: operations["RegenerateRecoveryCodes"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/oidc/unlink": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Unlink a provider identity
         * @description Keep at least one usable sign-in method.
         */
        post: operations["UnlinkOIDC"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/profile": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read your profile
         * @description Prefer display_name, then join first_name and last_name, then use the full email and render initials locally when there is no picture.
         */
        get: operations["GetProfile"];
        /**
         * Set or clear your name
         * @description Supply at least one of first_name, last_name and display_name. Omission preserves a value and null clears it. Reject controls and trim outer whitespace before counting 1 to 100 code points.
         */
        put: operations["SetDisplayName"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/profile/picture": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Replace your picture
         * @description Send raw JPEG, PNG or static WebP up to 5 MiB, 8192 per side and 16 million pixels. JPEG files may contain up to 32 scans. Store a centered 256 by 256 JPEG up to 256 KiB.
         */
        put: operations["PutPicture"];
        post?: never;
        /**
         * Remove your picture
         * @description Clear the picture and retire its URL.
         */
        delete: operations["DeletePicture"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/{account_id}/pictures/{picture_version}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read a profile picture
         * @description Only the signed-in owner can use this URL with the current version. Check permission even for cached pictures. Return 404 for denied, absent or stale pictures.
         */
        get: operations["GetPicture"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/api-keys": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List your API keys
         * @description Return unrevoked keys in UUID order, including expired keys. Omit cursor for the first page.
         */
        get: operations["ListAPIKeys"];
        put?: never;
        /**
         * Create an API key
         * @description Supply a nonblank name and read, write or full scope. Expiry is forbidden.
         *     Policy refusal returns 403. The limit of 20 counts all unrevoked keys and returns 409 when full.
         *     Supply the trusted Origin and session CSRF proof. Copy the secret once.
         */
        post: operations["CreateAPIKey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/api-keys/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Revoke an API key
         * @description Supply the trusted Origin and session CSRF proof. Ignore absent, revoked and foreign IDs.
         */
        delete: operations["RevokeAPIKey"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Create an account
         * @description Start a session without verifying the mailbox. Return 403 if password login or signup is disabled.
         */
        post: operations["Signup"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/sessions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List live local sessions
         * @description Cookie only. Newest first without extending idle time. Times are UTC. Last use defaults to creation. Empty next_cursor ends the list. Invalid pages return 400 invalid, missing or expired sessions 401 unauthorized and denied access 403 forbidden. Allow GET, POST.
         */
        get: operations["ListSessions"];
        put?: never;
        /**
         * Sign in
         * @description Enrolled accounts must complete a challenge before receiving cookies. Return 403 if password login is disabled.
         */
        post: operations["Login"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/sessions/logout-all": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * End all local sessions
         * @description For example, POST /v1/sessions/logout-all with no body, trusted Origin and matching CSRF cookie and header. Revoke every local session for this account and clear both cookies. Invalid body returns 400 invalid, missing session 401 unauthorized and failed proof 403 forbidden. Allow POST.
         */
        post: operations["LogoutAll"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/sessions/current": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read the current account
         * @description Return only ID and email.
         */
        get: operations["Current"];
        put?: never;
        post?: never;
        /**
         * Sign out
         * @description Revoke this session and clear both cookies. A successful response is empty.
         */
        delete: operations["Logout"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/password": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Replace the password
         * @description Change an existing password and revoke every session. API keys stay valid. Only the operator can set a first password with reset-password. Success has no body.
         */
        post: operations["ChangePassword"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/sessions/complete": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Complete sign-in
         * @description Spend one proof and the challenge together. A disabled password login returns 403 even for a pending challenge.
         */
        post: operations["CompleteLogin"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/totp-enrollments": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Start TOTP setup
         * @description Replace pending setup. Keep any active factor until confirmation.
         */
        post: operations["BeginTOTP"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/totp-enrollments/confirm": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Confirm TOTP setup
         * @description Spend the first step and revoke other sessions.
         */
        post: operations["ConfirmTOTP"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/totp/disable": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Turn off TOTP
         * @description Retire the current factor.
         */
        post: operations["DisableTOTP"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/sessions/oidc/start": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Start provider sign-in
         * @description Choose a configured provider. Navigate to the returned authorization URL.
         */
        post: operations["StartOIDC"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/accounts/current/oidc/start": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Link a provider to this session
         * @description Choose a configured provider. Navigate to the returned authorization URL.
         */
        post: operations["StartOIDCLink"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/oidc/results": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Redeem a provider result once
         * @description Send the attempt ID only in JSON (4096 bytes maximum) with the exact app Origin
         *     and current browser proof. Link and confirmation require the original session
         *     and CSRF cookie and header. Redeem before the earlier of five minutes from
         *     start and one minute from verification. A 403 oidc_refused means access denied,
         *     502 oidc_failed means provider failure and 410 oidc_stale means unavailable or spent.
         */
        post: operations["takeOIDCResult"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/signup": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get the sign-up settings
         * @description Tells the app whether anyone may create an account with an email address and a password.
         */
        get: operations["getSignupSettings"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/oidc": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get the OpenID Connect settings
         * @description Tells the login page whether the operator set up a provider, and how to name it.
         */
        get: operations["getOidcSettings"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/oidc/callback": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Finish the sign-in at the provider
         * @description Verify the Keycloak code, state, issuer, subject and configured claim.
         *     Return to /account/return without credentials in the URL. Redeem once at
         *     POST /v1/oidc/results with the original browser cookie and attempt ID.
         */
        get: operations["finishOidcLogin"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Get the signed-in owner
         * @description The owner of the session.
         */
        get: operations["getMe"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/lists": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List the lists of the owner
         * @description The lists of the owner, the newest first.
         */
        get: operations["listLists"];
        put?: never;
        /**
         * Create a list
         * @description Creates a list. It is not shared until the owner turns sharing on.
         */
        post: operations["createList"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/lists/{list_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        /**
         * Get a list with its wishes
         * @description The list and its wishes, in the order of the list.
         */
        get: operations["getList"];
        put?: never;
        post?: never;
        /**
         * Delete a list
         * @description Deletes the list with its wishes. Every share link of it stops working.
         */
        delete: operations["deleteList"];
        options?: never;
        head?: never;
        /**
         * Change a list
         * @description Changes the fields that the body names. An empty `event_date` clears the date.
         */
        patch: operations["updateList"];
        trace?: never;
    };
    "/lists/{list_id}/export-pdf": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Download a wish list as a PDF
         * @description Prints active wishes in saved order. English uses Letter and German uses A4.
         *     Anyone with the optional guest QR can open the shared list. Requesting it
         *     while sharing is off returns validation_failed. Export never enables sharing.
         *     If the font cannot display all printed characters, the export returns
         *     validation_failed for pdf_text.
         *     A document over the rendering limits (including 8 MiB of PDF data)
         *     returns payload_too_large.
         *     Exports share a per-owner limit across REST and MCP. A busy picture
         *     decoder or an exceeded request limit returns rate_limited.
         */
        post: operations["exportListPdf"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/lists/{list_id}/share": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Set or rotate the share link
         * @description Gives the list a new share token. A token handed out before stops working.
         */
        post: operations["shareList"];
        /**
         * Turn the share link off
         * @description Removes the share token. The old link answers `not_found` from then on.
         */
        delete: operations["unshareList"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/lists/{list_id}/wishes": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Add a wish to a list
         * @description Adds a wish at the end of the list.
         */
        post: operations["createWish"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/wishes/{wish_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /**
         * Get a wish
         * @description One wish of the owner.
         */
        get: operations["getWish"];
        put?: never;
        post?: never;
        /**
         * Delete a wish
         * @description Deletes the wish.
         */
        delete: operations["deleteWish"];
        options?: never;
        head?: never;
        /**
         * Change a wish
         * @description Changes the fields that the body names. `clear_price` removes the price.
         */
        patch: operations["updateWish"];
        trace?: never;
    };
    "/wishes/{wish_id}/picture-link": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Set the picture of a wish from a link
         * @description Fetches the file at the link once and stores it as the picture of the wish, replacing the
         *     one it had. The link must lead straight to a picture file, not to a page. The limits and
         *     checks of an upload apply, and the metadata is removed. The address is not stored.
         *
         *     The server fetches public addresses on port 80 and 443 only, and it checks the address at
         *     the moment of the connection. A blocked address, an unreachable host, a wrong status, a
         *     wrong type and a file that is too large, unreadable or over the pixel limits give the same
         *     answer, `picture_link_failed`, so the call cannot probe the network of the server. A call
         *     counts against both the limit of previews and the limit of uploads of the owner.
         */
        post: operations["setWishPictureFromLink"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/wishes/{wish_id}/picture": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /**
         * Get the picture of a wish
         * @description The bytes of the picture of a wish of the owner. The answer carries an `ETag`, and a request with a matching `If-None-Match` gets `304`. A wish without a picture, a wish of another owner and a missing object give the same `404`.
         */
        get: operations["getWishPicture"];
        /**
         * Set the picture of a wish
         * @description Stores the body as the picture of the wish and replaces the one it had. The body is the raw file, not a form. Send it as `application/octet-stream` or as any `image/*` type. The server ignores the type of the request and decides from the bytes. It removes the metadata and applies the orientation before it stores the picture. A WebP that must be turned is stored as JPEG, or as PNG when it has transparency. Answers `503` with `pictures_off` when the server runs without an object store. Uploads are limited per owner, and one picture at a time is turned. Past the limit, or when the wait for the turn is too long, the answer is `429 rate_limited` with `Retry-After`.
         */
        put: operations["setWishPicture"];
        post?: never;
        /**
         * Remove the picture of a wish
         * @description Removes the picture. A wish without a picture answers the same, so a repeated call is safe.
         */
        delete: operations["deleteWishPicture"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/lists/{list_id}/comments": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        /**
         * List the comments on a list
         * @description The comments on the wishes of the list with their answers, the oldest first. At most 1000 comments; `truncated` is true when there are more.
         */
        get: operations["listComments"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/comments/{comment_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                comment_id: components["parameters"]["CommentId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Delete a comment
         * @description Deletes the comment with its answers.
         */
        delete: operations["deleteComment"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/comments/{comment_id}/answers": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                comment_id: components["parameters"]["CommentId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Answer a comment
         * @description Adds an answer that only the author of the comment reads. A comment holds at most 50 answers, then the answer is `answer_limit`.
         */
        post: operations["answerComment"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/wish-previews": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Read a product from a shop link
         * @description Fetches the page at the link and returns the title, the shop, the price and the currency
         *     that it publishes. The server also downloads the picture of the page and stores it for
         *     the owner. `image_id` names it, and `createWish` or `updateWish` attach it to a wish. The
         *     call creates no wish. When the link has the query value `variant` and the page names that
         *     variant, its title, price and picture are returned.
         *
         *     The server reads a page up to 4 MiB and ignores what follows. A field that the page does
         *     not name is empty or `null`. A shop that refuses the server gives `200` with
         *     `unreadable: true`.
         *
         *     The server fetches public addresses on port 80 and 443 only, and it checks the address at
         *     the moment of the connection. A blocked address and a shop that cannot be reached give the
         *     same answer, `preview_failed`, so the call cannot probe the network of the server. A page
         *     without a picture, or with a picture that fails a check, gives `image_id: null`. A price
         *     that cannot be read gives `price_cents: null` and `currency: null`.
         *
         *     A picture that no wish uses is removed 24 hours after it was stored. An owner keeps at most
         *     20 such pictures: a new preview removes the oldest. Previews are limited per owner: past
         *     the limit the answer is `rate_limited`.
         */
        post: operations["previewWish"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/images/{image_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                image_id: components["parameters"]["ImageId"];
            };
            cookie?: never;
        };
        /**
         * Get a picture
         * @description The picture that a preview of the owner stored. The bytes of an ID never change, so the answer may be cached for a year.
         */
        get: operations["getImage"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/mcp/refusals": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * List the refused MCP calls
         * @description The newest 100 calls that the MCP endpoint refused for a valid token of the owner, the newest first. A call with a missing, unknown or revoked token has no owner and is not listed.
         */
        get: operations["listMcpRefusals"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
            };
            cookie?: never;
        };
        /**
         * Open a shared list
         * @description The list and its wishes with what is still available, and the reservations of the viewer, and the pledges of every guest. It sets no cookie.
         */
        get: operations["getSharedList"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/wishes/{wish_id}/reservation": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        get?: never;
        /**
         * Reserve a wish
         * @description Takes a number of pieces of the wish. A second call of the same guest changes the first reservation. A closed list refuses.
         */
        put: operations["reserveWish"];
        post?: never;
        /**
         * Release a reservation
         * @description Gives back the reservation of this guest. Works on a closed list too. Another guest's reservation is never touched.
         */
        delete: operations["releaseWish"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/wishes/{wish_id}/picture": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /**
         * Get the picture of a shared wish
         * @description The bytes of the picture of a wish on a shared list. It sets no cookie, reads no guest key and does not look at reservations, so a taken wish and a free wish give the same answer. A token that opens nothing, a wish of another list, an archived wish, a wish without a picture and a missing object all give the same `404`.
         */
        get: operations["getSharedWishPicture"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/images/{image_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                image_id: components["parameters"]["ImageId"];
            };
            cookie?: never;
        };
        /**
         * Get the picture of a wish
         * @description The picture of a wish on the shared list. A picture that no active wish of the list shows gives `not_found`. The bytes of an ID never change, so the answer may be cached for a year.
         */
        get: operations["getSharedImage"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/wishes/{wish_id}/pledge": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        get?: never;
        /**
         * Pledge an amount for a wish
         * @description Adds the amount of the guest to the pledges of a wish with one piece and a price. A second call of the same guest replaces the amount and the name. The pledges of all guests may not exceed the price, or the answer is `not_available`. A wish with a reservation answers `has_reservation`, a wish that cannot take pledges answers `not_pledgeable`, and a closed list refuses. Lowering a pledge always works on an open list.
         */
        put: operations["pledgeWish"];
        post?: never;
        /**
         * Withdraw a pledge
         * @description Removes the pledge of this guest. Works on a closed list too. Another guest's pledge is never touched.
         */
        delete: operations["withdrawPledge"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/wishes/{wish_id}/comments": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Comment on a wish
         * @description Adds a comment that only this guest and the owner of the list read. Mints the guest key like `reserveWish`. A closed list accepts comments. One guest has at most 50 comments on one wish, then the answer is `comment_limit`. A wish holds at most 200 comments of all guests, then the answer is `comment_limit` too.
         */
        post: operations["commentWish"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/shared/{token}/wishes/{wish_id}/comments/{comment_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
                comment_id: components["parameters"]["CommentId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        /**
         * Delete a comment
         * @description Deletes a comment of this guest with its answers. The comment of another guest is `not_found`.
         */
        delete: operations["deleteMyComment"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        SessionPage: {
            items: components["schemas"]["SessionInfo"][];
            next_cursor: string;
        };
        SessionInfo: {
            /** Format: date-time */
            created_at: string;
            /** Format: date-time */
            last_used_at: string;
            /** Format: date-time */
            expires_at: string;
            current: boolean;
        };
        Profile: {
            /** Format: uuid */
            account_id: string;
            readonly email: string;
            first_name: string | null;
            last_name: string | null;
            display_name: string | null;
            /** Format: uuid */
            picture_version: string | null;
        };
        SharedAccountOfferedMethods: {
            /** @example true */
            password: boolean;
            /** @example true */
            passkey: boolean;
            /** @example false */
            signup: boolean;
            /** @example false */
            password_reset: boolean;
            providers: components["schemas"]["SharedAccountSignInProvider"][];
        };
        SharedAccountSignInProvider: {
            /** @example keycloak */
            id: string;
            /**
             * @description Button icon. Treat missing or unknown values as oidc. Known values are google, microsoft, keycloak and oidc.
             * @example keycloak
             */
            kind?: string;
            /** @example Keycloak */
            display_name: string;
        };
        SharedAccountAccountMethods: {
            /** @example true */
            password_set: boolean;
            /** @example false */
            totp_enabled: boolean;
            /**
             * Format: int64
             * @example 0
             */
            recovery_codes_remaining: number;
            identities: {
                items: components["schemas"]["SharedAccountLinkedIdentity"][];
                /** @example  */
                next_cursor: string;
            };
        };
        SharedAccountLinkedIdentity: {
            /**
             * Format: uri
             * @description HTTPS account page for the configured linked issuer.
             */
            account_url?: string;
            provider: components["schemas"]["SharedAccountSignInProvider"] | null;
            /**
             * @description Supply this exact value and the configured provider ID to unlink.
             * @example person
             */
            subject: string;
            /** @example person@example.com */
            email: string | null;
            /**
             * Format: date-time
             * @example 2026-01-01T00:00:00Z
             */
            linked_at: string;
            /** @example true */
            removable: boolean;
        };
        SharedAccountDeletionResult: {
            /**
             * @description The account stays usable while confirmation_pending. It is disabled once accepted.
             * @example confirmation_pending
             * @enum {string}
             */
            status: "confirmation_pending" | "accepted";
        };
        SharedAccountDeletionStatus: {
            /**
             * @description False when mail is off or the address is unconfirmed. Deletion then takes effect with the request.
             * @example true
             */
            email_confirmation_required: boolean;
            /**
             * @description True while an emailed link can still confirm.
             * @example false
             */
            pending: boolean;
        };
        SharedAccountDeletionPreview: {
            /** @example reader@example.org */
            email: string;
            /**
             * Format: date-time
             * @example 2030-01-01T00:30:00Z
             */
            expires_at: string;
        };
        SharedAccountConfirmEmailInput: {
            /** @example AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA */
            token: string;
        };
        /**
         * @description Use one first factor and at most one code.
         * @example {
         *       "current_password": "synthetic example"
         *     }
         */
        SharedAccountDeletionProof: {
            challenge?: components["schemas"]["SharedAccountChallengeValue"];
            /** @example synthetic example */
            current_password?: string;
            totp_code?: components["schemas"]["SharedAccountAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
        };
        /**
         * @description Opaque proof bound to the first credential and operation.
         * @example AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
         */
        SharedAccountChallengeValue: string;
        /**
         * @description Six decimal digits from an authenticator.
         * @example 123456
         */
        SharedAccountAuthenticatorCode: string;
        SharedAccountProviderChoice: {
            /** @enum {boolean} */
            redirect: true;
            /** @enum {string} */
            provider: "keycloak";
        };
        SharedAccountAuthorization: {
            /**
             * Format: uuid
             * @description Nonsecret UUIDv7 returned only for redirect mode. Keep in this tab until redemption.
             * @example 01942ae0-65ad-7111-8111-123456789abc
             */
            attempt_id: string;
            /**
             * Format: uri
             * @example https://id.example.org/authorize
             */
            authorization_url: string;
        };
        SharedAccountCredentialProvider: {
            /** @enum {boolean} */
            redirect: true;
            operation: components["schemas"]["SharedAccountCredentialOperation"];
            /** @enum {string} */
            provider: "keycloak";
        };
        /**
         * @example link_oidc
         * @enum {string}
         */
        SharedAccountCredentialOperation: "link_oidc" | "unlink_oidc" | "change_password" | "setup_totp" | "disable_totp" | "regenerate_codes" | "create_api_key";
        SharedAccountCredentialProof: {
            challenge?: components["schemas"]["SharedAccountChallengeValue"];
            /** @example synthetic example */
            current_password?: string;
            totp_code?: components["schemas"]["SharedAccountAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
        };
        /** @description Single-use codes shown once on confirmation. */
        SharedAccountRecoveryCodes: {
            /**
             * @example [
             *       "abcde-23456-789ab-cdef0",
             *       "abcde-23456-789ab-cdef1",
             *       "abcde-23456-789ab-cdef2",
             *       "abcde-23456-789ab-cdef3",
             *       "abcde-23456-789ab-cdef4",
             *       "abcde-23456-789ab-cdef5",
             *       "abcde-23456-789ab-cdef6",
             *       "abcde-23456-789ab-cdef7",
             *       "abcde-23456-789ab-cdef8",
             *       "abcde-23456-789ab-cdef9"
             *     ]
             */
            recovery_codes: string[];
        };
        SharedAccountUnlinkInput: {
            /** @example keycloak */
            provider: string;
            /** @example member */
            subject: string;
            challenge?: components["schemas"]["SharedAccountChallengeValue"];
            /** @example synthetic example */
            current_password?: string;
            totp_code?: components["schemas"]["SharedAccountAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
        };
        SharedAccountAPIKeys: {
            items: components["schemas"]["SharedAccountAPIKey"][];
            /**
             * @description Empty on the final page.
             * @example
             */
            next_cursor: string;
        };
        SharedAccountAPIKey: {
            /** @example Reports */
            name: string;
            /**
             * @example read
             * @enum {string}
             */
            scope: "read" | "write" | "full";
            /**
             * Format: date-time
             * @example 2031-01-01T00:00:00Z
             */
            expires_at?: string;
            /**
             * Format: uuid
             * @example 54e54171-64ac-4739-a5b1-bb88ee9a78a3
             */
            id: string;
            /**
             * Format: date-time
             * @example 2030-01-01T00:00:00Z
             */
            created_at: string;
            /**
             * Format: date-time
             * @example 2030-01-01T00:00:00Z
             */
            updated_at: string;
            /**
             * Format: date-time
             * @example 2030-01-01T00:00:00Z
             */
            last_used_at?: string;
        };
        SharedAccountAPIKeyInput: {
            challenge?: components["schemas"]["SharedAccountChallengeValue"];
            /** @example synthetic example */
            current_password?: string;
            totp_code?: components["schemas"]["SharedAccountAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
            /** @example Reports */
            name: string;
            /**
             * @example read
             * @enum {string}
             */
            scope: "read" | "write" | "full";
        };
        SharedAccountAPIKeyGrant: {
            key: components["schemas"]["SharedAccountAPIKey"];
            /**
             * @description Copy once. Never log this value.
             * @example redacted
             */
            secret: string;
        };
        /** @description Password signup input. */
        SharedAccountRegistration: {
            email: components["schemas"]["SharedAccountEmail"];
            /** @example synthetic example */
            password: string;
        };
        /**
         * @description At most 254 UTF-8 bytes before trimming whitespace.
         * @example reader@example.org
         */
        SharedAccountEmail: string;
        /** @description Public account fields. The email may be unverified. */
        SharedAccountAccount: {
            /**
             * Format: uuid
             * @example 01942af0-2450-7011-8802-818191919191
             */
            id: string;
            /** @example reader@example.org */
            email: string;
        };
        /** @description Password login input. */
        SharedAccountCredentials: {
            email: components["schemas"]["SharedAccountEmail"];
            /** @example synthetic example */
            password: string;
        };
        /** @description First factor accepted. Complete sign-in or submit the credential or deletion proof for the initiating session. */
        SharedAccountChallenge: {
            challenge: components["schemas"]["SharedAccountChallengeValue"];
            /**
             * Format: date-time
             * @example 2027-01-01T10:05:00Z
             */
            expires_at: string;
        };
        SharedAccountReplacement: {
            challenge?: components["schemas"]["SharedAccountChallengeValue"];
            /** @example synthetic example */
            current_password?: string;
            totp_code?: components["schemas"]["SharedAccountAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
            /** @example different example */
            new_password: string;
        };
        /** @description Supply exactly one authenticator or recovery code. */
        SharedAccountCompletion: {
            challenge: components["schemas"]["SharedAccountChallengeValue"];
            totp_code?: components["schemas"]["SharedAccountAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
        };
        /** @description Private setup material for the authenticator. */
        SharedAccountProvisioning: {
            /**
             * Format: uri
             * @example otpauth://totp/Example:reader?secret=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
             */
            provisioning_uri: string;
            /**
             * Format: date-time
             * @example 2027-01-01T10:05:00Z
             */
            expires_at: string;
        };
        /** @description First proof for the pending secret. */
        SharedAccountConfirmation: {
            totp_code: components["schemas"]["SharedAccountAuthenticatorCode"];
        };
        SharedAccountLinkInput: {
            /** @enum {boolean} */
            redirect: true;
            /** @enum {string} */
            provider: "keycloak";
            challenge?: components["schemas"]["SharedAccountChallengeValue"];
            /** @example synthetic example */
            current_password?: string;
            totp_code?: components["schemas"]["SharedAccountAuthenticatorCode"];
            /**
             * @description Ten or twenty Crockford characters after removing ASCII spaces and hyphens.
             * @example abcde-23456
             */
            recovery_code?: string;
        };
        SharedAccountReturnChallenge: {
            /**
             * @example credential
             * @enum {string}
             */
            kind: "login" | "credential" | "deletion";
            operation?: components["schemas"]["SharedAccountCredentialOperation"];
            challenge: components["schemas"]["SharedAccountChallengeValue"];
            /**
             * Format: date-time
             * @example 2026-01-01T12:05:00Z
             */
            expires_at: string;
        };
        /** @description Clients branch on code. Detail is for display. */
        SharedAccountProblem: {
            /** @example 401 */
            status: number;
            /**
             * @example unauthorized
             * @enum {string}
             */
            code: "invalid" | "unauthorized" | "forbidden" | "fresh_authentication_required" | "missing" | "method" | "conflict" | "large" | "media" | "limited" | "internal" | "oidc_stale" | "oidc_failed" | "oidc_refused" | "deletion_refused";
            /**
             * @description Stable application code supplied only with deletion_refused.
             * @example last_owner
             */
            reason?: string;
            /** @example Authentication required. */
            detail: string;
        };
        /**
         * @description The stable code of an error.
         * @enum {string}
         */
        ErrorCode: "unauthenticated" | "forbidden" | "api_moved" | "origin_not_allowed" | "not_found" | "validation_failed" | "conflict" | "answer_limit" | "email_taken" | "signup_closed" | "list_closed" | "not_available" | "has_reservation" | "has_pledge" | "not_pledgeable" | "comment_limit" | "preview_failed" | "picture_link_failed" | "payload_too_large" | "rate_limited" | "pictures_off" | "totp_required" | "totp_invalid" | "totp_not_pending" | "totp_enabled" | "internal";
        SignupSettings: {
            /** @description Anyone may create an account with an email address and a password. */
            enabled: boolean;
        };
        OidcSettings: {
            enabled: boolean;
            /**
             * @description The name of the provider for the button. Empty when off.
             * @example Authentik
             */
            name: string;
        };
        /** @enum {string} */
        FieldErrorCode: "required" | "invalid_format" | "too_long" | "too_short" | "out_of_range" | "unsupported_type";
        FieldError: {
            field: string;
            code: components["schemas"]["FieldErrorCode"];
        };
        Problem: {
            /** @example about:blank */
            type: string;
            title: string;
            status: number;
            code: components["schemas"]["ErrorCode"];
            detail?: string;
            errors?: components["schemas"]["FieldError"][];
        };
        Owner: {
            /** Format: uuid */
            id: string;
            email: string;
            /** @description Whether the owner can request email verification for deletion. */
            email_confirmation_enabled?: boolean;
            /** @description False for an owner who signs in only through the OpenID Connect provider. Such an owner cannot turn on a second factor. */
            has_password: boolean;
            /** @description Whether the owner has a second factor. */
            totp_enabled: boolean;
        };
        ListCreate: {
            title: string;
            occasion?: string;
            /** Format: date */
            event_date?: string;
            greeting?: string;
        };
        ListUpdate: {
            title?: string;
            occasion?: string;
            /** @description A date `YYYY-MM-DD`, or an empty string to clear it. */
            event_date?: string;
            greeting?: string;
            reserve_open?: boolean;
            archived?: boolean;
        };
        List: {
            /** Format: uuid */
            id: string;
            title: string;
            occasion: string;
            /** Format: date */
            event_date: string | null;
            greeting: string;
            /** @description The token in the share link. `null` while sharing is off. */
            share_token: string | null;
            reserve_open: boolean;
            archived: boolean;
            wish_count: number;
            /** Format: date-time */
            created_at: string;
            /** Format: date-time */
            updated_at: string;
        };
        ListPage: {
            items: components["schemas"]["List"][];
        };
        ListDetail: {
            list: components["schemas"]["List"];
            wishes: components["schemas"]["Wish"][];
        };
        WishCreate: {
            title: string;
            description?: string;
            url?: string;
            shop?: string;
            /** Format: int64 */
            price_cents?: number;
            /** @default EUR */
            currency: string;
            /** @default 1 */
            priority: number;
            /** @default 1 */
            quantity: number;
            /**
             * Format: uuid
             * @description A picture that `previewWish` stored for the owner.
             */
            image_id?: string;
        };
        WishUpdate: {
            title?: string;
            description?: string;
            url?: string;
            shop?: string;
            /** Format: int64 */
            price_cents?: number;
            clear_price?: boolean;
            currency?: string;
            priority?: number;
            quantity?: number;
            archived?: boolean;
            /**
             * Format: uuid
             * @description A picture that `previewWish` stored for the owner.
             */
            image_id?: string;
            /** @description Removes the picture from the wish. */
            clear_image?: boolean;
        };
        WishPreviewInput: {
            url: string;
        };
        WishPictureLink: {
            /** @description The address of a picture file. */
            picture_url: string;
        };
        WishPreview: {
            /** @description The shop refused the server, or its page names no product. `url` is then the link of the request, and `title` comes from its path and may be empty. */
            unreadable: boolean;
            /** @description The address of the page after the redirects. */
            url: string;
            title: string;
            shop: string;
            /** Format: int64 */
            price_cents: number | null;
            currency: string | null;
            /**
             * Format: uuid
             * @description The stored picture, or `null` when there is none.
             */
            image_id: string | null;
        };
        Wish: {
            /** Format: uuid */
            id: string;
            /** Format: uuid */
            list_id: string;
            title: string;
            description: string;
            url: string;
            shop: string;
            /** Format: int64 */
            price_cents: number | null;
            currency: string;
            priority: number;
            quantity: number;
            position: number;
            archived: boolean;
            /** Format: uuid */
            image_id: string | null;
            /** @description Whether the wish has an uploaded picture, which the picture operations serve. The object key is never sent. The picture that `previewWish` stored is `image_id`. A wish shows the uploaded picture first. */
            has_picture: boolean;
            /** Format: date-time */
            created_at: string;
            /** Format: date-time */
            updated_at: string;
        };
        McpRefusal: {
            /** Format: uuid */
            id: string;
            /**
             * Format: uuid
             * @description The token of the call, or `null` once it is deleted.
             */
            token_id: string | null;
            token_name: string;
            /** @description The name of the MCP tool. */
            tool: string;
            /**
             * @description Why the call was refused. `scope` is a write tool with a read token, `not_found` a list or wish that is not the owner's, `invalid_input` an argument that failed validation, `limit` a bound that was reached. A client tolerates other values.
             * @example scope
             */
            reason: string;
            /** Format: date-time */
            created_at: string;
        };
        McpRefusalPage: {
            items: components["schemas"]["McpRefusal"][];
        };
        SharedList: {
            title: string;
            occasion: string;
            /** Format: date */
            event_date: string | null;
            greeting: string;
            reserve_open: boolean;
            wishes: components["schemas"]["SharedWish"][];
        };
        SharedWish: {
            /** Format: uuid */
            id: string;
            title: string;
            description: string;
            url: string;
            shop: string;
            /** Format: int64 */
            price_cents: number | null;
            currency: string;
            priority: number;
            quantity: number;
            /** Format: uuid */
            image_id: string | null;
            /** @description How many pieces nobody has taken. */
            available: number;
            /** @description Whether the wish has a picture. It is the same for a taken and a free wish. */
            has_picture: boolean;
            /** @description The reservation of the viewer, or `null`. */
            mine: components["schemas"]["SharedMine"] | null;
            /**
             * Format: int64
             * @description The sum of the pledges of all guests, in the currency of the wish.
             */
            pledged_cents: number;
            /** @description The pledges of all guests, oldest first. Empty when there are none. */
            pledges: components["schemas"]["SharedPledge"][];
            /** @description The comments of the viewer on this wish with the answers to them, the oldest first. Nobody else's comment is here. */
            comments: components["schemas"]["SharedComment"][];
        };
        SharedPledge: {
            /** @description The name the guest gave, or an empty text. */
            name: string;
            /** Format: int64 */
            amount_cents: number;
            /** @description Whether the viewer made this pledge. */
            mine: boolean;
        };
        SharedMine: {
            quantity: number;
            state: components["schemas"]["ReservationState"];
            name: string;
        };
        /** @enum {string} */
        ReservationState: "reserved" | "bought";
        PledgeInput: {
            /** Format: int64 */
            amount_cents: number;
            name?: string;
        };
        ReservationInput: {
            /** @default 1 */
            quantity: number;
            state?: components["schemas"]["ReservationState"];
            name?: string;
        };
        CommentInput: {
            body: string;
            /** @description A name for this comment. The owner of the list reads it. */
            name?: string;
        };
        AnswerInput: {
            body: string;
        };
        Answer: {
            /** Format: uuid */
            id: string;
            body: string;
            /** Format: date-time */
            created_at: string;
        };
        Comment: {
            /** Format: uuid */
            id: string;
            /** Format: uuid */
            wish_id: string;
            /** @description The name typed for this comment. Empty when none was typed. */
            name: string;
            body: string;
            /** Format: date-time */
            created_at: string;
            answers: components["schemas"]["Answer"][];
        };
        CommentPage: {
            items: components["schemas"]["Comment"][];
            /** @description True when the list holds more comments than `items`. The newest ones are left out. */
            truncated: boolean;
        };
        SharedComment: {
            /** Format: uuid */
            id: string;
            name: string;
            body: string;
            /** Format: date-time */
            created_at: string;
            answers: components["schemas"]["Answer"][];
        };
    };
    responses: {
        /** @description A disallowed origin returns `origin_not_allowed`. Missing or invalid CSRF proof returns `forbidden`. */
        ProfileForbidden: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"] | components["schemas"]["SharedAccountProblem"];
            };
        };
        /**
         * @description 400 invalid input, 401 invalid credentials or session, 403 forbidden,
         *     404 unknown route, 405 wrong method, 409 duplicate, enrollment or last sign-in method conflict, 413 too large,
         *     410 stale provider result, 415 wrong content type, 429 throttled,
         *     500 internal failure, 502 provider failure.
         */
        Error: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["SharedAccountProblem"];
            };
        };
        /** @description The picture. The type is one of `image/jpeg`, `image/png`, `image/gif` and `image/webp`. */
        Picture: {
            headers: {
                /** @description A tag derived from the object key. It changes when the picture is replaced. */
                ETag?: string;
                /** @description Always `private, no-cache`, so a client asks again. */
                "Cache-Control"?: string;
                [name: string]: unknown;
            };
            content: {
                "image/*": string;
            };
        };
        /** @description The picture is the one the client holds. */
        PictureNotModified: {
            headers: {
                ETag?: string;
                "Cache-Control"?: string;
                [name: string]: unknown;
            };
            content?: never;
        };
        /** @description An error. The `code` is stable. */
        Problem: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                /**
                 * @example {
                 *       "type": "about:blank",
                 *       "title": "The resource does not exist",
                 *       "status": 404,
                 *       "code": "not_found"
                 *     }
                 */
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
    };
    parameters: {
        /** @description Exact trusted HTTPS origin without a trailing slash. */
        Origin: string;
        ListId: string;
        WishId: string;
        CommentId: string;
        ImageId: string;
        /** @description The share token of a list. */
        ShareToken: string;
        /** @description The `ETag` of a picture the client holds. */
        IfNoneMatch: string;
    };
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    SignInMethods: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Show available sign-in methods. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "password": true,
                     *       "passkey": false,
                     *       "signup": false,
                     *       "password_reset": false,
                     *       "providers": [
                     *         {
                     *           "id": "keycloak",
                     *           "display_name": "Keycloak"
                     *         }
                     *       ]
                     *     }
                     */
                    "application/json": components["schemas"]["SharedAccountOfferedMethods"];
                };
            };
            500: components["responses"]["Error"];
        };
    };
    AccountSignInMethods: {
        parameters: {
            query?: {
                /**
                 * @description Maximum number of identities to return.
                 * @example 10
                 */
                limit?: number;
                /**
                 * @description Use the nonempty next_cursor from the previous page.
                 * @example aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
                 */
                cursor?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Inspect your sign-in methods. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "password_set": false,
                     *       "totp_enabled": true,
                     *       "recovery_codes_remaining": 8,
                     *       "identities": {
                     *         "items": [
                     *           {
                     *             "provider": {
                     *               "id": "keycloak",
                     *               "display_name": "Keycloak"
                     *             },
                     *             "subject": "person",
                     *             "email": "person@example.com",
                     *             "linked_at": "2026-01-01T00:00:00Z",
                     *             "removable": false
                     *           }
                     *         ],
                     *         "next_cursor": ""
                     *       }
                     *     }
                     */
                    "application/json": components["schemas"]["SharedAccountAccountMethods"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    GetDeletion: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Current deletion state. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountDeletionStatus"];
                };
            };
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            404: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    DeleteAccount: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Supply the current password or a deletion challenge and any required second factor. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAccountDeletionProof"];
            };
        };
        responses: {
            /** @description Read status. The link is queued or the account is disabled and cleanup is pending. */
            202: {
                headers: {
                    /** @description Only for accepted. Clear both Lax cookies with Max-Age=0 and past Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountDeletionResult"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            404: components["responses"]["Error"];
            409: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    WithdrawDeletion: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description No link is live. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            404: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    PreviewDeletion: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description The single-use link from the deletion email. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "token": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
                 *     }
                 */
                "application/json": components["schemas"]["SharedAccountConfirmEmailInput"];
            };
        };
        responses: {
            /** @description The link is live. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountDeletionPreview"];
                };
            };
            400: components["responses"]["Error"];
            403: components["responses"]["Error"];
            404: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    ConfirmDeletion: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description The single-use link from the deletion email. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "token": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
                 *     }
                 */
                "application/json": components["schemas"]["SharedAccountConfirmEmailInput"];
            };
        };
        responses: {
            /** @description Account disabled and cleanup pending. No cookies change. */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountDeletionResult"];
                };
            };
            400: components["responses"]["Error"];
            403: components["responses"]["Error"];
            404: components["responses"]["Error"];
            409: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    RequestEmailConfirmation: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Request accepted. */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            413: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    ConfirmEmail: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description The single-use link from the verification email. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAccountConfirmEmailInput"];
            };
        };
        responses: {
            /** @description Link consumed. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Error"];
            403: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    StartDeletionOIDC: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Trusted provider ID. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAccountProviderChoice"];
            };
        };
        responses: {
            /** @description Authorization URL and a five-minute browser proof. */
            200: {
                headers: {
                    /** @description Five-minute Secure HttpOnly host proof at / with Max-Age and Expires, SameSite=Lax. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountAuthorization"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    StartCredentialOIDC: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Trusted provider ID. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAccountCredentialProvider"];
            };
        };
        responses: {
            /** @description Authorization URL and a five-minute browser proof. */
            200: {
                headers: {
                    /** @description Five-minute Secure HttpOnly host proof at / with Max-Age and Expires, SameSite=Lax. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountAuthorization"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    RegenerateRecoveryCodes: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Replace all codes for an active enrollment. */
        requestBody?: {
            content: {
                "application/json": components["schemas"]["SharedAccountCredentialProof"];
            };
        };
        responses: {
            /** @description Save these codes now. They appear once. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountRecoveryCodes"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            409: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    UnlinkOIDC: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Keep at least one usable sign-in method. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAccountUnlinkInput"];
            };
        };
        responses: {
            /** @description Identity removed. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            409: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    GetProfile: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Current profile. Do not cache. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "account_id": "01945000-1234-7000-8000-012345678901",
                     *       "email": "ada@example.org",
                     *       "first_name": "Ada",
                     *       "last_name": null,
                     *       "display_name": "Ada",
                     *       "picture_version": null
                     *     }
                     */
                    "application/json": components["schemas"]["Profile"];
                };
            };
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            404: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    SetDisplayName: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Supply names to edit or null to clear each one. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "display_name": "Ada"
                 *     }
                 */
                "application/json": {
                    first_name?: string | null;
                    last_name?: string | null;
                    display_name?: string | null;
                };
            };
        };
        responses: {
            /** @description Current profile. Do not cache. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "account_id": "01945000-1234-7000-8000-012345678901",
                     *       "email": "ada@example.org",
                     *       "first_name": "Ada",
                     *       "last_name": null,
                     *       "display_name": "Ada",
                     *       "picture_version": null
                     *     }
                     */
                    "application/json": components["schemas"]["Profile"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["ProfileForbidden"];
            404: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    PutPicture: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Upload the new picture as raw image bytes. */
        requestBody: {
            content: {
                "image/jpeg": string;
                "image/png": string;
                "image/webp": string;
            };
        };
        responses: {
            /** @description Current profile. Do not cache. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "account_id": "01945000-1234-7000-8000-012345678901",
                     *       "email": "ada@example.org",
                     *       "first_name": "Ada",
                     *       "last_name": null,
                     *       "display_name": "Ada",
                     *       "picture_version": "01945000-1234-7001-8000-012345678902"
                     *     }
                     */
                    "application/json": components["schemas"]["Profile"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["ProfileForbidden"];
            404: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    DeletePicture: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Current profile. Do not cache. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "account_id": "01945000-1234-7000-8000-012345678901",
                     *       "email": "ada@example.org",
                     *       "first_name": "Ada",
                     *       "last_name": null,
                     *       "display_name": "Ada",
                     *       "picture_version": null
                     *     }
                     */
                    "application/json": components["schemas"]["Profile"];
                };
            };
            401: components["responses"]["Error"];
            403: components["responses"]["ProfileForbidden"];
            404: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    GetPicture: {
        parameters: {
            query?: never;
            header?: {
                /**
                 * @description Revalidate a cached version.
                 * @example "01945000-1234-7000-8000-012345678901"
                 */
                "If-None-Match"?: string;
            };
            path: {
                /**
                 * @description Value returned by the profile.
                 * @example 01945000-1234-7000-8000-012345678901
                 */
                account_id: string;
                /**
                 * @description Value returned by the profile.
                 * @example 01945000-1234-7000-8000-012345678901
                 */
                picture_version: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Current JPEG with nosniff. */
            200: {
                headers: {
                    "X-Content-Type-Options"?: string;
                    /** @description Quoted picture version */
                    ETag?: string;
                    "Cache-Control"?: string;
                    Vary?: string;
                    [name: string]: unknown;
                };
                content: {
                    "image/jpeg": string;
                };
            };
            /** @description Authorized cached version still current. */
            304: {
                headers: {
                    "X-Content-Type-Options"?: string;
                    /** @description Quoted picture version */
                    ETag?: string;
                    "Cache-Control"?: string;
                    Vary?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            404: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    ListAPIKeys: {
        parameters: {
            query?: {
                /**
                 * @description Maximum number of keys to return.
                 * @example 10
                 */
                limit?: number;
                /**
                 * @description The nonempty next_cursor from the previous page.
                 * @example 54e54171-64ac-4739-a5b1-bb88ee9a78a3
                 */
                cursor?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description One page of public metadata. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountAPIKeys"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            404: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    CreateAPIKey: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Token name, scope and proof of fresh authentication. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAccountAPIKeyInput"];
            };
        };
        responses: {
            /** @description Public metadata and the one-time bearer. */
            201: {
                headers: {
                    /** @description Prevent storage of the secret. */
                    "Cache-Control"?: "no-store";
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountAPIKeyGrant"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            404: components["responses"]["Error"];
            409: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    RevokeAPIKey: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path: {
                /**
                 * @description Key UUID.
                 * @example 54e54171-64ac-4739-a5b1-bb88ee9a78a3
                 */
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description No matching active key remains for this account. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            404: components["responses"]["Error"];
            413: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    Signup: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Email and a new password. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAccountRegistration"];
            };
        };
        responses: {
            /** @description Account created with its first session. */
            201: {
                headers: {
                    /** @description Fresh Lax session and CSRF cookies with Max-Age and Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountAccount"];
                };
            };
            400: components["responses"]["Error"];
            403: components["responses"]["Error"];
            409: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    ListSessions: {
        parameters: {
            query?: {
                /**
                 * @description Maximum number of sessions to return.
                 * @example 10
                 */
                limit?: number;
                /**
                 * @description Use the nonempty next_cursor from the previous page.
                 * @example aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
                 */
                cursor?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Private session page. */
            200: {
                headers: {
                    "Cache-Control"?: string;
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "items": [
                     *         {
                     *           "created_at": "2026-12-01T10:00:00Z",
                     *           "last_used_at": "2026-12-01T10:00:00Z",
                     *           "expires_at": "2026-12-02T10:00:00Z",
                     *           "current": true
                     *         }
                     *       ],
                     *       "next_cursor": ""
                     *     }
                     */
                    "application/json": components["schemas"]["SessionPage"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    Login: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Registered email and password. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAccountCredentials"];
            };
        };
        responses: {
            /** @description Signed in with fresh cookies. */
            200: {
                headers: {
                    /** @description Fresh Lax session and CSRF cookies with Max-Age and Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountAccount"];
                };
            };
            /** @description Complete within five minutes. No cookies are set. */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountChallenge"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    LogoutAll: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description All local sessions revoked. */
            204: {
                headers: {
                    "Cache-Control"?: string;
                    /** @description Clear both Lax cookies with Max-Age=0 and past Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    Current: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Current public identity. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountAccount"];
                };
            };
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    Logout: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Session revoked. */
            204: {
                headers: {
                    /** @description Clear both Lax cookies with Max-Age=0 and past Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    ChangePassword: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description New password and optional proof. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAccountReplacement"];
            };
        };
        responses: {
            /** @description Password replaced and sessions revoked. */
            204: {
                headers: {
                    /** @description Clear both Lax cookies with Max-Age=0 and past Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    CompleteLogin: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Spend one proof and the challenge together. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAccountCompletion"];
            };
        };
        responses: {
            /** @description Signed in with fresh cookies. */
            200: {
                headers: {
                    /** @description Fresh Lax session and CSRF cookies with Max-Age and Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountAccount"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    BeginTOTP: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Supply proof for this operation. */
        requestBody?: {
            content: {
                "application/json": components["schemas"]["SharedAccountCredentialProof"];
            };
        };
        responses: {
            /** @description Confirm in this session within ten minutes. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountProvisioning"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            409: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    ConfirmTOTP: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Spend the first step and revoke other sessions. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAccountConfirmation"];
            };
        };
        responses: {
            /** @description Save these codes now. They appear once. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountRecoveryCodes"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            409: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    DisableTOTP: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Retire the current factor. */
        requestBody?: {
            content: {
                "application/json": components["schemas"]["SharedAccountCredentialProof"];
            };
        };
        responses: {
            /** @description Enrollment retired. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    StartOIDC: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Trusted provider ID. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAccountProviderChoice"];
            };
        };
        responses: {
            /** @description Authorization URL and a five-minute browser proof. */
            200: {
                headers: {
                    /** @description Five-minute Secure HttpOnly host proof at / with Max-Age and Expires, SameSite=Lax. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountAuthorization"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    StartOIDCLink: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description Trusted provider ID. */
        requestBody: {
            content: {
                "application/json": components["schemas"]["SharedAccountLinkInput"];
            };
        };
        responses: {
            /** @description Authorization URL and a five-minute browser proof. */
            200: {
                headers: {
                    /** @description Five-minute Secure HttpOnly host proof at / with Max-Age and Expires, SameSite=Lax. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountAuthorization"];
                };
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
        };
    };
    takeOIDCResult: {
        parameters: {
            query?: never;
            header: {
                /** @description Exact trusted HTTPS origin without a trailing slash. */
                Origin: components["parameters"]["Origin"];
            };
            path?: never;
            cookie?: never;
        };
        /** @description ID from this tab's start. */
        requestBody: {
            content: {
                "application/json": {
                    /**
                     * Format: uuid
                     * @example 01942ae0-65ad-7111-8111-123456789abc
                     */
                    attempt_id: string;
                };
            };
        };
        responses: {
            /** @description Signed in or signed up. */
            200: {
                headers: {
                    /** @description Fresh Lax session and CSRF cookies with Max-Age and Expires. */
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountAccount"];
                };
            };
            /** @description Second factor required for login or proof for a pending action. Only credential includes operation. */
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedAccountReturnChallenge"];
                };
            };
            /** @description Linked identity. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["Error"];
            401: components["responses"]["Error"];
            403: components["responses"]["Error"];
            409: components["responses"]["Error"];
            410: components["responses"]["Error"];
            413: components["responses"]["Error"];
            415: components["responses"]["Error"];
            429: components["responses"]["Error"];
            500: components["responses"]["Error"];
            502: components["responses"]["Error"];
        };
    };
    getSignupSettings: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The settings. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "enabled": false
                     *     }
                     */
                    "application/json": components["schemas"]["SignupSettings"];
                };
            };
        };
    };
    getOidcSettings: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The settings. The name is empty when OpenID Connect is off. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OidcSettings"];
                };
            };
        };
    };
    finishOidcLogin: {
        parameters: {
            query?: {
                /** @description The authorization code. */
                code?: string;
                /** @description The state of the flow. */
                state?: string;
                /** @description The error of the provider, when the sign-in did not work there. */
                error?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Redirect into the app. */
            303: {
                headers: {
                    /** @description The page of the app. */
                    Location?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    getMe: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The owner. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Owner"];
                };
            };
            401: components["responses"]["Problem"];
        };
    };
    listLists: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The lists. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ListPage"];
                };
            };
            401: components["responses"]["Problem"];
        };
    };
    createList: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The fields of the new list. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "title": "Birthday",
                 *       "occasion": "30th birthday",
                 *       "event_date": "2027-03-14"
                 *     }
                 */
                "application/json": components["schemas"]["ListCreate"];
            };
        };
        responses: {
            /** @description The new list. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["List"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
        };
    };
    getList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The list and its wishes. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ListDetail"];
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    deleteList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The list is gone. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    updateList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        /** @description The fields to change. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "reserve_open": false
                 *     }
                 */
                "application/json": components["schemas"]["ListUpdate"];
            };
        };
        responses: {
            /** @description The changed list. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["List"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    exportListPdf: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        /** @description Use an empty object for English without a guest link. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "locale": "en-US",
                 *       "include_share_qr": false
                 *     }
                 */
                "application/json": {
                    /**
                     * @default en-US
                     * @enum {string}
                     */
                    locale?: "en-US" | "de-DE";
                    /** @default false */
                    include_share_qr?: boolean;
                };
            };
        };
        responses: {
            /** @description The printable list. */
            200: {
                headers: {
                    "Content-Disposition": string;
                    "Cache-Control": string;
                    [name: string]: unknown;
                };
                content: {
                    "application/pdf": string;
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            413: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            500: components["responses"]["Problem"];
        };
    };
    shareList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The list with its new share token. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["List"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    unshareList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The list without a share token. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["List"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    createWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        /** @description The fields of the new wish. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "title": "Headphones",
                 *       "price_cents": 12900,
                 *       "quantity": 1
                 *     }
                 */
                "application/json": components["schemas"]["WishCreate"];
            };
        };
        responses: {
            /** @description The new wish. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    getWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    deleteWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish is gone. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    updateWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description The fields to change. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "title": "Better headphones"
                 *     }
                 */
                "application/json": components["schemas"]["WishUpdate"];
            };
        };
        responses: {
            /** @description The changed wish. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    setWishPictureFromLink: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description The link of the picture file. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "picture_url": "https://shop.example/images/headphones.jpg"
                 *     }
                 */
                "application/json": components["schemas"]["WishPictureLink"];
            };
        };
        responses: {
            /** @description The wish with its new picture. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    getWishPicture: {
        parameters: {
            query?: never;
            header?: {
                /** @description The `ETag` of a picture the client holds. */
                "If-None-Match"?: components["parameters"]["IfNoneMatch"];
            };
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: components["responses"]["Picture"];
            304: components["responses"]["PictureNotModified"];
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    setWishPicture: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description The picture, at most 5 MiB. */
        requestBody: {
            content: {
                "application/octet-stream": string;
            };
        };
        responses: {
            /** @description The wish with its new picture. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            /** @description The file is no accepted picture. The field `picture` says why. `required` is an empty body, `unsupported_type` a type that is not accepted, `invalid_format` a file that cannot be read, `out_of_range` a side over 6000 pixels or more than 24,000,000 pixels in all. A body over 5 MiB answers `413` instead. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["Problem"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            413: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    deleteWishPicture: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish without a picture. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Wish"];
                };
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    listComments: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                list_id: components["parameters"]["ListId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The comments. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CommentPage"];
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    deleteComment: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                comment_id: components["parameters"]["CommentId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The comment is gone. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    answerComment: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                comment_id: components["parameters"]["CommentId"];
            };
            cookie?: never;
        };
        /** @description The text of the answer. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "body": "Blue, please."
                 *     }
                 */
                "application/json": components["schemas"]["AnswerInput"];
            };
        };
        responses: {
            /** @description The new answer. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Answer"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
        };
    };
    previewWish: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description The link of the product page. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "url": "https://shop.example/products/headphones"
                 *     }
                 */
                "application/json": components["schemas"]["WishPreviewInput"];
            };
        };
        responses: {
            /** @description What the page publishes. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    /**
                     * @example {
                     *       "unreadable": false,
                     *       "url": "https://shop.example/products/headphones",
                     *       "title": "Headphones",
                     *       "shop": "Example Shop",
                     *       "price_cents": 12990,
                     *       "currency": "EUR",
                     *       "image_id": "0192f0a0-0000-7000-8000-00000000beef"
                     *     }
                     */
                    "application/json": components["schemas"]["WishPreview"];
                };
            };
            400: components["responses"]["Problem"];
            401: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            422: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    getImage: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                image_id: components["parameters"]["ImageId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The picture. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "image/*": string;
                };
            };
            401: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
        };
    };
    listMcpRefusals: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The refused calls. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["McpRefusalPage"];
                };
            };
            401: components["responses"]["Problem"];
        };
    };
    getSharedList: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The shared list. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedList"];
                };
            };
            404: components["responses"]["Problem"];
        };
    };
    reserveWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description How many pieces to take and in which state, with an optional name. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "quantity": 1,
                 *       "state": "reserved",
                 *       "name": "Grandma"
                 *     }
                 */
                "application/json": components["schemas"]["ReservationInput"];
            };
        };
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            400: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    releaseWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    getSharedWishPicture: {
        parameters: {
            query?: never;
            header?: {
                /** @description The `ETag` of a picture the client holds. */
                "If-None-Match"?: components["parameters"]["IfNoneMatch"];
            };
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: components["responses"]["Picture"];
            304: components["responses"]["PictureNotModified"];
            404: components["responses"]["Problem"];
            503: components["responses"]["Problem"];
        };
    };
    getSharedImage: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                image_id: components["parameters"]["ImageId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The picture. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "image/*": string;
                };
            };
            404: components["responses"]["Problem"];
        };
    };
    pledgeWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description The amount in whole cents, with an optional name that other guests see. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "amount_cents": 2000,
                 *       "name": "Anna"
                 *     }
                 */
                "application/json": components["schemas"]["PledgeInput"];
            };
        };
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            400: components["responses"]["Problem"];
            403: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    withdrawPledge: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    commentWish: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
            };
            cookie?: never;
        };
        /** @description The text of the comment, with an optional name that the owner reads. */
        requestBody: {
            content: {
                /**
                 * @example {
                 *       "body": "Does it come in blue?",
                 *       "name": "Grandma"
                 *     }
                 */
                "application/json": components["schemas"]["CommentInput"];
            };
        };
        responses: {
            /** @description The wish as the guest sees it now. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            400: components["responses"]["Problem"];
            404: components["responses"]["Problem"];
            409: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
    deleteMyComment: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The share token of a list. */
                token: components["parameters"]["ShareToken"];
                wish_id: components["parameters"]["WishId"];
                comment_id: components["parameters"]["CommentId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The wish as the guest sees it now. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SharedWish"];
                };
            };
            404: components["responses"]["Problem"];
            429: components["responses"]["Problem"];
        };
    };
}
